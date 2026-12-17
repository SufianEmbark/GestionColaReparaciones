package reparacion

import (
	"fmt"
	"time"
)

type Llamada struct {
	tipoTrabajo    TipoTrabajo
	urgencia       Urgencia
	momento        time.Time
	materialDesde  time.Time
	duracion       time.Duration
	disponibilidad []DisponibilidadDiaria
}

type DuracionNoPositivaError struct {
	Duracion time.Duration
}

func (duracionNoPositiva DuracionNoPositivaError) Error() string {
	return fmt.Sprintf("no se puede dar cita a un trabajo que dura %s", duracionNoPositiva.Duracion)
}

func (llamada *Llamada) Citas() ([]Cita, error) {
	if llamada.duracion <= 0 {
		return nil, DuracionNoPositivaError{Duracion: llamada.duracion}
	}
	var citas []Cita
	for pendiente := llamada.duracion; pendiente > 0; pendiente -= DuracionMaximaCita {
		citas = append(citas, Cita{llamada: llamada, duracion: min(pendiente, DuracionMaximaCita)})
	}
	return citas, nil
}
