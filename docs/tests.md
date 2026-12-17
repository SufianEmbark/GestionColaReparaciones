# Herramientas de test

## Biblioteca de aserciones

Es lo que compara el resultado que da una función con el que tiene que dar, y marca el test como fallido si no coinciden.

### Criterios

1. Lo que tarda `go test -count=1` con el mismo test escrito con cada opción, medido con hyperfine, porque los tests se lanzan cada vez que se cambia el código (la F de FIRST). Si la diferencia entre dos es menor que su desviación, empatan.
2. Si empatan, gana la que no use ningún otro proyecto de la asignatura, para no repetir lo que ya hay.

## Framework de tests

Es lo que organiza los tests: los agrupa por casos con un nombre, para saber cuál falla.

### Criterios

1. Lo que tarda `go test -count=1` con el mismo test escrito con cada opción, medido con hyperfine (la F de FIRST). Si la diferencia entre dos es menor que su desviación, empatan.
2. Si empatan, gana el que no use ningún otro proyecto de la asignatura.

## Herramienta para ejecutar los tests

Es la orden que busca los tests, los compila, los lanza e informa de cuáles pasan y cuáles fallan.

### Criterios

1. Que no escriba ficheros dentro del repositorio al lanzar los tests, porque en el objetivo 5 no se podrá escribir en el directorio de los fuentes.
2. Si cumplen varias, gana la que menos tarde en lanzar los mismos tests, medido con hyperfine.
