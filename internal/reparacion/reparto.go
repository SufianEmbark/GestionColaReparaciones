package reparacion

import (
	"fmt"
	"slices"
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

// diasPorSemana es cada cuánto se repite la disponibilidad de los clientes.
const diasPorSemana = 7

// DarCitas reparte la llamada en citas y le da a cada una el primer hueco que
// respeta el horario, el material, la disponibilidad del cliente y las citas ya
// dadas, cada una en una tarde distinta. Si alguna no cabe, no da ninguna.
func (reparto *Reparto) DarCitas(llamada *Llamada) error {
	citas := llamada.Citas()
	desde := llamada.DesdeCuando()
	// Pasada una semana desde la última cita ya dada, todas las tardes están libres:
	// si en esa semana no cabe, no cabe nunca.
	limite := masTarde(desde, reparto.finUltimaCita()).AddDate(0, 0, diasPorSemana)
	inicios := make([]time.Time, 0, len(citas))
	for _, cita := range citas {
		inicio, hayHueco := reparto.primerHueco(cita, desde, limite)
		if !hayHueco {
			return SinHuecoError{Llamada: *llamada}
		}
		inicios = append(inicios, inicio)
		desde = aLaHora(inicio, 0).AddDate(0, 0, 1)
	}
	if reparto.citasPorInicio == nil {
		reparto.citasPorInicio = map[int64]Cita{}
	}
	for i, cita := range citas {
		reparto.citasPorInicio[inicios[i].Unix()] = cita
	}
	return nil
}

func (reparto *Reparto) primerHueco(cita Cita, desde, limite time.Time) (time.Time, bool) {
	for dia := aLaHora(desde, 0); dia.Before(limite); dia = dia.AddDate(0, 0, 1) {
		if dia.Weekday() < PrimerDiaLaborable || dia.Weekday() > UltimoDiaLaborable {
			continue
		}
		tarde := Tramo{inicio: masTarde(desde, aLaHora(dia, InicioHorario)), fin: aLaHora(dia, FinHorario)}
		for _, libre := range reparto.tramosLibres(tarde) {
			for _, disponible := range cita.llamada.tramosDisponibles(libre) {
				if disponible.duracion() >= cita.duracion {
					return disponible.inicio, true
				}
			}
		}
	}
	return time.Time{}, false
}

// tramosLibres devuelve las partes de la tarde que no ocupa ninguna cita.
func (reparto *Reparto) tramosLibres(tarde Tramo) []Tramo {
	var libres []Tramo
	inicio := tarde.inicio
	for _, ocupado := range reparto.tramosOcupados() {
		if !ocupado.fin.After(inicio) || !ocupado.inicio.Before(tarde.fin) {
			continue
		}
		if ocupado.inicio.After(inicio) {
			libres = append(libres, Tramo{inicio: inicio, fin: ocupado.inicio})
		}
		inicio = masTarde(inicio, ocupado.fin)
	}
	if inicio.Before(tarde.fin) {
		libres = append(libres, Tramo{inicio: inicio, fin: tarde.fin})
	}
	return libres
}

// tramosOcupados devuelve lo que ocupa cada cita, ordenado por la hora de inicio.
func (reparto *Reparto) tramosOcupados() []Tramo {
	var ocupados []Tramo
	for inicio, cita := range reparto.citasPorInicio {
		empieza := time.Unix(inicio, 0)
		ocupados = append(ocupados, Tramo{inicio: empieza, fin: empieza.Add(cita.duracion)})
	}
	slices.SortFunc(ocupados, func(a, b Tramo) int { return a.inicio.Compare(b.inicio) })
	return ocupados
}

func (reparto *Reparto) finUltimaCita() time.Time {
	var fin time.Time
	for _, ocupado := range reparto.tramosOcupados() {
		fin = masTarde(fin, ocupado.fin)
	}
	return fin
}

// BloqueMetrica es lo que dura cada bloque en que se divide el horario para la métrica.
const BloqueMetrica = 30 * time.Minute

// HorasMuertas devuelve el tiempo del horario en que no hay ninguna cita habiendo
// algún trabajo que se podría hacer: ya llamado, sin terminar, con el material y con
// el cliente disponible. Se cuenta en bloques de media hora.
func (reparto *Reparto) HorasMuertas() time.Duration {
	visitas := reparto.visitasPorLlamada()
	if len(visitas) == 0 {
		return 0
	}
	var primeraLlamada time.Time
	for llamada := range visitas {
		if primeraLlamada.IsZero() || llamada.momento.Before(primeraLlamada) {
			primeraLlamada = llamada.momento
		}
	}
	ocupados := reparto.tramosOcupados()
	var muertas time.Duration
	for dia := aLaHora(primeraLlamada, 0); dia.Before(reparto.finUltimaCita()); dia = dia.AddDate(0, 0, 1) {
		if dia.Weekday() < PrimerDiaLaborable || dia.Weekday() > UltimoDiaLaborable {
			continue
		}
		for inicio := aLaHora(dia, InicioHorario); inicio.Before(aLaHora(dia, FinHorario)); inicio = inicio.Add(BloqueMetrica) {
			bloque := Tramo{inicio: inicio, fin: inicio.Add(BloqueMetrica)}
			if !algunoSolapa(ocupados, bloque) && algunaSePodiaHacer(visitas, bloque) {
				muertas += BloqueMetrica
			}
		}
	}
	return muertas
}

// visitasDeUnaLlamada guarda cuándo empieza la primera visita de una llamada y cuándo acaba la última.
type visitasDeUnaLlamada struct {
	primera time.Time
	fin     time.Time
}

func (reparto *Reparto) visitasPorLlamada() map[*Llamada]visitasDeUnaLlamada {
	visitas := map[*Llamada]visitasDeUnaLlamada{}
	for inicio, cita := range reparto.citasPorInicio {
		empieza := time.Unix(inicio, 0)
		acaba := empieza.Add(cita.duracion)
		deLaLlamada, yaEsta := visitas[cita.llamada]
		if !yaEsta || empieza.Before(deLaLlamada.primera) {
			deLaLlamada.primera = empieza
		}
		deLaLlamada.fin = masTarde(deLaLlamada.fin, acaba)
		visitas[cita.llamada] = deLaLlamada
	}
	return visitas
}

func algunoSolapa(ocupados []Tramo, bloque Tramo) bool {
	for _, ocupado := range ocupados {
		if ocupado.inicio.Before(bloque.fin) && ocupado.fin.After(bloque.inicio) {
			return true
		}
	}
	return false
}

func algunaSePodiaHacer(visitas map[*Llamada]visitasDeUnaLlamada, bloque Tramo) bool {
	for llamada, deLaLlamada := range visitas {
		pendiente := !llamada.momento.After(bloque.inicio) && bloque.inicio.Before(deLaLlamada.fin)
		conMaterial := !llamada.materialDesde.After(bloque.inicio)
		disponibles := llamada.tramosDisponibles(bloque)
		puedeElCliente := len(disponibles) == 1 && disponibles[0].duracion() == bloque.duracion()
		if pendiente && conMaterial && puedeElCliente {
			return true
		}
	}
	return false
}

// PeoresEsperas devuelve, para cada urgencia, la mayor espera de un cliente desde
// que llama hasta su primera visita.
func (reparto *Reparto) PeoresEsperas() map[Urgencia]time.Duration {
	peores := map[Urgencia]time.Duration{}
	for llamada, visitas := range reparto.visitasPorLlamada() {
		peores[llamada.urgencia] = max(peores[llamada.urgencia], visitas.primera.Sub(llamada.momento))
	}
	return peores
}

// MejorQue dice si este reparto es mejor que otro de los mismos trabajos: primero
// gana el que deja menos horas muertas y, si empatan, el que hace esperar menos a
// los urgentes, después a los normales y por último a los que pueden esperar.
func (reparto *Reparto) MejorQue(otro *Reparto) bool {
	if muertas, otrasMuertas := reparto.HorasMuertas(), otro.HorasMuertas(); muertas != otrasMuertas {
		return muertas < otrasMuertas
	}
	esperas, otrasEsperas := reparto.PeoresEsperas(), otro.PeoresEsperas()
	for _, urgencia := range []Urgencia{Urgente, Normal, PuedeEsperar} {
		if esperas[urgencia] != otrasEsperas[urgencia] {
			return esperas[urgencia] < otrasEsperas[urgencia]
		}
	}
	return false
}
