package reparacion

import "time"

type DisponibilidadDiaria struct {
	dia    time.Weekday
	inicio time.Duration
	fin    time.Duration
}

// NewDisponibilidadDiaria apunta que el cliente puede un día de la semana de una hora a
// otra, contadas desde medianoche.
func NewDisponibilidadDiaria(dia time.Weekday, inicio, fin time.Duration) DisponibilidadDiaria {
	return DisponibilidadDiaria{dia: dia, inicio: inicio, fin: fin}
}
