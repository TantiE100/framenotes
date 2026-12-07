# Framenotes · Producto

Revisión y aprobación de video para productoras pequeñas. El cliente comenta sobre el cuadro exacto, la IA convierte esos comentarios en tareas para el editor y, cuando llega la versión nueva, verifica qué se corrigió.

## Problema

Hoy una productora pequeña revisa sus piezas por WhatsApp o correo:

- El cliente escribe «en el 1:23 cambia la música» o «el logo se ve chico» sin señalar qué parte del cuadro.
- Los comentarios de una ronda se mezclan con los de la anterior y el editor vuelve a ver el video entero para encontrarlos.
- Nadie sabe con certeza si todos los cambios pedidos se aplicaron en la versión nueva.
- La aprobación es un «ya está bien» en un chat, sin registro de qué versión se aprobó.

## Usuarios

| Usuario | Acceso | Qué hace |
|---|---|---|
| Editor | Cuenta con correo y contraseña | Crea proyectos, sube versiones, comparte el link de revisión, trabaja las tareas |
| Cliente | Link de revisión del proyecto, sin cuenta | Ve el video, comenta sobre cuadros con dibujos, pide cambios o aprueba, confirma la verificación |

Hay una sola productora: todos los editores ven todos los proyectos. Las cuentas de editor se crean por comando; no hay registro público. El cliente escribe su nombre la primera vez que abre el link y el navegador lo recuerda.

## Conceptos

| Concepto | Definición |
|---|---|
| Proyecto | Una pieza para un cliente (un spot, un tráiler). Tiene nombre, cliente y versiones. Termina cuando el cliente aprueba una versión |
| Versión | Un archivo de video subido al proyecto, numerado v1, v2… Solo la última se puede comentar o aprobar; las anteriores quedan de consulta |
| Comentario | Texto del cliente anclado a un cuadro de una versión, con un dibujo opcional (lápiz, rectángulo o flecha) sobre la imagen |
| Ronda | Los comentarios que el cliente deja sobre una versión hasta que pide cambios |
| Tarea | Un cambio concreto que el editor debe hacer, generado por la IA a partir de los comentarios de una ronda. Enlaza a sus comentarios de origen y a su cuadro |
| Verificación | El juicio de la IA sobre si una tarea se resolvió en la versión siguiente: resuelta, no resuelta o sin confirmar, con su explicación |
| Transcripción | El texto hablado de cada versión con sus tiempos, generado al subirla |
| Asistente | Chat que responde preguntas sobre el proyecto citando minutos del video |

## Flujo principal

1. El editor crea el proyecto con su nombre y el del cliente.
2. Sube la v1. La versión queda «procesando» mientras se generan la portada, la forma de onda del audio y la transcripción; luego pasa a «lista».
3. El editor copia el link de revisión y se lo manda al cliente.
4. El cliente abre el link, escribe su nombre y ve el video con subtítulos. Pausa en un cuadro, dibuja sobre la imagen si quiere y deja su comentario.
5. Al terminar, el cliente pulsa «Pedir cambios». La ronda se cierra y la IA genera las tareas.
6. El editor ve las tareas con su cuadro y sus comentarios de origen, hace los cambios en su programa de edición y sube la v2.
7. Cuando la v2 queda lista, la IA verifica cada tarea pendiente comparando el cuadro de la versión anterior con el de la nueva.
8. El cliente revisa la v2 junto con la verificación y confirma cada tarea: cerrada, o reabierta si no se resolvió. Puede dejar comentarios nuevos.
9. Si pide cambios otra vez, se repite desde el paso 5 con las tareas reabiertas más las nuevas. Si aprueba, la versión queda aprobada con su nombre y la fecha, y el proyecto termina.

## Reglas

- Solo la última versión admite comentarios, decisiones y confirmaciones.
- El editor sube una versión nueva solo si el proyecto no tiene versiones o si el cliente pidió cambios sobre la última.
- Si el procesamiento de una versión falla, se descarta sin consumir su número y el editor ve el motivo.
- Las tareas que el cliente no confirma siguen abiertas y pasan a la ronda siguiente, igual que las reabiertas.
- Los comentarios que no piden un cambio (un elogio, una pregunta ya respondida) no generan tarea: quedan marcados «sin cambio pedido».
- El cliente puede aprobar aunque haya tareas abiertas: la aprobación es su decisión. La pantalla le avisa cuántas quedan.
- Un proyecto aprobado no admite versiones nuevas.
- Las tareas no se editan a mano: si la IA interpretó mal, el editor lo ve en los comentarios de origen enlazados.
- La IA nunca cierra una tarea: propone, y el cliente confirma.
- Si el editor recortó o movió el plano y el cuadro ya no corresponde, la verificación responde «sin confirmar» en vez de adivinar.
- El asistente solo lee: no crea, cambia ni borra nada. Si la respuesta no está en los datos del proyecto, lo dice.

## Videos admitidos

MP4 o MOV de hasta 10 minutos y 1 GB. El producto está pensado para piezas cortas (spots, teasers, tráileres, piezas para redes), y la transcripción corre en el servidor sin GPU: con ese tope, una versión queda lista en pocos minutos. La transcripción detecta el idioma del video.

## IA

| Función | Cuándo corre | Qué entrega |
|---|---|---|
| Tareas | Cuando el cliente pide cambios | Lista de tareas: agrupa comentarios que piden lo mismo y separa los que piden varias cosas |
| Verificación | Cuando una versión nueva queda lista | Para cada tarea pendiente: resuelta, no resuelta o sin confirmar, con explicación y los dos cuadros lado a lado |
| Asistente | Cuando el editor o el cliente pregunta | Respuesta sobre el proyecto, sus versiones, comentarios, tareas y transcripciones, con minutos que llevan el reproductor a ese punto |

## Plataforma

Aplicación web responsiva en español. El cliente suele revisar desde el celular, así que comentar y dibujar funcionan con el dedo.

## Fuera de alcance

- Notificaciones por correo o mensajería.
- Pagos, planes o facturación.
- Varias productoras u organizaciones, y registro público.
- Edición de video dentro de la app.
- Subida desde la nube o por link (Drive, Dropbox, YouTube).
- Respuestas o hilos dentro de los comentarios.
- Regenerar o revocar el link de revisión.
- Descarga de versiones.
- Apps móviles nativas.

## Criterio de éxito del prototipo

El flujo principal completo, de punta a punta, con un video real y en vivo durante la presentación: crear el proyecto, subir la v1, comentar desde el celular, generar tareas, subir la v2, ver la verificación y aprobar.
