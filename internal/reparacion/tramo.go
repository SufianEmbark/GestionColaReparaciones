package reparacion

import "time"

type Tramo struct {
	inicio time.Time
	fin    time.Time
}

func (tramo Tramo) duracion() time.Duration {
	return tramo.fin.Sub(tramo.inicio)
}

// hora se cuenta desde medianoche.
func aLaHora(dia time.Time, hora time.Duration) time.Time {
	anio, mes, d := dia.Date()
	return time.Date(anio, mes, d, 0, 0, 0, int(hora), dia.Location())
}

func masTarde(a, b time.Time) time.Time {
	if a.After(b) {
		return a
	}
	return b
}

func masTemprano(a, b time.Time) time.Time {
	if a.Before(b) {
		return a
	}
	return b
}
