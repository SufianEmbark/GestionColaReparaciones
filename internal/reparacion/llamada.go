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
	return fmt.Sprintf("no se puede apuntar un trabajo que dura %s", duracionNoPositiva.Duracion)
}

// Sin fecha de material, el trabajo no lo necesita; sin disponibilidad, al cliente le vale cualquier tarde.
func NewLlamada(tipoTrabajo TipoTrabajo, urgencia Urgencia, momento, materialDesde time.Time, duracion time.Duration, disponibilidad ...DisponibilidadDiaria) (*Llamada, error) {
	if duracion <= 0 {
		return nil, DuracionNoPositivaError{Duracion: duracion}
	}
	return &Llamada{
		tipoTrabajo:    tipoTrabajo,
		urgencia:       urgencia,
		momento:        momento,
		materialDesde:  materialDesde,
		duracion:       duracion,
		disponibilidad: disponibilidad,
	}, nil
}

func (llamada *Llamada) Citas() []Cita {
	var citas []Cita
	for pendiente := llamada.duracion; pendiente > 0; pendiente -= DuracionMaximaCita {
		citas = append(citas, Cita{llamada: llamada, duracion: min(pendiente, DuracionMaximaCita)})
	}
	return citas
}

func (llamada *Llamada) DesdeCuando() time.Time {
	if llamada.materialDesde.After(llamada.momento) {
		return llamada.materialDesde
	}
	return llamada.momento
}

func (llamada *Llamada) tramosDisponibles(libre Tramo) []Tramo {
	if len(llamada.disponibilidad) == 0 {
		return []Tramo{libre}
	}
	var tramos []Tramo
	for _, disponible := range llamada.disponibilidad {
		if disponible.dia != libre.inicio.Weekday() {
			continue
		}
		inicio := masTarde(libre.inicio, aLaHora(libre.inicio, disponible.inicio))
		fin := masTemprano(libre.fin, aLaHora(libre.inicio, disponible.fin))
		if inicio.Before(fin) {
			tramos = append(tramos, Tramo{inicio: inicio, fin: fin})
		}
	}
	return tramos
}
