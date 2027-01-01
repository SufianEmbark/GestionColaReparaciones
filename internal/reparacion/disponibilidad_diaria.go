package reparacion

import "time"

type DisponibilidadDiaria struct {
	dia    time.Weekday
	inicio time.Duration
	fin    time.Duration
}

// inicio y fin se cuentan desde medianoche.
func NewDisponibilidadDiaria(dia time.Weekday, inicio, fin time.Duration) DisponibilidadDiaria {
	return DisponibilidadDiaria{dia: dia, inicio: inicio, fin: fin}
}
