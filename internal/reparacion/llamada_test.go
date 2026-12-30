package reparacion

import (
	"testing"
	"time"

	"github.com/fulldump/biff"
	gocmp "github.com/google/go-cmp/cmp"
	"gotest.tools/v3/assert"
)

// Deja a gotest.tools mirar los campos en minúscula de las citas y las llamadas.
var camposPrivados = gocmp.AllowUnexported(Cita{}, Llamada{})

func TestCitasDeUnaLlamada(t *testing.T) {
	biff.Alternative("una llamada", func(a *biff.A) {
		llamada := &Llamada{}

		a.Alternative("de media hora es una sola cita", func(a *biff.A) {
			llamada.duracion = 30 * time.Minute
			comprobarCitas(t, llamada, 30*time.Minute)
		})
		a.Alternative("de 3 horas justas, como pintar la fachada de T3, es una sola cita", func(a *biff.A) {
			llamada.duracion = 3 * time.Hour
			comprobarCitas(t, llamada, 3*time.Hour)
		})
		a.Alternative("de 5 horas es una cita de 3 y otra de 2", func(a *biff.A) {
			llamada.duracion = 5 * time.Hour
			comprobarCitas(t, llamada, 3*time.Hour, 2*time.Hour)
		})
		a.Alternative("de 7 horas son dos citas de 3 y una de 1", func(a *biff.A) {
			llamada.duracion = 7 * time.Hour
			comprobarCitas(t, llamada, 3*time.Hour, 3*time.Hour, time.Hour)
		})
		a.Alternative("sin duración da DuracionNoPositivaError", func(a *biff.A) {
			_, err := llamada.Citas()
			assert.DeepEqual(t, err, error(DuracionNoPositivaError{Duracion: 0}))
		})
	})
}

// Comprueba que la llamada se reparte en citas con esas duraciones y que todas son de esa llamada.
func comprobarCitas(t *testing.T, llamada *Llamada, duraciones ...time.Duration) {
	t.Helper()
	citas, err := llamada.Citas()
	assert.NilError(t, err)
	var esperadas []Cita
	for _, duracion := range duraciones {
		esperadas = append(esperadas, Cita{llamada: llamada, duracion: duracion})
	}
	assert.DeepEqual(t, citas, esperadas, camposPrivados)
	for _, cita := range citas {
		assert.Assert(t, cita.llamada == llamada, "la cita no es de la llamada que se ha repartido")
	}
}
