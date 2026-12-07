# Framenotes · Criterios de aceptación

Cada feature tiene su historia de usuario y sus criterios en formato dado / cuando / entonces. Los conceptos y las reglas están en [producto.md](producto.md); aquí se verifica que se cumplan. Una feature está terminada cuando pasa todos sus criterios y el [DoD](dod.md).

| # | Feature | Usuario |
|---|---|---|
| F1 | Cuenta | Usuario |
| F2 | Biblioteca | Usuario |
| F3 | Subir una grabación | Usuario |
| F4 | Grabar desde el navegador | Usuario |
| F5 | Procesamiento | Usuario |
| F6 | Reproductor y transcripción | Ambos |
| F7 | Hablantes | Usuario |
| F8 | Corregir la transcripción | Usuario |
| F9 | Escenas | Ambos |
| F10 | Notas con IA | Ambos |
| F11 | Pendientes y seguimiento | Usuario |
| F12 | Preguntar | Usuario |
| F13 | Clips | Ambos |
| F14 | Compartir | Ambos |

## F1 · Cuenta

Como usuario, quiero crear mi cuenta y entrar con mi correo para tener mi biblioteca de reuniones.

- **CA1.1** Dado alguien sin cuenta, cuando se registra con nombre, correo y una contraseña válida, entonces entra a su biblioteca vacía.
- **CA1.2** Dado un correo ya registrado, cuando intenta registrarse con él, entonces ve «Ya hay una cuenta con este correo» bajo el campo.
- **CA1.3** Dado un usuario con cuenta, cuando entra con su correo y contraseña, entonces ve su biblioteca; con datos incorrectos ve «El correo o la contraseña no son correctos», sin decir cuál falló.
- **CA1.4** Dado un campo vacío o inválido, cuando envía el formulario, entonces el error aparece bajo ese campo y no se envía nada.
- **CA1.5** Dado alguien sin sesión, cuando abre una pantalla de la app, entonces va al acceso y, al entrar, vuelve a la pantalla que había pedido.
- **CA1.6** Dado un usuario con sesión, cuando cierra sesión, entonces vuelve al acceso y la app deja de responderle.
- **CA1.7** Dados dos usuarios, cuando uno abre la dirección de una reunión del otro, entonces ve «No encontramos esta reunión», igual que si no existiera.

## F2 · Biblioteca

Como usuario, quiero ver y buscar todas mis reuniones para encontrar rápido lo que se dijo.

- **CA2.1** Dado un usuario con reuniones, cuando abre la biblioteca, entonces las ve de la más reciente a la más antigua, con miniatura, título, fecha, duración, hablantes y estado.
- **CA2.2** Dado un usuario sin reuniones, cuando abre la biblioteca, entonces ve cómo subir o grabar la primera.
- **CA2.3** Dada una búsqueda de al menos dos letras, cuando la escribe, entonces ve los fragmentos de todas sus reuniones que la contienen, sin distinguir mayúsculas ni tildes, con la reunión, el hablante, el momento y la coincidencia resaltada; al tocar uno, la reunión se abre en ese momento.
- **CA2.4** Dada una reunión, cuando le cambia el título, entonces el título nuevo aparece en toda la app.
- **CA2.5** Dada una reunión, cuando la borra y confirma, entonces desaparecen la reunión, sus archivos, sus clips y sus links, y sus tareas dejan de aparecer en «Pendientes».

## F3 · Subir una grabación

Como usuario, quiero subir una grabación que ya tengo para obtener sus notas.

- **CA3.1** Dado un archivo de un formato permitido, de hasta 60 minutos y 2 GB, cuando lo suelta o lo elige, entonces ve el avance de la subida y, al terminar, la reunión aparece procesándose.
- **CA3.2** Dado un archivo de otro formato o de más de 2 GB, cuando lo elige, entonces ve el motivo antes de que empiece la subida.
- **CA3.3** Dado un archivo de más de 60 minutos o que no es una grabación válida, cuando termina de subirse, entonces ve el motivo y no se crea la reunión.
- **CA3.4** Dada una subida en curso, cuando la cancela, entonces se detiene y no queda ninguna reunión a medias.
- **CA3.5** Dada una subida, cuando el título queda vacío, entonces la reunión toma el nombre del archivo sin la extensión.

## F4 · Grabar desde el navegador

Como usuario, quiero grabar mi pantalla o mi cámara con el micrófono sin instalar nada.

- **CA4.1** Dado un navegador compatible, cuando elige «Pantalla» o «Cámara» y da los permisos, entonces ve la vista previa, el tiempo transcurrido y el nivel del micrófono mientras graba.
- **CA4.2** Dada una grabación en curso, cuando la detiene, o deja de compartir la pantalla desde el navegador, entonces la grabación se sube sola como una reunión nueva.
- **CA4.3** Dado un permiso denegado, cuando intenta grabar, entonces ve qué permiso falta y cómo darlo.
- **CA4.4** Dada una grabación que llega a 60 minutos, cuando se cumple el límite, entonces se detiene y se sube sola.
- **CA4.5** Dado un navegador que no puede grabar, cuando abre la grabación, entonces ve que puede subir un archivo en su lugar.

