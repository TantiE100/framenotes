# Framenotes · Criterios de aceptación

Cada feature tiene su historia de usuario y sus criterios en formato dado / cuando / entonces. Los conceptos y las reglas están en [producto.md](producto.md); aquí se verifica que se cumplan. Una feature está terminada cuando pasa todos sus criterios y el [DoD](dod.md).

| # | Feature | Usuario |
|---|---|---|
| F1 | Cuenta | Usuario |
| F2 | Inicio | Usuario |
| F3 | Fuentes | Usuario |
| F4 | Datos | Usuario |
| F5 | Generación | Usuario |
| F6 | Editor | Usuario |
| F7 | Agente | Usuario |
| F8 | Gráficos conectados | Usuario |
| F9 | Plantillas | Usuario |
| F10 | Preferencias | Usuario |
| F11 | Presentar | Ambos |
| F12 | Exportar | Usuario |
| F13 | Compartir | Ambos |

## F1 · Cuenta

Como usuario, quiero crear mi cuenta y entrar con mi correo para tener mis presentaciones, plantillas y preferencias.

- **CA1.1** Dado alguien sin cuenta, cuando se registra con nombre, correo y una contraseña válida, entonces entra al inicio.
- **CA1.2** Dado un correo ya registrado, cuando intenta registrarse con él, entonces ve «Ya hay una cuenta con este correo» bajo el campo.
- **CA1.3** Dado un usuario con cuenta, cuando entra con datos correctos, entonces ve el inicio; con datos incorrectos ve «El correo o la contraseña no son correctos», sin decir cuál falló.
- **CA1.4** Dado un campo vacío o inválido, cuando envía el formulario, entonces el error aparece bajo ese campo y no se envía nada.
- **CA1.5** Dado alguien sin sesión, cuando abre una pantalla de la app, entonces va al acceso y, al entrar, vuelve a la pantalla que había pedido.
- **CA1.6** Dados dos usuarios, cuando uno abre la dirección de una presentación del otro, entonces ve «No encontramos esta presentación», igual que si no existiera.

## F2 · Inicio

Como usuario, quiero empezar una presentación diciendo lo que necesito, sin configurar nada.

- **CA2.1** Dado el inicio, cuando lo abre, entonces ve la caja «¿Qué presentación necesitas?», la plantilla sugerida por sus preferencias, ejemplos de pedidos y sus presentaciones recientes con su miniatura.
- **CA2.2** Dado un pedido escrito, cuando lo envía, con o sin archivos adjuntos, entonces se crea la presentación y entra al editor viendo cómo se genera.
- **CA2.3** Dado un ejemplo de pedido, cuando lo toca, entonces se copia a la caja para editarlo antes de enviar.
- **CA2.4** Dadas sus presentaciones, cuando busca por título o contenido, entonces ve las que coinciden, sin distinguir mayúsculas ni tildes.
- **CA2.5** Dada una presentación, cuando la duplica, la renombra o la borra (con confirmación), entonces el cambio se ve en el inicio.

## F3 · Fuentes

Como usuario, quiero darle al agente mis documentos para que la presentación diga lo que dicen ellos.

- **CA3.1** Dado un PDF, DOCX, Markdown o texto pegado de hasta 20 MB, cuando lo adjunta al pedido o a una presentación, entonces aparece en Fuentes con su nombre, sus páginas y un resumen de una línea.
- **CA3.2** Dado un archivo de otro formato, de más de 20 MB, sin texto legible o una undécima fuente, cuando lo adjunta, entonces ve el motivo y no se agrega.
- **CA3.3** Dada una diapositiva hecha con una fuente, cuando el usuario mira sus notas, entonces ve de qué fuente y de qué página salió cada afirmación.
- **CA3.4** Dada una fuente, cuando la quita, entonces el agente deja de usarla y las diapositivas que dependían de ella se marcan para revisar.

## F4 · Datos

Como usuario, quiero subir mi Excel y que el agente entienda los datos sin que yo los explique.

