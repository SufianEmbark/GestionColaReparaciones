package reparacion

import "time"

const DuracionMaximaCita = 3 * time.Hour

type Cita struct {
	llamada  *Llamada
	duracion time.Duration
}
