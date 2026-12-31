package reparacion

import (
	"testing"
	"time"

	"github.com/fulldump/biff"
	"github.com/google/go-cmp/cmp"
)

// Deja a go-cmp mirar los campos en minúscula de los tipos del modelo.
var camposPrivados = cmp.AllowUnexported(Cita{}, Llamada{}, Tramo{}, DisponibilidadDiaria{})

func TestCitasDeUnaLlamada(t *testing.T) {
	biff.Alternative("una llamada", func(a *biff.A) {
		a.Alternative("de media hora es una sola cita", func(a *biff.A) {
			comprobarCitas(t, 30*time.Minute, 30*time.Minute)
		})
		a.Alternative("de 3 horas justas, como pintar la fachada de T3, es una sola cita", func(a *biff.A) {
			comprobarCitas(t, 3*time.Hour, 3*time.Hour)
		})
		a.Alternative("de 5 horas es una cita de 3 y otra de 2", func(a *biff.A) {
			comprobarCitas(t, 5*time.Hour, 3*time.Hour, 2*time.Hour)
		})
		a.Alternative("de 7 horas son dos citas de 3 y una de 1", func(a *biff.A) {
			comprobarCitas(t, 7*time.Hour, 3*time.Hour, 3*time.Hour, time.Hour)
		})
		a.Alternative("sin duración no se puede apuntar", func(a *biff.A) {
			_, err := NewLlamada(Pintura, PuedeEsperar, octubre(19, 10, 0), sinMaterial, 0)
			comprobar(t, err, DuracionNoPositivaError{Duracion: 0})
		})
	})
}

// Comprueba que una llamada de esa duración se reparte en citas de esas duraciones y que todas son de esa llamada.
func comprobarCitas(t *testing.T, duracion time.Duration, duracionesEsperadas ...time.Duration) {
	t.Helper()
	llamada := apuntar(t, Pintura, PuedeEsperar, octubre(19, 10, 0), sinMaterial, duracion)
	citas := llamada.Citas()
	var esperadas []Cita
	for _, duracionCita := range duracionesEsperadas {
		esperadas = append(esperadas, Cita{llamada: llamada, duracion: duracionCita})
	}
	comprobar(t, citas, esperadas)
	for _, cita := range citas {
		if cita.llamada != llamada {
			t.Error("la cita no es de la llamada que se ha repartido")
		}
	}
}

// Falla el test si lo obtenido no es lo esperado, y enseña en qué se diferencian.
func comprobar(t *testing.T, obtenido, esperado any) {
	t.Helper()
	if diferencias := cmp.Diff(esperado, obtenido, camposPrivados); diferencias != "" {
		t.Errorf("(-esperado +obtenido):\n%s", diferencias)
	}
}

// Sin fecha de material, la llamada no lo necesita.
var sinMaterial time.Time

// Fecha y hora de octubre de 2026, el mes de los datos de la hoja.
func octubre(dia, hora, minuto int) time.Time {
	return time.Date(2026, time.October, dia, hora, minuto, 0, 0, time.UTC)
}

// Apunta una llamada para un test, que se para si no se puede apuntar.
func apuntar(t *testing.T, tipoTrabajo TipoTrabajo, urgencia Urgencia, momento, materialDesde time.Time, duracion time.Duration, disponibilidad ...DisponibilidadDiaria) *Llamada {
	t.Helper()
	llamada, err := NewLlamada(tipoTrabajo, urgencia, momento, materialDesde, duracion, disponibilidad...)
	if err != nil {
		t.Fatal(err)
	}
	return llamada
}

func TestDesdeCuandoSePuedeIr(t *testing.T) {
	biff.Alternative("una llamada del jueves 15 a las 10:00", func(a *biff.A) {
		llamo := octubre(15, 10, 0)

		a.Alternative("que no necesita material se puede hacer desde que llama", func(a *biff.A) {
			llamada := apuntar(t, Electricidad, Normal, llamo, sinMaterial, 2*time.Hour)
			comprobar(t, llamada.DesdeCuando(), llamo)
		})
		a.Alternative("que necesita material hasta el lunes 19, como la cámara de la carnicería de T8, no se puede hacer antes", func(a *biff.A) {
			llamada := apuntar(t, CamarasFrigorificas, Urgente, llamo, octubre(19, 0, 0), 2*time.Hour)
			comprobar(t, llamada.DesdeCuando(), octubre(19, 0, 0))
		})
		a.Alternative("con el material ya disponible desde antes de llamar se puede hacer desde que llama", func(a *biff.A) {
			llamada := apuntar(t, Electricidad, Normal, llamo, octubre(12, 0, 0), 2*time.Hour)
			comprobar(t, llamada.DesdeCuando(), llamo)
		})
	})
}

func TestTramosQueLeVienenBienAlCliente(t *testing.T) {
	biff.Alternative("un tramo libre del lunes 19 de 17:00 a 19:00", func(a *biff.A) {
		libre := Tramo{inicio: octubre(19, 17, 0), fin: octubre(19, 19, 0)}
		llamadaDeUnClienteQuePuede := func(disponibilidad ...DisponibilidadDiaria) *Llamada {
			return apuntar(t, Otro, Normal, octubre(15, 10, 0), sinMaterial, time.Hour, disponibilidad...)
		}

		a.Alternative("le sirve entero a un cliente que no pone condiciones", func(a *biff.A) {
			llamada := llamadaDeUnClienteQuePuede()
			comprobar(t, llamada.tramosDisponibles(libre), []Tramo{libre})
		})
		a.Alternative("solo le sirve de 18:30 a 19:00 al de la puerta de garaje de T9, que puede de 18:30 a 20:30", func(a *biff.A) {
			llamada := llamadaDeUnClienteQuePuede(NewDisponibilidadDiaria(time.Monday, 18*time.Hour+30*time.Minute, FinHorario))
			esperado := []Tramo{{inicio: octubre(19, 18, 30), fin: octubre(19, 19, 0)}}
			comprobar(t, llamada.tramosDisponibles(libre), esperado)
		})
		a.Alternative("no le sirve a un cliente que solo puede los martes", func(a *biff.A) {
			llamada := llamadaDeUnClienteQuePuede(NewDisponibilidadDiaria(time.Tuesday, InicioHorario, FinHorario))
			comprobar(t, len(llamada.tramosDisponibles(libre)), 0)
		})
		a.Alternative("no le sirve a un cliente que ese día solo puede a partir de las 19:00", func(a *biff.A) {
			llamada := llamadaDeUnClienteQuePuede(NewDisponibilidadDiaria(time.Monday, 19*time.Hour, FinHorario))
			comprobar(t, len(llamada.tramosDisponibles(libre)), 0)
		})
	})
}
