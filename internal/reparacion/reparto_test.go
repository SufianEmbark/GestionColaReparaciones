package reparacion

import (
	"testing"
	"time"

	"github.com/fulldump/biff"
	"gotest.tools/v3/assert"
)

// Reparto de partida: la fuga de agua, que llama el lunes 19 a las 9:00 y dura 2 horas, tiene cita ese día de 17:00 a 19:00.
func repartoConUnaCita(t *testing.T) (*Reparto, *Llamada) {
	t.Helper()
	fuga := apuntar(t, Fontaneria, Urgente, octubre(19, 9, 0), sinMaterial, 2*time.Hour)
	reparto := &Reparto{}
	assert.NilError(t, reparto.DarCitas(fuga))
	return reparto, fuga
}

func TestDarCitas(t *testing.T) {
	biff.Alternative("un reparto con una cita el lunes 19 de 17:00 a 19:00", func(a *biff.A) {
		reparto, fuga := repartoConUnaCita(t)
		citaDeLaFuga := Cita{llamada: fuga, duracion: 2 * time.Hour}

		a.Alternative("una llamada de 1 hora del lunes por la mañana va a las 19:00, cuando acaba la fuga", func(a *biff.A) {
			luz := apuntar(t, Electricidad, PuedeEsperar, octubre(19, 10, 0), sinMaterial, time.Hour)
			assert.NilError(t, reparto.DarCitas(luz))
			assert.DeepEqual(t, reparto.citasPorInicio, map[int64]Cita{
				octubre(19, 17, 0).Unix(): citaDeLaFuga,
				octubre(19, 19, 0).Unix(): {llamada: luz, duracion: time.Hour},
			}, camposPrivados)
		})
		a.Alternative("una de 2 horas no cabe en la hora y media que queda el lunes y va el martes a las 17:00", func(a *biff.A) {
			aire := apuntar(t, AiresAcondicionados, Normal, octubre(19, 10, 0), sinMaterial, 2*time.Hour)
			assert.NilError(t, reparto.DarCitas(aire))
			assert.DeepEqual(t, reparto.citasPorInicio, map[int64]Cita{
				octubre(19, 17, 0).Unix(): citaDeLaFuga,
				octubre(20, 17, 0).Unix(): {llamada: aire, duracion: 2 * time.Hour},
			}, camposPrivados)
		})
		a.Alternative("la cámara de T8, que llama el jueves 15 pero tiene el material el lunes 19, no va antes del lunes", func(a *biff.A) {
			camara := apuntar(t, CamarasFrigorificas, Urgente, octubre(15, 10, 0), octubre(19, 0, 0), time.Hour)
			assert.NilError(t, reparto.DarCitas(camara))
			assert.DeepEqual(t, reparto.citasPorInicio, map[int64]Cita{
				octubre(19, 17, 0).Unix(): citaDeLaFuga,
				octubre(19, 19, 0).Unix(): {llamada: camara, duracion: time.Hour},
			}, camposPrivados)
		})
		a.Alternative("la puerta de garaje de T9, cuyo cliente solo puede los martes desde las 18:30, va el martes a las 18:30", func(a *biff.A) {
			puerta := apuntar(t, Otro, Normal, octubre(19, 10, 0), sinMaterial, time.Hour, NewDisponibilidadDiaria(time.Tuesday, 18*time.Hour+30*time.Minute, FinHorario))
			assert.NilError(t, reparto.DarCitas(puerta))
			assert.DeepEqual(t, reparto.citasPorInicio, map[int64]Cita{
				octubre(19, 17, 0).Unix():  citaDeLaFuga,
				octubre(20, 18, 30).Unix(): {llamada: puerta, duracion: time.Hour},
			}, camposPrivados)
		})
		a.Alternative("un trabajo de 5 horas va en dos tardes distintas, 3 horas el martes y 2 el miércoles", func(a *biff.A) {
			fachada := apuntar(t, Pintura, PuedeEsperar, octubre(19, 10, 0), sinMaterial, 5*time.Hour)
			assert.NilError(t, reparto.DarCitas(fachada))
			assert.DeepEqual(t, reparto.citasPorInicio, map[int64]Cita{
				octubre(19, 17, 0).Unix(): citaDeLaFuga,
				octubre(20, 17, 0).Unix(): {llamada: fachada, duracion: 3 * time.Hour},
				octubre(21, 17, 0).Unix(): {llamada: fachada, duracion: 2 * time.Hour},
			}, camposPrivados)
		})
		a.Alternative("uno de 3 horas y media no deja la media hora para las 20:00 del martes, sino para el miércoles", func(a *biff.A) {
			fachada := apuntar(t, Pintura, PuedeEsperar, octubre(19, 10, 0), sinMaterial, 3*time.Hour+30*time.Minute)
			assert.NilError(t, reparto.DarCitas(fachada))
			assert.DeepEqual(t, reparto.citasPorInicio, map[int64]Cita{
				octubre(19, 17, 0).Unix(): citaDeLaFuga,
				octubre(20, 17, 0).Unix(): {llamada: fachada, duracion: 3 * time.Hour},
				octubre(21, 17, 0).Unix(): {llamada: fachada, duracion: 30 * time.Minute},
			}, camposPrivados)
		})
		a.Alternative("una llamada del viernes 23 por la noche no va el fin de semana, sino el lunes 26 a las 17:00", func(a *biff.A) {
			luz := apuntar(t, Electricidad, PuedeEsperar, octubre(23, 21, 0), sinMaterial, time.Hour)
			assert.NilError(t, reparto.DarCitas(luz))
			assert.DeepEqual(t, reparto.citasPorInicio, map[int64]Cita{
				octubre(19, 17, 0).Unix(): citaDeLaFuga,
				octubre(26, 17, 0).Unix(): {llamada: luz, duracion: time.Hour},
			}, camposPrivados)
		})
		a.Alternative("un cliente que solo puede los sábados no tiene hueco, y no se le da ninguna cita", func(a *biff.A) {
			maquina := apuntar(t, Maquinas, Normal, octubre(19, 10, 0), sinMaterial, time.Hour, NewDisponibilidadDiaria(time.Saturday, 10*time.Hour, 14*time.Hour))
			assert.DeepEqual(t, reparto.DarCitas(maquina), error(SinHuecoError{Llamada: *maquina}), camposPrivados)
			assert.DeepEqual(t, reparto.citasPorInicio, map[int64]Cita{octubre(19, 17, 0).Unix(): citaDeLaFuga}, camposPrivados)
		})
	})
}

