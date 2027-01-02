package reparacion

import "time"

type DisponibilidadDiaria struct {
	dia    time.Weekday
	inicio time.Duration
	fin    time.Duration
}

func NewDisponibilidadDiaria(dia time.Weekday, inicio, fin time.Duration) DisponibilidadDiaria {
	return DisponibilidadDiaria{dia: dia, inicio: inicio, fin: fin}
}