- **CA4.1** Dado un CSV o XLSX válido, cuando lo sube, entonces ve la tabla con sus columnas, el tipo detectado de cada una (texto, número, fecha) y sus primeras filas, y puede corregir un tipo mal detectado.
- **CA4.2** Dado un Excel con varias hojas, cuando lo sube, entonces elige qué hoja usar, con la primera sugerida.
- **CA4.3** Dada una tabla subida, cuando el agente la analiza, entonces propone de 3 a 5 hallazgos con su cifra, y cada uno se puede convertir en una diapositiva.
- **CA4.4** Dado un archivo de más de 50 000 filas o 10 MB, o una sexta tabla, cuando lo sube, entonces ve el motivo y no se agrega.
- **CA4.5** Dada una tabla pegada desde una hoja de cálculo, cuando la pega en el chat o en Datos, entonces se reconoce como tabla.

## F5 · Generación

Como usuario, quiero ver cómo se arma la presentación y que quede lista para usar.

- **CA5.1** Dado un pedido, cuando empieza la generación, entonces ve el esquema propuesto (títulos de las diapositivas) y luego cada diapositiva aparece a medida que se crea.
- **CA5.2** Dada una presentación generada, cuando termina, entonces tiene portada, desarrollo, cierre, notas del presentador en cada diapositiva y la plantilla aplicada, con la cantidad de diapositivas pedida o, si no se pidió, entre 6 y 12.
- **CA5.3** Dado un pedido con datos, cuando se genera, entonces incluye al menos un gráfico o una cifra destacada calculados de los datos.
- **CA5.4** Dado un pedido que necesita información que no está en el pedido ni en las fuentes (cifras, nombres), cuando se genera, entonces el agente pregunta o lo marca como pendiente en la diapositiva, sin inventarlo.
- **CA5.5** Dada una generación en curso, cuando el usuario la detiene, entonces se conservan las diapositivas ya creadas.
- **CA5.6** Dada una falla de la IA, cuando ocurre, entonces ve el motivo y puede reintentar sin perder lo ya creado.

## F6 · Editor

Como usuario, quiero revisar y retocar la presentación directamente.

- **CA6.1** Dada una presentación, cuando la abre, entonces ve la diapositiva actual grande, las miniaturas de todas y el chat del agente, y navega con las miniaturas o con el teclado.
- **CA6.2** Dado un texto de una diapositiva, cuando hace doble clic y lo edita, entonces el cambio se guarda solo y respeta la plantilla.
- **CA6.3** Dadas las miniaturas, cuando arrastra una, la duplica o la borra, entonces el orden y el contenido cambian.
- **CA6.4** Dado cualquier cambio del usuario o del agente, cuando pulsa deshacer o rehacer, entonces vuelve al estado anterior o al siguiente; en el historial ve cada cambio con su autor y puede volver a cualquiera.
- **CA6.5** Dada una diapositiva, cuando cambia su diseño desde la lista de diseños de la plantilla, entonces el contenido se reacomoda sin perderse.
- **CA6.6** Dadas las notas del presentador, cuando las edita, entonces se guardan con la diapositiva.

## F7 · Agente

Como usuario, quiero pedir cambios con mis palabras y que el agente haga solo eso.

- **CA7.1** Dado un pedido en el chat, cuando el agente responde, entonces la respuesta llega escribiéndose y muestra los pasos que dio y las diapositivas que cambió, que se resaltan un momento.
- **CA7.2** Dado un elemento seleccionado en una diapositiva (un título, un gráfico, una viñeta), cuando escribe un pedido, entonces el agente lo aplica a ese elemento.
- **CA7.3** Dado un pedido sobre una diapositiva, cuando el agente lo cumple, entonces las demás diapositivas no cambian.
- **CA7.4** Dado un pedido que reemplaza mucho contenido («rehazla entera»), cuando lo envía, entonces el agente describe lo que va a cambiar y espera la confirmación.
- **CA7.5** Dado un cambio del agente que no le gusta, cuando pulsa «Deshacer» en esa respuesta, entonces vuelve todo lo que ese cambio tocó.
- **CA7.6** Dado un pedido imposible o fuera de alcance («hazme un video»), cuando lo envía, entonces el agente explica qué no puede hacer y qué alternativa ofrece.

## F8 · Gráficos conectados

Como usuario, quiero gráficos correctos de mis datos que se actualicen si cambian los datos.

