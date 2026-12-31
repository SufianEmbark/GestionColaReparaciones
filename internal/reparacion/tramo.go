package reparacion

import "time"

// Tramo es un rato de una tarde, de una hora a otra del mismo día.
type Tramo struct {
	inicio time.Time
	fin    time.Time
}

func (tramo Tramo) duracion() time.Duration {
	return tramo.fin.Sub(tramo.inicio)
}

// aLaHora devuelve el momento del mismo día que dia a la hora indicada, contada desde medianoche.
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
