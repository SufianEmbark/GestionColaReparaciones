# Elección del gestor de tareas

Las medidas están en [medidas.md](medidas.md) y los criterios, fijados antes de medir, en el [issue #32](https://github.com/SufianEmbark/GestionColaReparaciones/issues/32#issuecomment-7673645193).

**Velocidad.** La referencia, `gofmt -e -l .` sin herramienta, tarda 0,0127 s en `check`, así que el límite es 0,0381 s. grog tarda 0,5297 s, más de 40 veces la referencia, y queda descartada. En la instalación ninguna supera el triple de la media de las demás: la más lenta es lets, con 2,99 s frente a un límite de unos 3,6 s.

**Mantenimiento.** De las cuatro que quedan:

- 1build tuvo su último commit el 3 de marzo de 2026, hace más de seis meses, y queda descartada.
- lets tiene 239 commits en el último año, más de 50, y queda descartada.
- taskctl (46 commits) y rex (27) cumplen las dos condiciones.

Por eso elijo **rex**, la que menos commits ha tenido en el último año. Su versión es la 0.5.0, así que puede haber cambios que rompan la configuración, pero en este proyecto es una sola línea por tarea y se adaptaría enseguida.
