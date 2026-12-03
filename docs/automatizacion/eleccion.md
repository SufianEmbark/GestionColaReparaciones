# Elección del gestor de tareas

Las medidas están en [medidas.md](medidas.md).

En la instalación y en la tarea `check`, cuatro de las cinco herramientas dan resultados muy parecidos: entre 0,64 y 0,83 s para instalarse y entre 0,0760 y 0,0775 s para `check`, apenas por encima de los 0,0731 s de `go build ./...` sin ninguna herramienta. grog es la excepción: tarda casi el doble en instalarse y unas siete veces más en `check`, así que la descarto.

Como entre las demás la velocidad apenas cambia, y el proyecto no necesita que estas tareas sean especialmente rápidas, el criterio que decide es el mantenimiento: que la herramienta cambie poco, para no tener que adaptar el proyecto a cada versión, pero que siga manteniéndose, para no tener que sustituirla más adelante.

- lets (239 commits en el último año) y grog (133) cambian mucho.
- 1build cambia muy poco (22), pero su último commit es de marzo de 2026, hace nueve meses.
- taskctl tuvo su último commit en julio de 2026.
- rex tiene pocos commits en el último año (27) y el último es de noviembre de 2026.

Por eso elijo **rex**: es la que menos cambia de las que siguen actualizándose. Su versión es la 0.5.0, así que puede haber cambios que rompan la configuración, pero en este proyecto es una sola línea por tarea y se adaptaría enseguida.
