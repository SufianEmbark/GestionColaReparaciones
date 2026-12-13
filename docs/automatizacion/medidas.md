# Medidas de los gestores de tareas

Medidas hechas en WSL (Ubuntu) con Go 1.27.3 instalado en el espacio del usuario, sobre una copia del repositorio en el sistema de ficheros de Linux. Cada herramienta se instala sin root, descargando el binario de su última versión en `~/.local/bin`, que es la forma más rápida de instalarlas.

El script [`medir.sh`](medir.sh) borra antes la caché de Go y mide:

- **Instalación:** lo que tarda en descargarse e instalarse la herramienta.
- **check:** la media de 10 ejecuciones de la tarea `check`, que solo ejecuta `gofmt -e -l .`, después de una primera ejecución que no cuenta.

Los criterios para comparar las herramientas están fijados en el [issue #32](https://github.com/SufianEmbark/GestionColaReparaciones/issues/32#issuecomment-7673645193).

## Velocidad

La primera medida es `gofmt -e -l .` sin ninguna herramienta, como referencia de lo que añade cada una.

- Referencia, sin herramienta: check 0,0127 s ([captura](referencia.png)).
- [taskctl](https://github.com/taskctl/taskctl) 1.4.2: instalación 0,83 s, check 0,0163 s ([captura](taskctl.png)).
- [lets](https://github.com/lets-cli/lets) 0.0.64: instalación 2,99 s, check 0,0235 s ([captura](lets.png)).
- [1build](https://github.com/gopinath-langote/1build) 1.10.4: instalación 0,83 s, check 0,0188 s ([captura](1build.png)).
- [rex](https://github.com/croviatrust/rex) 0.5.0: instalación 0,87 s, check 0,0156 s ([captura](rex.png)).
- [grog](https://github.com/chrismatix/grog) 0.50.0: instalación 2,30 s, check 0,5297 s ([captura](grog.png)).

## Mantenimiento

Fecha del último commit y número de commits en el último año de cada herramienta, contados el 13 de diciembre de 2026 a partir de su historial de git ([captura](mantenimiento.png)).

- taskctl: último commit el 2026-07-19, 46 commits en el último año.
- lets: último commit el 2026-08-10, 239 commits en el último año.
- 1build: último commit el 2026-03-03, 22 commits en el último año.
- rex: último commit el 2026-11-25, 27 commits en el último año.
- grog: último commit el 2026-11-19, 126 commits en el último año.
