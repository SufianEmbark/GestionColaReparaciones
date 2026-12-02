package reparacion

import (
	"fmt"
	"time"
)

type Reparto struct {
	citasPorInicio map[int64]Cita
}

type SinHuecoError struct {
	Llamada Llamada
}

func (sinHueco SinHuecoError) Error() string {
	return fmt.Sprintf(
		"no hay hueco libre para dar cita a la llamada recibida el %s (tipo de trabajo %d)",
		sinHueco.Llamada.momento.Format(time.RFC3339),
		sinHueco.Llamada.tipoTrabajo,
	)
}
