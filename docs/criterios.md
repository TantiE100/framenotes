# Framenotes · Criterios de aceptación

Cada feature tiene su historia de usuario y sus criterios en formato dado / cuando / entonces. Los conceptos y las reglas están en [producto.md](producto.md); aquí se verifica que se cumplan. Una feature está terminada cuando pasa todos sus criterios y el [DoD](dod.md).

| # | Feature | Usuario |
|---|---|---|
| F1 | Acceso del editor | Editor |
| F2 | Proyectos | Editor |
| F3 | Versiones | Editor |
| F4 | Link de revisión | Cliente |
| F5 | Reproductor | Ambos |
| F6 | Comentarios | Cliente |
| F7 | Decisión del cliente | Cliente |
| F8 | Tareas con IA | Ambos |
| F9 | Verificación con IA | Ambos |
| F10 | Transcripción | Ambos |
| F11 | Asistente | Ambos |

## F1 · Acceso del editor

Como editor, quiero entrar con mi correo y contraseña para gestionar los proyectos de la productora.

- **CA1.1** Dado un editor con cuenta, cuando ingresa correo y contraseña correctos, entonces entra a la lista de proyectos.
- **CA1.2** Dado un correo o una contraseña incorrectos, cuando intenta entrar, entonces ve «El correo o la contraseña no son correctos» bajo el formulario, sin indicar cuál de los dos falló.
- **CA1.3** Dado un campo vacío, cuando intenta entrar, entonces el error aparece bajo ese campo y no se envía nada.
- **CA1.4** Dado alguien sin sesión, cuando abre cualquier pantalla del editor, entonces va al login y, al entrar, vuelve a la pantalla que había pedido.
- **CA1.5** Dado un editor con sesión, cuando pulsa «Cerrar sesión», entonces vuelve al login y las pantallas del editor dejan de responderle.
- **CA1.6** Dado un editor cuya sesión venció, cuando hace cualquier acción, entonces va al login sin perder la pantalla en la que estaba.
- **CA1.7** Dado el campo de contraseña, cuando pulsa el ojo, entonces la contraseña se muestra u oculta.

## F2 · Proyectos

Como editor, quiero ver y crear los proyectos de la productora para saber en qué estado está cada pieza.

- **CA2.1** Dados proyectos existentes, cuando el editor abre la lista, entonces ve una tarjeta por proyecto con la portada de su última versión, nombre, cliente, versión actual y estado, ordenadas por la última actividad.
- **CA2.2** El estado de cada proyecto es uno de: «Sin versiones», «Procesando», «En revisión», «Cambios pedidos» o «Aprobado», y se deriva de su última versión.
- **CA2.3** Dado ningún proyecto, cuando el editor abre la lista, entonces ve una invitación a crear el primero con su botón.
- **CA2.4** Dado el formulario de nuevo proyecto, cuando ingresa nombre y cliente, entonces el proyecto se crea con su link de revisión y el editor entra a él.
- **CA2.5** Dado un nombre o cliente vacío o solo con espacios, cuando intenta crear, entonces ve el error bajo el campo.
- **CA2.6** Dada la lista cargando, entonces se muestran tarjetas esqueleto, nunca un mensaje de lista vacía.

## F3 · Versiones

Como editor, quiero subir cada versión del video para que el cliente la revise.

