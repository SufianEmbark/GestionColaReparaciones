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

// NewLlamada apunta lo que Haquin sabe en la llamada. Sin fecha de material es que el
// trabajo no lo necesita, y sin disponibilidad es que al cliente le vale cualquier tarde.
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

// DesdeCuando devuelve el primer momento en que se puede ir a la llamada: nunca
// antes de que llame el cliente ni antes de que esté el material, si hace falta.
func (llamada *Llamada) DesdeCuando() time.Time {
	if llamada.materialDesde.After(llamada.momento) {
		return llamada.materialDesde
	}
	return llamada.momento
}

// tramosDisponibles devuelve las partes de un tramo libre en las que puede estar el
// cliente. Si no ha puesto ninguna condición, le sirve el tramo entero.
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
