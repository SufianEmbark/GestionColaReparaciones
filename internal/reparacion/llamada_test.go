package reparacion

import (
	"errors"
	"testing"
	"time"
)

func TestCitasDeUnaLlamada(t *testing.T) {
	casos := []struct {
		nombre     string
		duracion   time.Duration
		duraciones []time.Duration
	}{
		{"media hora es una sola cita", 30 * time.Minute, []time.Duration{30 * time.Minute}},
		{"3 horas justas, como pintar la fachada de T3, son una sola cita", 3 * time.Hour, []time.Duration{3 * time.Hour}},
		{"5 horas son una cita de 3 y otra de 2", 5 * time.Hour, []time.Duration{3 * time.Hour, 2 * time.Hour}},
		{"7 horas son dos citas de 3 y una de 1", 7 * time.Hour, []time.Duration{3 * time.Hour, 3 * time.Hour, time.Hour}},
	}
	for _, caso := range casos {
		t.Run(caso.nombre, func(t *testing.T) {
			llamada := Llamada{duracion: caso.duracion}
			citas, err := llamada.Citas()
			if err != nil {
				t.Fatalf("no tenía que dar error y ha dado: %v", err)
			}
			if len(citas) != len(caso.duraciones) {
				t.Fatalf("salen %d citas y tenían que salir %d", len(citas), len(caso.duraciones))
			}
			for i, cita := range citas {
				if cita.duracion != caso.duraciones[i] {
					t.Errorf("la cita %d dura %s y tenía que durar %s", i+1, cita.duracion, caso.duraciones[i])
				}
				if cita.llamada != &llamada {
					t.Errorf("la cita %d no es de la llamada que se ha repartido", i+1)
				}
			}
		})
	}
}

func TestCitasDeUnaLlamadaSinDuracion(t *testing.T) {
	llamada := Llamada{duracion: 0}
	_, err := llamada.Citas()
	var sinDuracion DuracionNoPositivaError
	if !errors.As(err, &sinDuracion) {
		t.Errorf("tenía que dar DuracionNoPositivaError y ha dado: %v", err)
	}
}