## F5 · Procesamiento

Como usuario, quiero ver en qué va el procesamiento para saber cuándo estarán mis notas.

- **CA5.1** Dada una reunión procesándose, cuando la abre o la ve en la biblioteca, entonces ve la etapa actual (preparar, separar hablantes, transcribir, detectar escenas, redactar notas) y se actualiza sola.
- **CA5.2** Dada una etapa terminada, cuando su resultado ya sirve (el video o la transcripción), entonces se puede ver aunque las etapas siguientes sigan corriendo.
- **CA5.3** Dada una grabación sin voz, cuando termina de procesarse, entonces la reunión dice «No se detectó voz en esta grabación» y no tiene transcripción ni notas.
- **CA5.4** Dado un procesamiento que falla, cuando el usuario abre la reunión, entonces ve en qué etapa falló y por qué, y puede reintentar desde esa etapa o borrarla.
- **CA5.5** Dado un servidor que se reinicia a mitad de un procesamiento, cuando vuelve, entonces el procesamiento continúa sin intervención del usuario.

## F6 · Reproductor y transcripción

Como usuario o invitado, quiero seguir la transcripción mientras veo el video y saltar a cualquier momento.

- **CA6.1** Dada una reunión lista, cuando reproduce, entonces la palabra que se está diciendo se resalta y la transcripción la mantiene a la vista, salvo que el usuario esté desplazándose por su cuenta; «Volver al momento actual» la recupera.
- **CA6.2** Dada cualquier palabra de la transcripción, cuando la toca, entonces el video salta a esa palabra.
- **CA6.3** Dada una búsqueda dentro de la reunión, cuando la escribe, entonces ve cuántas coincidencias hay, se resaltan y puede ir de una a otra.
- **CA6.4** Dado el reproductor, cuando lo usa, entonces puede reproducir, pausar, saltar 5 segundos, cambiar la velocidad (1×, 1,25×, 1,5×, 2×) y activar los subtítulos; en escritorio, también con el teclado.
- **CA6.5** Dada una grabación de solo audio, cuando la abre, entonces ve la forma de onda en lugar del video y todo lo demás funciona igual.
- **CA6.6** Dada la línea de tiempo, cuando la ve, entonces distingue por color los tramos de cada hablante y las marcas de los capítulos.

## F7 · Hablantes

Como usuario, quiero poner nombre a cada voz para saber quién dijo qué.

- **CA7.1** Dado un hablante, cuando le pone nombre, entonces el nombre aparece en toda la reunión: transcripción, notas, tareas y respuestas nuevas de Preguntar.
- **CA7.2** Dado alguien que se presentó en la grabación («soy Ana, de ventas»), cuando la reunión termina de procesarse, entonces la app sugiere ese nombre para su hablante, con el momento en que se presentó.
- **CA7.3** Dada una sugerencia, cuando la acepta o la descarta, entonces se aplica o desaparece; nunca se aplica sola.
- **CA7.4** Dado un fragmento atribuido al hablante equivocado, cuando le asigna otro hablante, entonces el fragmento cambia de hablante.
- **CA7.5** Dado un nombre vacío o de más de 60 caracteres, cuando lo guarda, entonces ve el motivo y el nombre anterior se conserva.

## F8 · Corregir la transcripción

Como usuario, quiero corregir lo que la transcripción entendió mal para que las notas y las búsquedas sean exactas.

- **CA8.1** Dado un fragmento, cuando edita su texto y guarda, entonces el fragmento muestra el texto corregido y sigue sincronizado con el video.
- **CA8.2** Dado un fragmento corregido, cuando busca una palabra del texto nuevo, entonces lo encuentra, en la reunión y en la biblioteca.
- **CA8.3** Dada una corrección, cuando las notas son anteriores a ella, entonces la reunión avisa que las notas pueden estar desactualizadas y ofrece regenerarlas.
- **CA8.4** Dado un texto vacío, cuando guarda, entonces ve el motivo y el texto anterior se conserva.

## F9 · Escenas

Como usuario o invitado, quiero ver qué se mostró en pantalla y en qué momento.

- **CA9.1** Dada una grabación con pantalla compartida, cuando termina de procesarse, entonces la reunión muestra una tira con una miniatura por cada cambio de lo que se ve, con su momento.
- **CA9.2** Dada una escena, cuando la toca, entonces el video salta a ese momento y se ve la descripción de la IA con el texto legible del cuadro.
- **CA9.3** Dada una búsqueda en la biblioteca, cuando el texto aparece en una escena (en una diapositiva, por ejemplo), entonces el resultado lo muestra como «En pantalla», con su miniatura.
- **CA9.4** Dada una cámara fija o una pantalla que casi no cambia, cuando termina de procesarse, entonces no se generan escenas repetidas: como máximo una cada 10 segundos.

