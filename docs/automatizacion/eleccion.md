# Elección del gestor de dependencias y del gestor de tareas

## Gestor de dependencias

Se elige Go Modules, el sistema oficial de gestión de dependencias integrado en Go ([referencia](https://go.dev/ref/mod)). Las alternativas anteriores ya no se mantienen: [dep](https://github.com/golang/dep) está archivado y [Glide](https://github.com/Masterminds/glide) recomienda en su README usar los módulos de Go, así que es la única opción y no hay que instalar nada aparte de Go.

## Gestor de tareas

Las medidas están en [medidas.md](medidas.md).

### Criterios

Fijados en el [issue #32](https://github.com/SufianEmbark/GestionColaReparaciones/issues/32#issuecomment-7741274350) antes de medir:

1. **Mantenimiento.** Lo más importante es no tener que retocar la configuración del proyecto ni sustituir la herramienta. Por eso:
   - Tiene que haber tenido algún commit en los últimos 6 meses. Es poco tiempo para que se quede desactualizada, y suficiente para que otros usuarios hayan encontrado los problemas de las versiones nuevas antes que el proyecto.
   - No puede tener más de 50 commits en el último año, más o menos uno por semana, que es un ritmo de cambios que se puede seguir.
   - Entre las que cumplan las dos condiciones, gana la que menos commits tenga en el último año.
2. **Velocidad (desempate).** Si dos herramientas empatan en commits, gana la que menos tarde en instalarse y, si también empatan, la que menos tarde en ejecutar `check`. Va detrás del mantenimiento porque el proyecto es sencillo y no necesita tareas especialmente rápidas. La instalación va primero porque en los contenedores y en la integración continua se hace cada vez, y tarda mucho más que lo que cada herramienta añade a `check`.

### Aplicación

- 1build tuvo su último commit el 3 de marzo de 2026, hace más de seis meses, y queda descartada.
- lets (239 commits en el último año) y grog (126) pasan de 50, y quedan descartadas.
- taskctl (46 commits) y rex (27) cumplen las dos condiciones.

Por eso elijo **rex**, la que menos commits ha tenido en el último año. Como no empata con taskctl, no hace falta desempatar por velocidad. Su versión es la 0.5.0, así que puede haber cambios que rompan la configuración, pero en este proyecto es una sola línea por tarea y se adaptaría enseguida.
