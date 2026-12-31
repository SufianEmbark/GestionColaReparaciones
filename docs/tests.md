# Herramientas de test

Las opciones de cada nivel las saco de la sección [Testing Frameworks de awesome-go](https://github.com/avelino/awesome-go#testing-frameworks). Mis tests llaman a funciones del modelo y comprueban lo que devuelven, así que dejo fuera las que son para probar APIs HTTP, bases de datos, contenedores, cobertura o programas de terminal.

## Biblioteca de aserciones

### Criterios

1. Que compare las fechas por el instante sin tener que programarlo yo, también cuando van dentro de una llamada o de una lista de citas. El problema son fechas casi todo el rato: cuándo llamó el cliente, desde cuándo hay material, qué día es cada cita. En Go, dos fechas del mismo instante salen distintas si llevan distinta zona horaria (en invierno, las 17:00 en Madrid son las 16:00 en UTC), y la documentación de `time` dice que se comparen con `Equal`. Si el test espera una fecha y el código la ha construido en otra zona, falla aunque el código esté bien.
2. Si empatan, lo que tarda `go test -count=1` con el mismo test escrito con cada una, medido con hyperfine, porque lanzo los tests cada vez que cambio el código. Si la diferencia entre dos es menor que su desviación, empatan.

### Opciones

- Sin biblioteca: un `if` con `reflect.DeepEqual` y `t.Errorf`, del paquete estándar `testing`.
- [assert](https://github.com/go-playground/assert), [be](https://github.com/carlmjohnson/be), [go-testdeep](https://github.com/maxatome/go-testdeep), [go-testpredicate](https://github.com/maargenton/go-testpredicate), [gocrest](https://github.com/corbym/gocrest), [Gomega](https://github.com/onsi/gomega), [gotest.tools](https://github.com/gotestyourself/gotest.tools), [Hamcrest](https://github.com/rdrdr/hamcrest), [is](https://github.com/matryer/is), [should](https://github.com/Kairum-Labs/should), [Testify](https://github.com/stretchr/testify), [trial](https://github.com/jgroeneveld/trial) y [Tt](https://github.com/vcaesar/tt).
- [got](https://github.com/ysmood/got) y [testza](https://github.com/MarvinJWendt/testza), que traen aserciones además de otras cosas.
- [go-cmp](https://github.com/google/go-cmp), que tiene una sola aserción: compara dos valores y dice en qué se diferencian.

### Pruebas

He escrito el mismo test con cada opción, en una carpeta aparte con una copia de `internal/reparacion`. Una llamada de 5 horas recibida el 12/01/2027 a las 17:00 en Madrid tiene que dar las mismas citas, una de 3 horas y otra de 2, que esa misma llamada guardada en UTC, a las 16:00, porque es el mismo instante (`TestMismoInstante`). Para comprobar que ninguna pasa sin mirar, también comparo con la llamada una hora más tarde, que tiene que fallar en todas (`TestOtraHora`).

![Resultado del test de fechas con cada opción](img/aserciones-fechas.png)

- gotest.tools pasa el primer test con `assert.DeepEqual`, pasándole la opción `AllowUnexported` de go-cmp con `Cita` y `Llamada`, porque sus campos van en minúscula. Sin esa opción no puede mirar dentro y el test falla.
- go-cmp también lo pasa.
- El resto falla aunque el instante sea el mismo, porque no compara las fechas con `Equal`.
- Hamcrest no compila con el Go actual.
- En el segundo test fallan todas, así que todas detectan una fecha distinta de verdad.

Como go-cmp y gotest.tools cumplen el primer criterio, mido con hyperfine lo que tarda `go test -count=1` con cada una (`--warmup 3 --runs 30 -N`). Lanzo solo `TestMismoInstante`, porque `TestOtraHora` falla a propósito:

![Tiempo de go test con go-cmp y con gotest.tools](img/aserciones-tiempo.png)

go-cmp (226,1 ± 7,8 ms) tarda 13 ms menos que gotest.tools (239,1 ± 7,0 ms). Es más que la desviación de las dos, así que no empatan.

### Decisión

go-cmp, porque cumple el primer criterio y, de las dos que lo cumplen, es la que tarda menos.

## Framework de tests

### Criterios

1. Que prepare lo que necesita cada caso antes de lanzarlo, sin tener que programarlo yo en cada test. Casi todos los tests parten de un reparto con citas ya dadas (#15, #35, #38, #39), y el reparto cambia al añadirle citas. Si un caso añade una cita y el siguiente usa el mismo reparto, hereda esa cita y falla aunque el código esté bien.
2. Si empatan, lo que tarda `go test -count=1` con el mismo test escrito con cada uno, medido igual que en las aserciones.

### Opciones

- El paquete estándar [testing](https://pkg.go.dev/testing).
- [axiom](https://github.com/Nikita-Filonov/axiom), [biff](https://github.com/fulldump/biff), [Ginkgo](https://onsi.github.io/ginkgo/), [goblin](https://github.com/franela/goblin), [gocheck](https://labix.org/gocheck), [GoConvey](https://github.com/smartystreets/goconvey), [godog](https://github.com/cucumber/godog), [gogiven](https://github.com/corbym/gogiven), [gospecify](https://github.com/stesla/gospecify), [gosuite](https://github.com/pavlo/gosuite), [got](https://github.com/ysmood/got), [testcase](https://github.com/adamluzsi/testcase), [Testo](https://github.com/ozontech/testo) y la suite de [Testify](https://github.com/stretchr/testify).

No cuento [fixenv](https://github.com/rekby/fixenv), que se usa dentro de los tests de `testing` pero no los organiza, ni [gherkingen](https://github.com/hedhyw/gherkingen), que solo genera código.


### Pruebas

He escrito el mismo test con cada opción, en una carpeta aparte con una copia de `internal/reparacion`. El reparto de partida ya tiene una cita el lunes 11/01/2027 a las 17:00. Un caso le da otra el lunes a las 19:00 y el otro, el martes a las 17:00, y los dos esperan dos citas. El reparto de partida lo preparo una sola vez, en el sitio que tiene cada framework para preparar cada caso. Si los dos casos comparten el mismo reparto, el que vaya segundo encuentra tres citas y falla, se lancen en el orden que se lancen.

![Resultado del test del reparto con cada framework](img/framework-preparacion.png)

- `testing` y gogiven fallan: no tienen dónde preparar algo antes de cada caso, así que el reparto se prepara una vez para los dos.
- gospecify no se puede usar con `go test`: es de antes de Go 1 y es un programa, no un paquete que se pueda importar.
- Los otros doce pasan.

Entre los doce mido el tiempo con hyperfine, lanzando `go test -count=1` con cada carpeta (`--warmup 3 --runs 30 -N`):

![Tiempo de go test con cada framework](img/framework-tiempo.png)

goblin (157,5 ± 4,3 ms) y biff (162,1 ± 4,8 ms) empatan: se llevan 4,6 ms, menos que la desviación de biff. El siguiente, GoConvey (170,5 ± 4,2 ms), ya está a 8,4 ms de biff.

Como la biblioteca de aserciones ya está elegida, he probado los dos con una aserción de gotest.tools que falla a propósito:

![goblin y biff con una aserción de gotest.tools que falla](img/framework-gotesttools.png)

biff da el fallo al momento. goblin se queda esperando 5 segundos y lo da como "Test exceeded 5s"; el fallo de verdad solo sale después, fuera de su informe. Con goblin no puedo usar gotest.tools.

### Decisión

biff: prepara el reparto antes de cada caso, empata en tiempo con goblin y, de los dos, es el que funciona con gotest.tools.

## Herramienta para ejecutar los tests

### Criterios

1. Que pueda lanzar los tests sin escribir nada dentro del repositorio, porque en el objetivo 5 el contenedor monta el código en solo lectura.
2. Si cumplen varias, lo que tarda en lanzar los mismos tests, medido con hyperfine.

### Opciones

- [go test](https://pkg.go.dev/cmd/go#hdr-Test_packages), que viene con Go.
- [ginkgo](https://onsi.github.io/ginkgo/), la orden de Ginkgo, que compila las suites y las lanza ella misma.

No cuento [tparse](https://github.com/mfridman/tparse), que solo resume lo que saca `go test`, ni [gotestsum](https://github.com/gotestyourself/gotestsum), de otra sección de awesome-go, que lanza `go test` y solo cambia cómo se ven los resultados.


### Pruebas

He copiado el test del reparto escrito con biff a una carpeta aparte y le he quitado el permiso de escritura con `chmod -R a-w`. Después lo he lanzado con las dos órdenes:

![go test y ginkgo con el código en solo lectura](img/orden-solo-lectura.png)

- `go test` pasa los tests: compila en una carpeta temporal, fuera del repositorio.
- `ginkgo` falla con `permission denied`: compila el test y copia el binario (`biff.test`) dentro de la carpeta del paquete. No tiene ninguna opción para dejarlo en otro sitio; `--output-dir` solo cambia dónde van los informes.

### Decisión

go test, porque es la única que lanza los tests sin escribir nada en el repositorio. No hace falta desempatar por tiempo.
