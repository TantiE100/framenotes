# Framenotes · Producto

Framenotes convierte la grabación de una reunión o una clase en notas que se pueden leer, buscar y preguntar: quién dijo qué, qué se mostró en pantalla, qué se decidió y qué quedó pendiente. Es una herramienta de notas con IA pensada para el video: además de escuchar, ve la pantalla compartida.

## Problema

Las reuniones y las clases se graban, pero casi nadie vuelve a verlas: una hora de video no se puede leer ni buscar. Las herramientas de notas con IA transcriben el audio, pero ignoran lo que se mostró en pantalla (la diapositiva con la cifra, la demo, el código), que suele ser lo más importante. Y los acuerdos de una reunión se pierden: nadie revisa si en la siguiente alguien los cumplió.

## Usuarios

- **Usuario:** quien graba o sube reuniones y las consulta. Tiene cuenta con nombre, correo y contraseña, y ve solo su biblioteca.
- **Invitado:** quien recibe el link de una reunión o de un clip. Lo abre sin cuenta y solo puede ver.

## Conceptos

- **Reunión:** una grabación con su título y fecha. Puede ser video (con pantalla o cámara) o solo audio.
- **Transcripción:** lo que se dijo, en fragmentos con su hablante, su tiempo y el tiempo de cada palabra.
- **Hablante:** cada voz distinta que la app separa. Empieza como «Hablante 1», «Hablante 2»; el usuario le pone nombre y la IA sugiere nombres cuando alguien se presenta.
- **Escena:** un momento en que cambia lo que se ve (otra diapositiva, otra ventana). Guarda su cuadro y la descripción que hace la IA de lo que muestra, incluido el texto legible.
- **Notas:** lo que la IA redacta de la reunión: resumen, capítulos, decisiones y tareas.
- **Capítulo:** un tramo de la reunión sobre un tema, con su título, su resumen corto y la miniatura de su escena principal.
- **Decisión:** algo que quedó acordado, con el momento en que se acordó.
- **Tarea:** algo que alguien tiene que hacer, con su responsable si se dijo, su fecha si se dijo y el momento en que se acordó. Está abierta o hecha; solo el usuario la marca.
- **Seguimiento:** cuando una reunión nueva menciona una tarea abierta de una reunión anterior, la IA registra la mención con su evidencia.
- **Clip:** un tramo de la reunión elegido desde la transcripción, convertido en un video corto con subtítulos y un link.
- **Preguntar:** el chat con la IA sobre una reunión o sobre toda la biblioteca. Responde citando el momento exacto.

## Flujo principal

1. El usuario crea su cuenta y entra.
2. Sube una grabación o graba desde el navegador su pantalla o su cámara, con el micrófono.
3. La app la procesa: prepara el video, separa los hablantes, transcribe, detecta las escenas y la IA describe lo que muestra cada una. El usuario ve el avance por etapa.
4. Con todo listo, la IA redacta las notas y revisa si la reunión menciona tareas abiertas de reuniones anteriores.
5. El usuario abre la reunión: lee las notas, recorre los capítulos, sigue la transcripción mientras el video avanza y salta a cualquier momento tocando una palabra, un capítulo, una decisión o una tarea.
6. Nombra a los hablantes (aceptando o no las sugerencias de la IA) y corrige lo que la transcripción entendió mal.
7. Pregunta lo que necesita, como «¿qué cifra de ventas se mostró?» o «¿qué quedó pendiente con Ana?», y la respuesta cita los momentos, que se reproducen al tocarlos.
8. Selecciona un tramo de la transcripción y crea un clip para compartir.
9. Comparte la reunión o el clip con un link.
10. En «Pendientes» ve todas las tareas abiertas de todas sus reuniones, con su seguimiento, y las marca como hechas.

## Reglas

### Grabaciones

- Formatos: MP4, MOV, WebM, MP3, M4A y WAV. Hasta 60 minutos y 2 GB.
- Una grabación sin voz se procesa igual: queda sin transcripción ni notas, y la reunión lo dice.
- Una grabación de solo audio no tiene escenas ni miniaturas; todo lo demás funciona igual.
- Si el procesamiento falla, la reunión queda marcada como fallida con su motivo y el usuario puede reintentar o borrarla.
- La grabación desde el navegador puede ser de la pantalla o de la cámara, siempre con el micrófono, y se sube sola al terminar.

### Hablantes y transcripción

- Cambiar el nombre de un hablante lo cambia en toda la reunión: transcripción, notas y tareas.
- Las sugerencias de nombre de la IA nunca se aplican solas; el usuario las acepta o las descarta.
- Corregir el texto de un fragmento cambia ese fragmento. Las notas no se regeneran solas: el usuario puede pedir que se regeneren.

### Notas y tareas

- Cada capítulo, decisión y tarea lleva el momento que la respalda; lo que no tiene respaldo en la reunión no se muestra.
- Solo el usuario marca una tarea como hecha o la vuelve a abrir. La IA registra seguimientos, pero nunca cambia el estado de una tarea.
- Un seguimiento apunta a la reunión y al momento donde se mencionó la tarea, y dice si se informó como avanzada, terminada o bloqueada.
- Regenerar las notas reemplaza el resumen, los capítulos y las decisiones. Las tareas que el usuario ya marcó como hechas se conservan.

### Preguntar

- Responde solo con lo que está en la biblioteca del usuario: transcripciones, escenas y notas. Si no lo encuentra, lo dice.
- Cada respuesta cita sus fuentes con la reunión y el momento; al tocar una cita se reproduce ese momento.
- Solo consulta: no cambia nombres, tareas ni notas.
- Desde una reunión, pregunta sobre esa reunión; desde la biblioteca, sobre todas.

### Compartir

- Cada reunión y cada clip tiene un link propio que se puede activar y desactivar. Desactivarlo invalida el link de inmediato.
- El invitado ve el video, la transcripción y las notas de la reunión, o el clip. No ve la biblioteca, no pregunta y no cambia nada.

### Clips

- Un clip va de 5 segundos a 3 minutos, empieza y termina en palabras de la transcripción y lleva los subtítulos dentro del video.
- Si la grabación es vertical u horizontal, el clip mantiene su proporción.

## Fuera de alcance

- Transcripción en vivo mientras ocurre la reunión, y bots que se unan a Zoom, Meet o Teams.
- Equipos y espacios compartidos: cada usuario tiene su biblioteca.
- Traducción y doblaje.
- Edición del video más allá de los clips.
- Pagos, planes y notificaciones.

## Criterio de éxito del prototipo

Una grabación real de una reunión de 10 minutos con dos personas y una presentación queda lista con transcripción, hablantes, escenas y notas, y la IA responde bien al menos tres preguntas sobre lo que se dijo y lo que se mostró, citando los momentos.