func TestHorasMuertas(t *testing.T) {
	biff.Alternative("un reparto con la fuga del lunes 19 de 17:00 a 19:00", func(a *biff.A) {
		reparto, fuga := repartoConUnaCita(t)
		// DarCitas le daría a la luz el lunes a las 19:00. Aquí se le da el martes a
		// propósito, para ver cuándo eso deja horas muertas.
		darleElMartes := func(luz *Llamada) {
			reparto.citasPorInicio[octubre(20, 17, 0).Unix()] = Cita{llamada: luz, duracion: time.Hour}
		}

		a.Alternative("si no hay más trabajos, no deja horas muertas", func(a *biff.A) {
			assert.Equal(t, reparto.HorasMuertas(), time.Duration(0))
		})
		a.Alternative("si la fuga se hiciera a las 18:30, se perderían las tres medias horas de antes", func(a *biff.A) {
			reparto.citasPorInicio = map[int64]Cita{octubre(19, 18, 30).Unix(): {llamada: fuga, duracion: 2 * time.Hour}}
			assert.Equal(t, reparto.HorasMuertas(), 90*time.Minute)
		})
		a.Alternative("dejar para el martes una luz que se podía hacer el lunes pierde de 19:00 a 20:30", func(a *biff.A) {
			darleElMartes(apuntar(t, Electricidad, PuedeEsperar, octubre(19, 10, 0), sinMaterial, time.Hour))
			assert.Equal(t, reparto.HorasMuertas(), 90*time.Minute)
		})
		a.Alternative("si la luz llama a las 19:30, la media hora de antes no cuenta", func(a *biff.A) {
			darleElMartes(apuntar(t, Electricidad, PuedeEsperar, octubre(19, 19, 30), sinMaterial, time.Hour))
			assert.Equal(t, reparto.HorasMuertas(), time.Hour)
		})
		a.Alternative("si a la luz le falta el material hasta el martes, las horas del lunes no cuentan", func(a *biff.A) {
			darleElMartes(apuntar(t, Electricidad, PuedeEsperar, octubre(19, 10, 0), octubre(20, 0, 0), time.Hour))
			assert.Equal(t, reparto.HorasMuertas(), time.Duration(0))
		})
		a.Alternative("si el cliente de la luz solo puede los martes, las horas del lunes no cuentan", func(a *biff.A) {
			soloLosMartes := NewDisponibilidadDiaria(time.Tuesday, InicioHorario, FinHorario)
			darleElMartes(apuntar(t, Electricidad, PuedeEsperar, octubre(19, 10, 0), sinMaterial, time.Hour, soloLosMartes))
			assert.Equal(t, reparto.HorasMuertas(), time.Duration(0))
		})
	})
}