## F10 · Notas con IA

Como usuario o invitado, quiero leer en dos minutos lo que pasó en una hora de reunión.

- **CA10.1** Dada una reunión con voz, cuando termina de procesarse, entonces tiene un resumen, capítulos con título, resumen corto y miniatura, decisiones y tareas con su responsable y fecha si se dijeron.
- **CA10.2** Dado un capítulo, una decisión o una tarea, cuando lo toca, entonces el video salta al momento que lo respalda.
- **CA10.3** Dada una reunión donde algo solo se mostró en pantalla (una cifra en una diapositiva), cuando se redactan las notas, entonces las notas pueden usarlo y citan su escena.
- **CA10.4** Dada una reunión sin decisiones ni tareas, cuando se redactan las notas, entonces esas secciones dicen que no hubo, en vez de inventarlas.
- **CA10.5** Dadas unas notas, cuando el usuario pide regenerarlas, entonces se reemplazan el resumen, los capítulos y las decisiones, y las tareas que ya marcó como hechas se conservan.
- **CA10.6** Dada una IA que falla, cuando se redactan las notas, entonces la reunión sigue usable con su transcripción y el usuario ve el error con la opción de reintentar.

## F11 · Pendientes y seguimiento

Como usuario, quiero ver todo lo que quedó pendiente en mis reuniones y si alguien lo retomó.

- **CA11.1** Dadas tareas abiertas en varias reuniones, cuando abre «Pendientes», entonces las ve agrupadas por responsable, con su reunión, su fecha y su momento.
- **CA11.2** Dada una tarea, cuando la marca como hecha o la vuelve a abrir, entonces cambia en «Pendientes» y en su reunión.
- **CA11.3** Dada una reunión nueva que menciona una tarea abierta de una anterior, cuando termina de procesarse, entonces la tarea muestra el seguimiento: qué se dijo (avanzada, terminada o bloqueada) con su cita y el link al momento.
- **CA11.4** Dado un seguimiento que dice «terminada», cuando el usuario lo ve, entonces la tarea sigue abierta hasta que él la marque.
- **CA11.5** Dados filtros por responsable o por reunión, cuando los elige, entonces la lista se reduce a esas tareas.

## F12 · Preguntar

Como usuario, quiero preguntar en lenguaje natural sobre mis reuniones y recibir respuestas con sus fuentes.

- **CA12.1** Dada una reunión lista, cuando pregunta desde ella, entonces la respuesta llega escribiéndose y cita los momentos como «[Reunión · 12:34]»; al tocar una cita, el video salta a ese momento.
- **CA12.2** Dada una pregunta desde la biblioteca, cuando la hace, entonces la respuesta puede usar todas sus reuniones y cada cita abre la reunión en su momento.
- **CA12.3** Dado algo que solo se mostró en pantalla, cuando pregunta por eso, entonces la respuesta lo encuentra y cita la escena.
- **CA12.4** Dado algo que no está en sus reuniones, cuando pregunta, entonces la respuesta dice que no lo encontró, sin inventar.
- **CA12.5** Dado un pedido de cambio («marca la tarea como hecha»), cuando lo hace, entonces la respuesta explica que solo puede consultar y dónde hacerlo.
- **CA12.6** Dado un error de la IA, cuando ocurre, entonces ve el motivo y puede reenviar la pregunta sin reescribirla.

## F13 · Clips

Como usuario, quiero compartir un momento de la reunión como un video corto con subtítulos.

- **CA13.1** Dada la transcripción, cuando selecciona un tramo de texto y pulsa «Crear clip», entonces ve el inicio, el fin y la duración, y puede ajustarlos palabra por palabra.
- **CA13.2** Dado un tramo de 5 segundos a 3 minutos, cuando confirma, entonces se genera el clip con los subtítulos dentro y la proporción del original, y queda en la pestaña Clips de la reunión.
- **CA13.3** Dado un tramo de menos de 5 segundos o más de 3 minutos, cuando intenta crearlo, entonces ve el motivo.
- **CA13.4** Dado un clip listo, cuando lo abre, entonces puede verlo, descargarlo en MP4, copiar su link o borrarlo.

## F14 · Compartir

Como usuario, quiero compartir una reunión o un clip con un link; como invitado, quiero verlo sin crear una cuenta.

- **CA14.1** Dada una reunión, cuando activa su link y lo copia, entonces quien lo abra ve el video, la transcripción y las notas, sin la biblioteca, sin Preguntar y sin poder cambiar nada.
- **CA14.2** Dado un clip, cuando abre su link, entonces el invitado ve el clip con su título, la reunión de origen y el momento.
- **CA14.3** Dado un link desactivado o inventado, cuando alguien lo abre, entonces ve «Este link no está disponible», sin datos de ninguna reunión.
- **CA14.4** Dado un link activo, cuando el usuario lo desactiva y lo vuelve a activar, entonces el link anterior deja de funcionar y se genera uno nuevo.
