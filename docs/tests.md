# Herramientas de test

## Biblioteca de aserciones

### Criterios

1. Que compare las fechas por el instante sin tener que programarlo yo, también cuando van dentro de una llamada o de una lista de citas. El problema son fechas casi todo el rato: cuándo llamó el cliente, desde cuándo hay material, qué día es cada cita. En Go, dos fechas del mismo instante salen distintas si llevan distinta zona horaria (en invierno, las 17:00 en Madrid son las 16:00 en UTC), y la documentación de `time` dice que se comparen con `Equal`. Si el test espera una fecha y el código la ha construido en otra zona, falla aunque el código esté bien.
2. Si empatan, lo que tarda `go test -count=1` con el mismo test escrito con cada una, medido con hyperfine, porque lanzo los tests cada vez que cambio el código. Si la diferencia entre dos es menor que su desviación, empatan.

## Framework de tests

### Criterios

1. Que prepare lo que necesita cada caso antes de lanzarlo, sin tener que programarlo yo en cada test. Casi todos los tests parten de un reparto con citas ya dadas (#15, #35, #38, #39), y el reparto cambia al añadirle citas. Si un caso añade una cita y el siguiente usa el mismo reparto, hereda esa cita y falla aunque el código esté bien.
2. Si empatan, lo que tarda `go test -count=1` con el mismo test escrito con cada uno, medido igual que en las aserciones.

## Herramienta para ejecutar los tests

### Criterios

1. Que pueda lanzar los tests sin escribir nada dentro del repositorio, porque en el objetivo 5 el contenedor monta el código en solo lectura.
2. Si cumplen varias, lo que tarda en lanzar los mismos tests, medido con hyperfine.
