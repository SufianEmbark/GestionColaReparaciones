# Elección del gestor de tareas

Las medidas están en [medidas.md](medidas.md).

## Criterios

Fijados en el [issue #32](https://github.com/SufianEmbark/GestionColaReparaciones/issues/32#issuecomment-7673645193) antes de medir:

1. **Velocidad (filtro).** Se descarta la herramienta que tarde más de 3 veces la referencia, `gofmt -e -l .` sin herramienta, en `check`, o más de 3 veces la media de las demás en instalarse. El proyecto es sencillo y no necesita tareas especialmente rápidas, así que la velocidad solo sirve para descartar las que se alejen claramente.
2. **Mantenimiento.** Lo más importante es no tener que retocar la configuración del proyecto ni sustituir la herramienta. Por eso, entre las que pasen el filtro:
   - Tiene que haber tenido algún commit en los últimos 6 meses. Es poco tiempo para que se quede desactualizada, y suficiente para que otros usuarios hayan encontrado los problemas de las versiones nuevas antes que el proyecto.
   - No puede tener más de 50 commits en el último año, más o menos uno por semana, que es un ritmo de cambios que se puede seguir.
   - Entre las que cumplan las dos condiciones, gana la que menos commits tenga en el último año.

## Aplicación

**Velocidad.** La referencia, `gofmt -e -l .` sin herramienta, tarda 0,0127 s en `check`, así que el límite es 0,0381 s. grog tarda 0,5297 s, más de 40 veces la referencia, y queda descartada. En la instalación ninguna supera el triple de la media de las demás: la más lenta es lets, con 2,99 s frente a un límite de unos 3,6 s.

**Mantenimiento.** De las cuatro que quedan:

- 1build tuvo su último commit el 3 de marzo de 2026, hace más de seis meses, y queda descartada.
- lets tiene 239 commits en el último año, más de 50, y queda descartada.
- taskctl (46 commits) y rex (27) cumplen las dos condiciones.

Por eso elijo **rex**, la que menos commits ha tenido en el último año. Su versión es la 0.5.0, así que puede haber cambios que rompan la configuración, pero en este proyecto es una sola línea por tarea y se adaptaría enseguida.