- **CA3.1** Dado un proyecto sin versiones o con cambios pedidos sobre la última, cuando el editor elige un archivo válido, entonces la subida muestra su progreso y, al terminar, la versión aparece con el número siguiente y el estado «Procesando».
- **CA3.2** Dado un proyecto cuya última versión está en revisión, procesando o aprobada, entonces la opción de subir no está disponible y se explica por qué.
- **CA3.3** Dado un archivo que no es MP4 ni MOV o que supera 1 GB, cuando el editor lo elige, entonces se rechaza antes de subirlo, con el motivo.
- **CA3.4** Dado un video de más de 10 minutos o un archivo dañado, cuando termina de subirse, entonces la versión se descarta, su número no se consume y el editor ve el motivo.
- **CA3.5** Dada una versión procesando, cuando termina, entonces pasa a «Lista» con portada, forma de onda y transcripción, sin que el editor recargue la página.
- **CA3.6** Dado un video sin audio, cuando se procesa, entonces queda lista con la forma de onda plana y sin transcripción.
- **CA3.7** Dado un video vertical (9:16) o cuadrado, cuando se procesa, entonces la portada y el reproductor respetan su proporción.
- **CA3.8** Dada una versión que falla en el procesamiento, entonces se descarta como en CA3.4 y el editor puede subir otra vez.

## F4 · Link de revisión

Como cliente, quiero entrar con un link, sin crear cuenta, para revisar mi proyecto.

- **CA4.1** Dado un proyecto, cuando el editor pulsa «Copiar link», entonces el link queda en el portapapeles y el botón confirma «Copiado».
- **CA4.2** Dado un cliente que abre el link por primera vez, cuando la página carga, entonces se le pide su nombre antes de mostrar el proyecto.
- **CA4.3** Dado un nombre vacío o solo con espacios, cuando intenta continuar, entonces ve el error bajo el campo.
- **CA4.4** Dado un cliente que ya escribió su nombre en ese navegador, cuando vuelve a abrir el link, entonces entra directo y puede cambiar su nombre desde «No soy {nombre}».
- **CA4.5** Dado un link inexistente o mal copiado, cuando se abre, entonces se ve «Este link de revisión no es válido», sin datos de ningún proyecto.
- **CA4.6** Dado un cliente con link, entonces solo accede a ese proyecto: ni a la lista, ni a otros proyectos, ni a las acciones del editor.
- **CA4.7** Dado un proyecto sin versiones listas, cuando el cliente abre el link, entonces ve «Todavía no hay una versión para revisar»; si la última está procesando, ve que se está preparando y puede consultar las anteriores.
- **CA4.8** Dado un proyecto aprobado, cuando el cliente abre el link, entonces ve la versión aprobada, quién la aprobó y cuándo, y todo es de solo lectura.

## F5 · Reproductor

Como editor o cliente, quiero navegar el video cuadro a cuadro para ubicar exactamente lo que se comenta.

- **CA5.1** Dada una versión lista, entonces el reproductor permite reproducir, pausar, avanzar y retroceder un cuadro, y saltar a cualquier punto de la línea de tiempo.
- **CA5.2** El tiempo se muestra como minutos, segundos y cuadro (`01:23:12`), según los cuadros por segundo del video.
- **CA5.3** En escritorio, la barra espaciadora reproduce o pausa y las flechas izquierda y derecha mueven un cuadro, salvo mientras se escribe en un campo.
- **CA5.4** La línea de tiempo muestra la forma de onda del audio y una marca por cada comentario de la versión.
- **CA5.5** Dada una marca, cuando se pulsa, entonces el video salta a ese cuadro, se pausa, muestra el dibujo del comentario y lo resalta en la lista.
- **CA5.6** Dada una versión con transcripción, entonces los subtítulos se pueden activar y desactivar.
- **CA5.7** Dado el selector de versión, cuando se elige una anterior, entonces se ve de solo lectura con sus comentarios, y un aviso permite volver a la última.
- **CA5.8** En celular, el reproductor ocupa el ancho de la pantalla, los controles se usan con el dedo y el panel lateral pasa debajo.

## F6 · Comentarios

Como cliente, quiero comentar sobre el cuadro exacto y dibujar encima para que el editor entienda qué cambiar sin adivinar.

