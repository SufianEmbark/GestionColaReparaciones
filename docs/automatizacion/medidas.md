# Medidas de los gestores de tareas

Medidas hechas en WSL (Ubuntu) con Go 1.27.3 instalado en el espacio del usuario, sobre una copia del repositorio en el sistema de ficheros de Linux. Cada herramienta se instala sin root, descargando el binario de su última versión en `~/.local/bin`, que es la forma más rápida de instalarlas.

El script [`medir.sh`](medir.sh) borra antes la caché de Go y mide:

- **Instalación:** lo que tarda en descargarse e instalarse la herramienta.
- **check:** la media de 10 ejecuciones de la tarea `check`, que solo ejecuta `go build ./...`, después de una primera ejecución que no cuenta.

La primera fila es `go build ./...` sin ninguna herramienta, como referencia de lo que añade cada una.

| Herramienta | Versión | Instalación | check | Captura |
|---|---|---|---|---|
| ninguna (`go build ./...`) | — | — | 0,0731 s | [referencia](referencia.png) |
| [taskctl](https://github.com/taskctl/taskctl) | 1.4.2 | 0,74 s | 0,0760 s | [taskctl](taskctl.png) |
| [lets](https://github.com/lets-cli/lets) | 0.0.64 | 0,83 s | 0,0775 s | [lets](lets.png) |
| [1build](https://github.com/gopinath-langote/1build) | 1.10.4 | 0,64 s | 0,0765 s | [1build](1build.png) |
| [rex](https://github.com/croviatrust/rex) | 0.5.0 | 0,69 s | 0,0760 s | [rex](rex.png) |
| [grog](https://github.com/chrismatix/grog) | 0.50.0 | 1,33 s | 0,5333 s | [grog](grog.png) |


## Mantenimiento

Fecha del último commit y número de commits en el último año de cada herramienta, contados el 3 de diciembre de 2026 a partir de su historial de git ([captura](mantenimiento.png)).

| Herramienta | Último commit | Commits en el último año |
|---|---|---|
| taskctl | 2026-07-19 | 46 |
| lets | 2026-08-10 | 239 |
| 1build | 2026-03-03 | 22 |
| rex | 2026-11-25 | 27 |
| grog | 2026-11-19 | 133 |
