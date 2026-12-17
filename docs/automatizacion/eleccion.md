# Elección del gestor de dependencias y del gestor de tareas

## Gestor de dependencias

Se elige Go Modules, el sistema oficial de gestión de dependencias integrado en Go ([referencia](https://go.dev/ref/mod)). Las alternativas anteriores ya no se mantienen: [dep](https://github.com/golang/dep) está archivado y [Glide](https://github.com/Masterminds/glide) recomienda en su README usar los módulos de Go, así que es la única opción y no hay que instalar nada aparte de Go.

## Gestor de tareas

Después de la revisión en clase, el único criterio es la velocidad ([issue #32](https://github.com/SufianEmbark/GestionColaReparaciones/issues/32)): gana la que menos tarde en instalarse y, si empatan, la que menos tarde en ejecutar `check`. La instalación va primero porque en los contenedores y en la integración continua se hace cada vez, y tarda mucho más que lo que cada herramienta añade a `check`.

Medidas con hyperfine:

- [taskctl](https://github.com/taskctl/taskctl) 1.4.2: instalación 1,286 s ± 0,563 s, check 5,7 ms ± 0,6 ms ([captura](taskctl.png)).
- [lets](https://github.com/lets-cli/lets) 0.0.64: instalación 2,149 s ± 0,830 s, check 10,8 ms ± 1,1 ms ([captura](lets.png)).
- [1build](https://github.com/gopinath-langote/1build) 1.10.4: instalación 1,111 s ± 0,572 s, check 6,0 ms ± 0,6 ms ([captura](1build.png)).
- [rex](https://github.com/croviatrust/rex) 0.5.0: instalación 0,567 s ± 0,224 s, check 5,0 ms ± 0,4 ms ([captura](rex.png)).
- [grog](https://github.com/chrismatix/grog) 0.50.0: instalación 9,078 s ± 4,944 s, check 518,9 ms ± 0,9 ms ([captura](grog.png)).

rex es la que menos tarda en instalarse (0,567 s, frente a 1,111 s de 1build, que es la siguiente) y también en ejecutar `check` (5,0 ms). Además, es una herramienta nueva (versión 0.5.0), distinta de las que se usan habitualmente, y por eso no la descarto. Por eso elijo **rex**. Si cambia su formato, en este proyecto es una sola línea por tarea y se adaptaría enseguida.