- **CA8.1** Dado un pedido de gráfico («ventas por región en 2026»), cuando el agente lo crea, entonces el gráfico muestra los valores correctos de la tabla, con su tipo, sus ejes, sus unidades y la fuente al pie.
- **CA8.2** Dado un gráfico, cuando lo selecciona, entonces ve y cambia el tipo, la columna, la agrupación, el filtro y el orden sin pasar por el chat.
- **CA8.3** Dada una tabla reemplazada por una versión nueva con las mismas columnas, cuando se reemplaza, entonces todos sus gráficos y cifras se recalculan; si falta una columna, los gráficos afectados se marcan para revisar.
- **CA8.4** Dada una cifra en el texto de una diapositiva que sale de los datos, cuando el usuario pasa el cursor, entonces ve cómo se calculó.

## F9 · Plantillas

Como usuario, quiero usar la plantilla de mi universidad o mi empresa, o una buena incluida.

- **CA9.1** Dada la galería de plantillas, cuando la abre, entonces ve las incluidas y las propias con una vista previa de sus diseños.
- **CA9.2** Dado un PPTX, cuando crea una plantilla desde él, entonces la plantilla tiene sus colores, tipografías y logo, y ve qué tipografía reemplazó si alguna no estaba disponible.
- **CA9.3** Dada una presentación, cuando cambia su plantilla, entonces el contenido se conserva y el diseño cambia en todas las diapositivas.
- **CA9.4** Dada una presentación, cuando la guarda como plantilla, entonces aparece en la galería sin el contenido.
- **CA9.5** Dada una plantilla propia, cuando la renombra o la borra, entonces las presentaciones que la usan conservan su diseño.

## F10 · Preferencias

Como usuario, quiero que el agente recuerde cómo me gusta trabajar sin repetirlo cada vez.

- **CA10.1** Dado un usuario que corrige algo con aspecto de preferencia («sin emojis», «máximo cuatro viñetas»), cuando el agente lo aplica, entonces le ofrece recordarlo con el texto exacto de la preferencia.
- **CA10.2** Dada una preferencia ofrecida, cuando la acepta, entonces aparece en sus preferencias; si la descarta, no se guarda.
- **CA10.3** Dadas sus preferencias, cuando crea una presentación nueva, entonces la presentación las cumple y el agente menciona cuáles aplicó.
- **CA10.4** Dada la pantalla de preferencias, cuando agrega, edita o borra una, entonces el cambio rige desde la próxima respuesta del agente.
- **CA10.5** Dado un pedido explícito que contradice una preferencia, cuando lo envía, entonces manda el pedido solo en esa presentación.

## F11 · Presentar

Como usuario o invitado, quiero presentar desde la app sin descargar nada.

- **CA11.1** Dada una presentación, cuando pulsa «Presentar», entonces se abre en pantalla completa desde la diapositiva actual, con avance por teclado, clic o toque.
- **CA11.2** Dado el modo presentador, cuando lo abre, entonces ve la diapositiva actual, la siguiente, sus notas y el tiempo transcurrido.
- **CA11.3** Dadas las transiciones de la plantilla, cuando avanza, entonces las diapositivas cambian con una transición breve y los gráficos se dibujan con una animación, salvo con movimiento reducido.

## F12 · Exportar

Como usuario, quiero entregar la presentación en el formato que me piden.

- **CA12.1** Dada una presentación, cuando la descarga en PDF, entonces cada página se ve igual que la diapositiva en la app.
- **CA12.2** Dada una presentación, cuando la descarga en PPTX, entonces se abre en PowerPoint y en Keynote con los textos editables, la plantilla aplicada, los gráficos como imagen y las notas del presentador.
- **CA12.3** Dada una exportación en curso, cuando tarda, entonces ve el avance y puede seguir editando.

## F13 · Compartir

Como usuario, quiero compartir la presentación con un link; como invitado, quiero verla sin crear una cuenta.

- **CA13.1** Dada una presentación, cuando activa su link y lo copia, entonces quien lo abra ve las diapositivas y puede presentarlas, sin fuentes, datos, chat ni edición.
- **CA13.2** Dado un link desactivado o inventado, cuando alguien lo abre, entonces ve «Este link no está disponible», sin datos de ninguna presentación.
- **CA13.3** Dado un link activo, cuando el usuario lo desactiva y lo vuelve a activar, entonces el link anterior deja de funcionar y se genera uno nuevo.
- **CA13.4** Dada una presentación compartida, cuando el usuario la cambia, entonces el invitado ve la versión nueva al recargar.
