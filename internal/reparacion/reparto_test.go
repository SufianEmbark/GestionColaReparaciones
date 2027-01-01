package reparacion

import (
	"testing"
	"time"

	"github.com/fulldump/biff"
)

// Reparto de partida: la fuga de agua, que llama el lunes 19 a las 9:00 y dura 2 horas, tiene cita ese día de 17:00 a 19:00.
func repartoConUnaCita(t *testing.T) (*Reparto, *Llamada) {
	t.Helper()
	fuga := apuntar(t, Fontaneria, Urgente, octubre(19, 9, 0), sinMaterial, 2*time.Hour)
	reparto := &Reparto{}
	_, err := reparto.DarCitas(fuga)
	comprobar(t, err, nil)
	return reparto, fuga
}

// Comprueba que la llamada recibe citas a esas horas.
func comprobarCitasDadas(t *testing.T, reparto *Reparto, llamada *Llamada, esperadas ...time.Time) {
	t.Helper()
	inicios, err := reparto.DarCitas(llamada)
	comprobar(t, err, nil)
	comprobar(t, inicios, esperadas)
}

func TestDarCitas(t *testing.T) {
	biff.Alternative("un reparto con una cita el lunes 19 de 17:00 a 19:00", func(a *biff.A) {
		reparto, fuga := repartoConUnaCita(t)

		a.Alternative("una llamada de 1 hora del lunes por la mañana va a las 19:00, cuando acaba la fuga", func(a *biff.A) {
			luz := apuntar(t, Electricidad, PuedeEsperar, octubre(19, 10, 0), sinMaterial, time.Hour)
			comprobarCitasDadas(t, reparto, luz, octubre(19, 19, 0))
		})
		a.Alternative("una de 2 horas no cabe en la hora y media que queda el lunes y va el martes a las 17:00", func(a *biff.A) {
			aire := apuntar(t, AiresAcondicionados, Normal, octubre(19, 10, 0), sinMaterial, 2*time.Hour)
			comprobarCitasDadas(t, reparto, aire, octubre(20, 17, 0))
		})
		a.Alternative("la cámara de T8, que llama el jueves 15 pero tiene el material el lunes 19, no va antes del lunes", func(a *biff.A) {
			camara := apuntar(t, CamarasFrigorificas, Urgente, octubre(15, 10, 0), octubre(19, 0, 0), time.Hour)
			comprobarCitasDadas(t, reparto, camara, octubre(19, 19, 0))
		})
		a.Alternative("la puerta de garaje de T9, cuyo cliente solo puede los martes desde las 18:30, va el martes a las 18:30", func(a *biff.A) {
			puerta := apuntar(t, Otro, Normal, octubre(19, 10, 0), sinMaterial, time.Hour, NewDisponibilidadDiaria(time.Tuesday, 18*time.Hour+30*time.Minute, FinHorario))
			comprobarCitasDadas(t, reparto, puerta, octubre(20, 18, 30))
		})
		a.Alternative("un trabajo de 5 horas va en dos tardes distintas, 3 horas el martes y 2 el miércoles", func(a *biff.A) {
			fachada := apuntar(t, Pintura, PuedeEsperar, octubre(19, 10, 0), sinMaterial, 5*time.Hour)
			comprobarCitasDadas(t, reparto, fachada, octubre(20, 17, 0), octubre(21, 17, 0))
		})
		a.Alternative("uno de 3 horas y media no deja la media hora para las 20:00 del martes, sino para el miércoles", func(a *biff.A) {
			fachada := apuntar(t, Pintura, PuedeEsperar, octubre(19, 10, 0), sinMaterial, 3*time.Hour+30*time.Minute)
			comprobarCitasDadas(t, reparto, fachada, octubre(20, 17, 0), octubre(21, 17, 0))
		})
		a.Alternative("uno de 5 horas de un cliente que solo puede los lunes va el lunes 26 y el lunes 2 de noviembre", func(a *biff.A) {
			soloLosLunes := NewDisponibilidadDiaria(time.Monday, InicioHorario, FinHorario)
			obra := apuntar(t, Pintura, PuedeEsperar, octubre(19, 10, 0), sinMaterial, 5*time.Hour, soloLosLunes)
			comprobarCitasDadas(t, reparto, obra, octubre(26, 17, 0), time.Date(2026, time.November, 2, 17, 0, 0, 0, time.UTC))
		})
		a.Alternative("una llamada del viernes 23 por la noche no va el fin de semana, sino el lunes 26 a las 17:00", func(a *biff.A) {
			luz := apuntar(t, Electricidad, PuedeEsperar, octubre(23, 21, 0), sinMaterial, time.Hour)
			comprobarCitasDadas(t, reparto, luz, octubre(26, 17, 0))
		})
		a.Alternative("un cliente que solo puede los sábados no tiene hueco, y no se le da ninguna cita", func(a *biff.A) {
			maquina := apuntar(t, Maquinas, Normal, octubre(19, 10, 0), sinMaterial, time.Hour, NewDisponibilidadDiaria(time.Saturday, 10*time.Hour, 14*time.Hour))
			inicios, err := reparto.DarCitas(maquina)
			comprobar(t, err, SinHuecoError{Llamada: *maquina})
			comprobar(t, len(inicios), 0)
			comprobar(t, reparto.citasPorInicio, map[int64]Cita{octubre(19, 17, 0).Unix(): {llamada: fuga, duracion: 2 * time.Hour}})
		})
	})
}
