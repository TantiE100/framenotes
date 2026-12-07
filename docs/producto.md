# Framenotes · Producto

Framenotes es un agente que arma presentaciones. Le dices qué necesitas, le pasas tus documentos y tus datos, y arma la presentación completa: estructura, textos, gráficos de tus datos, diseño y notas del presentador. Después la ajustas conversando o tocando lo que quieras cambiar, y la presentas o la descargas. Recuerda cómo te gusta trabajar y usa tus plantillas.

## Problema

Armar una presentación toma horas y casi todo ese tiempo no es pensar: es acomodar cajas, copiar cifras de un Excel, hacer gráficos a mano, pelear con la plantilla de la universidad o de la empresa y repetir cada vez las mismas indicaciones de estilo. Las herramientas con IA generan diapositivas genéricas: no usan tus datos reales, no respetan tu plantilla y olvidan lo que les pediste la vez anterior.

## Usuarios

- **Estudiantes:** exposiciones, defensas y trabajos con la plantilla de su universidad.
- **Profesionales:** informes de resultados, propuestas y reuniones con la plantilla de su empresa y sus datos.
- **Invitado:** quien recibe el link de una presentación. La ve y la presenta sin cuenta; no puede cambiarla.

## Conceptos

- **Presentación:** un conjunto ordenado de diapositivas con su plantilla, sus fuentes y sus datos.
- **Diapositiva:** una página 16:9 con un diseño (portada, sección, título y texto, dos columnas, gráfico, cifra destacada, tabla, cita, imagen, cierre) y sus notas del presentador.
- **Plantilla:** colores, tipografías, logo y diseños de diapositiva. Hay plantillas incluidas (académica, ejecutiva, propuesta, informe de datos, clase) y plantillas propias: creadas desde un PPTX de la universidad o la empresa, o guardadas desde una presentación.
- **Fuente:** un documento que el agente usa como contenido (PDF, DOCX, Markdown o texto pegado). Lo que dicen las diapositivas sale de las fuentes o de lo que el usuario pidió.
- **Datos:** una tabla subida (CSV o Excel) o pegada. El agente la analiza, encuentra lo relevante y arma gráficos y cifras que siguen conectados a la tabla.
- **Gráfico:** barras, líneas, área, torta, dispersión o cifra destacada, calculado desde los datos con su filtro y su agrupación.
- **Agente:** el asistente que crea y modifica la presentación con herramientas (leer fuentes, consultar datos, crear y editar diapositivas, aplicar plantilla) y explica lo que hizo en cada paso.
- **Preferencias:** lo que el agente recuerda del usuario: idioma, tono, nivel de detalle, plantilla favorita, estilo de gráficos y reglas propias («nunca más de cinco viñetas»). El usuario las ve y las edita.
- **Versión:** cada cambio del agente o del usuario queda en el historial y se puede deshacer.

## Flujo principal

1. El usuario entra y ve una sola caja: «¿Qué presentación necesitas?». Escribe lo que quiere y, si tiene, adjunta documentos y datos.
2. Elige una plantilla o deja la sugerida por sus preferencias.
3. El agente lee las fuentes, analiza los datos, propone el esquema de la presentación y la arma: las diapositivas aparecen una a una mientras se generan.
4. El usuario la revisa. Para cambiar algo, lo pide en el chat («la 4 en dos columnas», «compara solo 2025 y 2026») o selecciona un elemento de una diapositiva y dice qué cambiar. También puede escribir directamente sobre la diapositiva.
5. Cuando el usuario corrige algo que parece una preferencia, el agente pregunta si quiere recordarlo para las próximas.
6. Presenta en pantalla completa con sus notas, la descarga en PDF o PPTX, o comparte un link.

## Reglas

### Contenido y datos

- El agente no inventa cifras: todo número de una diapositiva sale de los datos o de una fuente, y muestra de dónde salió.
- Si el pedido necesita datos o información que no tiene, el agente lo dice y pregunta, en vez de rellenar.
- Un gráfico sigue conectado a su tabla: si el usuario reemplaza la tabla con una versión nueva, los gráficos y las cifras se recalculan.
- Fuentes: PDF, DOCX, Markdown y texto, hasta 10 por presentación y 20 MB cada una. Datos: CSV y XLSX, hasta 5 tablas por presentación, 50 000 filas y 10 MB cada una.
- Una presentación tiene de 1 a 40 diapositivas.

### Agente

- Cada respuesta del agente muestra los pasos que dio (leyó una fuente, consultó los datos, creó o cambió diapositivas) y qué diapositivas tocó.
- Los cambios del agente se aplican de inmediato y se pueden deshacer en un paso.
- El agente solo cambia lo que se le pidió: pedir un cambio en una diapositiva no reescribe las demás.
- Si el pedido es ambiguo o grande («hazla de nuevo»), el agente confirma antes de reemplazar contenido.

### Plantillas

- Una plantilla propia se crea desde un PPTX: Framenotes toma sus colores, tipografías y logo. Si una tipografía no está disponible, usa la más parecida y lo dice.
- Guardar una presentación como plantilla guarda su diseño, no su contenido.
- Cambiar la plantilla de una presentación conserva el contenido y rehace el diseño.

### Preferencias

- El agente solo guarda una preferencia cuando el usuario la acepta o la escribe.
- Las preferencias se aplican a todas las presentaciones nuevas; un pedido explícito en una presentación manda sobre ellas.
- El usuario ve, edita y borra sus preferencias en un solo lugar.

### Compartir y exportar

- El link de una presentación se activa y se desactiva; desactivarlo lo invalida de inmediato.
- El invitado ve la presentación y la puede presentar, pero no ve las fuentes, los datos ni el chat, y no cambia nada.
- El PDF y el PPTX se ven igual que en la app. En el PPTX, los textos son editables y los gráficos van como imagen.

## Fuera de alcance

- Grabar, narrar o convertir a video; audio y voz.
- Generar fotos o ilustraciones con IA: se usan íconos, formas, gráficos y las imágenes que suba el usuario.
- Edición en tiempo real entre varias personas.
- Conexión directa a bases de datos, Google Sheets u otras fuentes en línea.
- Pagos y planes.

## Criterio de éxito del prototipo

Con un pedido de una línea, un documento de 5 páginas y un Excel de ventas, el agente arma en menos de dos minutos una presentación de 8 a 12 diapositivas con la plantilla elegida, gráficos correctos de los datos y notas del presentador; tres pedidos de ajuste se resuelven bien sin tocar lo demás; y una preferencia aceptada se aplica sola en la presentación siguiente.
