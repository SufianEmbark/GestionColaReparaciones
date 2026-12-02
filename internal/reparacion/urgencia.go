package reparacion

type Urgencia uint8

const (
	PuedeEsperar Urgencia = iota + 1
	Normal
	Urgente
)