- **CA6.1** Dada la última versión con la ronda abierta, cuando el cliente pulsa «Comentar», entonces el video se pausa y el comentario queda anclado a ese cuadro.
- **CA6.2** Dado el comentario en edición, entonces el cliente puede dibujar sobre la imagen con lápiz, rectángulo o flecha, con mouse o con el dedo, y deshacer el último trazo.
- **CA6.3** Dado un texto vacío o solo con espacios, cuando intenta guardar, entonces ve el error bajo el campo; un dibujo sin texto no basta.
- **CA6.4** Dado un comentario guardado, entonces aparece en la lista ordenada por cuadro, con su tiempo, autor y una miniatura con el dibujo, y su marca en la línea de tiempo.
- **CA6.5** Dado un comentario de la ronda abierta, cuando el cliente lo edita o lo borra, entonces la lista y la línea de tiempo se actualizan.
- **CA6.6** Dada una ronda cerrada, una versión anterior o un proyecto aprobado, entonces los comentarios son de solo lectura.
- **CA6.7** Dado el editor, entonces ve los comentarios pero no puede crearlos, editarlos ni borrarlos.
- **CA6.8** Dado un comentario, cuando se pulsa en la lista, entonces el video salta a su cuadro y muestra su dibujo escalado al tamaño actual del reproductor.

## F7 · Decisión del cliente

Como cliente, quiero pedir cambios o aprobar la versión para cerrar cada ronda con una decisión clara.

- **CA7.1** Dada la última versión lista con al menos un comentario nuevo o una tarea abierta, cuando el cliente pulsa «Pedir cambios», entonces confirma en un diálogo que resume cuántos comentarios y tareas abiertas envía, y la ronda se cierra.
- **CA7.2** Dada una ronda sin comentarios nuevos ni tareas abiertas, entonces «Pedir cambios» no está disponible y se explica por qué.
- **CA7.3** Dada la última versión lista, cuando el cliente pulsa «Aprobar», entonces el diálogo avisa cuántas tareas quedan abiertas y, al confirmar, la versión queda aprobada con su nombre y la fecha.
- **CA7.4** Dado un proyecto aprobado, entonces el editor ve el estado «Aprobado» con quién y cuándo, y ya no puede subir versiones.
- **CA7.5** Dada una versión procesando, una versión anterior o un proyecto aprobado, entonces ninguna decisión está disponible.
- **CA7.6** Dado el editor, entonces no puede pedir cambios ni aprobar.

## F8 · Tareas con IA

Como editor, quiero recibir los comentarios del cliente convertidos en una lista de tareas concretas para no interpretar cada mensaje.

- **CA8.1** Dado que el cliente pidió cambios, cuando la IA termina, entonces la pestaña «Cambios» muestra las tareas ordenadas por tiempo, cada una con un título que empieza con un verbo, su tiempo y sus comentarios de origen.
- **CA8.2** Dados dos o más comentarios que piden lo mismo, entonces la IA los agrupa en una sola tarea que enlaza a todos, anclada al primero.
- **CA8.3** Dado un comentario que pide varias cosas, entonces la IA genera una tarea por cada cosa, todas enlazadas a ese comentario.
- **CA8.4** Dado un comentario que no pide un cambio, entonces no genera tarea y aparece como «Sin cambio pedido».
- **CA8.5** Dada la ronda cerrada, entonces cada comentario termina en al menos una tarea o como «Sin cambio pedido»; ninguno queda sin clasificar.
- **CA8.6** Dadas tareas reabiertas o sin confirmar de la ronda anterior, entonces siguen en la lista junto a las nuevas, marcadas como arrastradas.
- **CA8.7** Dada una tarea, cuando se pulsa, entonces el video salta a su cuadro y la lista resalta sus comentarios de origen.
- **CA8.8** Mientras la IA trabaja, la pestaña muestra que se están generando las tareas; si falla, muestra el error y el editor puede reintentar sin que el cliente repita nada.

## F9 · Verificación con IA

Como cliente, quiero ver si cada cambio pedido se hizo en la versión nueva para no revisar todo el video otra vez.