func TestPeoresEsperas(t *testing.T) {
	biff.Alternative("un reparto con la fuga urgente del lunes 19, que llamó a las 9:00 y va a las 17:00", func(a *biff.A) {
		reparto, _ := repartoConUnaCita(t)
		aire := apuntar(t, AiresAcondicionados, Normal, octubre(6, 14, 0), sinMaterial, 2*time.Hour)
		reparto.citasPorInicio[octubre(13, 17, 0).Unix()] = Cita{llamada: aire, duracion: 2 * time.Hour}

		a.Alternative("el aire de T5, que llamó el martes 6 a las 14:00 y va el martes 13 a las 17:00, es la peor espera de los normales", func(a *biff.A) {
			otroAire := apuntar(t, AiresAcondicionados, Normal, octubre(12, 14, 0), sinMaterial, time.Hour)
			reparto.citasPorInicio[octubre(14, 17, 0).Unix()] = Cita{llamada: otroAire, duracion: time.Hour}
			assert.DeepEqual(t, reparto.PeoresEsperas(), map[Urgencia]time.Duration{
				Urgente: 8 * time.Hour,
				Normal:  7*24*time.Hour + 3*time.Hour,
			})
		})
		a.Alternative("un trabajo en dos visitas espera solo hasta la primera", func(a *biff.A) {
			fachada := apuntar(t, Pintura, PuedeEsperar, octubre(19, 14, 0), sinMaterial, 5*time.Hour)
			reparto.citasPorInicio[octubre(21, 17, 0).Unix()] = Cita{llamada: fachada, duracion: 3 * time.Hour}
			reparto.citasPorInicio[octubre(22, 17, 0).Unix()] = Cita{llamada: fachada, duracion: 2 * time.Hour}
			assert.DeepEqual(t, reparto.PeoresEsperas(), map[Urgencia]time.Duration{
				Urgente:      8 * time.Hour,
				Normal:       7*24*time.Hour + 3*time.Hour,
				PuedeEsperar: 2*24*time.Hour + 3*time.Hour,
			})
		})
	})
}

func TestMejorReparto(t *testing.T) {
	biff.Alternative("una fuga urgente de 2 horas, un aire normal de 1 hora y una luz que puede esperar de media hora, que llaman el lunes 19 por la mañana", func(a *biff.A) {
		fuga := apuntar(t, Fontaneria, Urgente, octubre(19, 9, 0), sinMaterial, 2*time.Hour)
		aire := apuntar(t, AiresAcondicionados, Normal, octubre(19, 9, 30), sinMaterial, time.Hour)
		luz := apuntar(t, Electricidad, PuedeEsperar, octubre(19, 10, 0), sinMaterial, 30*time.Minute)
		repartir := func(inicioFuga, inicioAire, inicioLuz time.Time) *Reparto {
			return &Reparto{citasPorInicio: map[int64]Cita{
				inicioFuga.Unix(): {llamada: fuga, duracion: 2 * time.Hour},
				inicioAire.Unix(): {llamada: aire, duracion: time.Hour},
				inicioLuz.Unix():  {llamada: luz, duracion: 30 * time.Minute},
			}}
		}
		porUrgencia := repartir(octubre(19, 17, 0), octubre(19, 19, 0), octubre(19, 20, 0))

		a.Alternative("gana el que no deja horas muertas, aunque haga esperar más a la fuga", func(a *biff.A) {
			aireAntes := repartir(octubre(19, 18, 0), octubre(19, 17, 0), octubre(19, 20, 0))
			luzElMartes := repartir(octubre(19, 17, 0), octubre(19, 19, 0), octubre(20, 17, 0))
			assert.Assert(t, aireAntes.MejorQue(luzElMartes))
			assert.Assert(t, !luzElMartes.MejorQue(aireAntes))
		})
		a.Alternative("con las mismas horas muertas, gana el que hace esperar menos a la fuga, aunque el aire espere más", func(a *biff.A) {
			aireAntes := repartir(octubre(19, 18, 0), octubre(19, 17, 0), octubre(19, 20, 0))
			assert.Assert(t, porUrgencia.MejorQue(aireAntes))
			assert.Assert(t, !aireAntes.MejorQue(porUrgencia))
		})
		a.Alternative("si la fuga espera lo mismo, gana el que hace esperar menos al aire, aunque la luz espere más", func(a *biff.A) {
			luzAntes := repartir(octubre(19, 17, 0), octubre(19, 19, 30), octubre(19, 19, 0))
			assert.Assert(t, porUrgencia.MejorQue(luzAntes))
			assert.Assert(t, !luzAntes.MejorQue(porUrgencia))
		})
		a.Alternative("un reparto no es mejor que otro igual", func(a *biff.A) {
			assert.Assert(t, !porUrgencia.MejorQue(repartir(octubre(19, 17, 0), octubre(19, 19, 0), octubre(19, 20, 0))))
		})
	})
}