- **CA9.1** Dada una versión nueva lista y tareas abiertas, cuando termina el procesamiento, entonces la IA verifica cada tarea y la pestaña «Cambios» muestra su veredicto: «Resuelta», «No resuelta» o «Sin confirmar».
- **CA9.2** Dada una tarea visual, entonces la verificación muestra lado a lado el cuadro de la versión anterior y el de la nueva en el mismo tiempo, con una explicación de una o dos oraciones.
- **CA9.3** Dada una tarea sobre lo que se dice en el video, entonces la IA compara la transcripción de ambas versiones alrededor de ese tiempo.
- **CA9.4** Dada una tarea sobre música, efectos de sonido o algo que ni el cuadro ni la transcripción muestran, entonces el veredicto es «Sin confirmar» y la explicación dice por qué.
- **CA9.5** Dado que la versión nueva es más corta que el tiempo de la tarea, o que el plano ya no corresponde, entonces el veredicto es «Sin confirmar».
- **CA9.6** Dado un veredicto, cuando el cliente pulsa «Cerrar» o «Sigue pendiente», entonces la tarea queda cerrada o reabierta, sea cual sea el veredicto de la IA.
- **CA9.7** Dada una tarea cerrada, cuando el cliente se equivocó, entonces puede reabrirla mientras la ronda siga abierta.
- **CA9.8** Dado el editor, entonces ve los veredictos y las confirmaciones, pero no puede confirmar.
- **CA9.9** Mientras la IA verifica, cada tarea muestra que se está verificando; si falla, la tarea queda «Sin verificar» con opción de reintentar, y el cliente puede confirmarla igual.

## F10 · Transcripción

Como editor o cliente, quiero leer y buscar lo que se dice en el video para ubicar un momento sin reproducirlo entero.

- **CA10.1** Dada una versión con transcripción, entonces la pestaña «Transcripción» muestra los fragmentos con su tiempo.
- **CA10.2** Dado un fragmento, cuando se pulsa, entonces el video salta a ese tiempo.
- **CA10.3** Mientras el video se reproduce, el fragmento actual se resalta y la lista lo mantiene a la vista.
- **CA10.4** Dada una búsqueda, entonces se filtran los fragmentos que coinciden sin distinguir mayúsculas ni tildes, con la coincidencia resaltada y el número de resultados.
- **CA10.5** Dada una búsqueda sin resultados, entonces se dice que no hay coincidencias para ese texto.
- **CA10.6** Dada una versión sin voz, entonces la pestaña dice que esta versión no tiene voz.

## F11 · Asistente

Como editor o cliente, quiero preguntar sobre el proyecto en lenguaje natural para obtener respuestas sin recorrer versiones y comentarios.

- **CA11.1** Dado el asistente vacío, entonces muestra tres preguntas de ejemplo que se envían con un toque.
- **CA11.2** Dada una pregunta sobre el proyecto (estado, qué falta para aprobar, qué pidió el cliente sobre algo, qué se dice en un momento), entonces responde en español con datos del proyecto.
- **CA11.3** La respuesta aparece mientras se genera, no al final.
- **CA11.4** Dada una respuesta que menciona un momento del video, entonces lo cita como versión y tiempo (`v2 · 01:23`), y al pulsarlo el reproductor cambia a esa versión y salta a ese tiempo.
- **CA11.5** Dada una pregunta cuya respuesta no está en los datos del proyecto, entonces dice que no tiene esa información y no la inventa.
- **CA11.6** Dado un pedido de cambiar algo (borrar un comentario, aprobar), entonces explica que solo puede consultar y dice dónde hacerlo.
- **CA11.7** Dada una pregunta ajena al proyecto, entonces declina en una oración y vuelve al proyecto.
- **CA11.8** Dado un cliente con link, entonces el asistente solo conoce ese proyecto.
- **CA11.9** La conversación dura mientras la página está abierta; al recargar empieza vacía.
- **CA11.10** Si la IA falla, el mensaje muestra el error y permite reenviar la pregunta.
