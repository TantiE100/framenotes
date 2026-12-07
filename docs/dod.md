# Framenotes · Definición de terminado

Una feature está terminada cuando cumple todos sus [criterios de aceptación](criterios.md) y cada punto de esta lista. Lo que no se cumple no se presenta como terminado.

## Toda feature

- **Probada en ejecución.** Cada criterio se comprobó en el navegador con una grabación real, no leyendo el código.
- **Pruebas automáticas.** Las reglas de [producto.md](producto.md) que la feature toca (estados, permisos, límites, transiciones) tienen pruebas en el backend, y pasan.
- **Verificación estática en verde.** Tipos, lint y formato pasan en el frontend y en el backend.
- **Responsiva.** Probada a 375 px de ancho (celular) y a 1440 px (escritorio), con mouse, teclado y toque.
- **Estados completos.** Carga con esqueletos, vacío con su siguiente paso y error con su motivo y la forma de salir. Ninguna pantalla queda en blanco.
- **Accesible.** Se usa entera con el teclado, con foco visible, nombres accesibles en los controles y contraste AA.
- **Sin ruido.** Ningún error ni advertencia en la consola del navegador ni en el log del servidor durante su flujo.
- **Permisos.** Lo de un usuario rechaza a quien no tiene sesión y a cualquier otro usuario, y un link compartido no da acceso a nada fuera de su reunión o su clip. Ambos casos tienen prueba.
- **Idioma.** Textos de la interfaz y errores de la API en español; código, esquema, rutas y commits en inglés.
- **Código limpio.** Sin comentarios, sin código muerto y sin valores mágicos: las reglas del producto son constantes con nombre.
- **Configuración.** Solo infraestructura y secretos en `.env`; sin valores por defecto; `.env.example` con los secretos en blanco; ningún secreto en el repo.
- **Documentada.** Si cambia la API, el esquema o la forma de correr el proyecto, la documentación se actualiza en el mismo commit.

## Features con IA (F7, F9, F10, F11, F12)

- **Salida validada.** La respuesta de la IA se valida contra su esquema antes de guardarla o mostrarla; si no lo cumple, se trata como un fallo.
- **Con respaldo.** Cada dato que la IA muestra (capítulo, decisión, tarea, seguimiento, sugerencia, cita) apunta a un momento de la transcripción o a una escena que existe; lo que no tiene respaldo se descarta antes de guardarse.
- **Fallo controlado.** Si la IA falla, la reunión sigue usable con lo que ya tiene y el usuario puede reintentar.
- **Casos borde probados.** Cada caso borde de los criterios de la feature se probó con las grabaciones de demostración y quedó registrado con su resultado.

## Features multimedia (F3, F4, F5, F6, F9, F13)

- **Grabaciones de prueba.** Probada con una reunión de dos personas con presentación, una grabación de cámara, una de solo audio, una vertical y una sin voz.
- **Sincronía.** La palabra resaltada coincide con lo que se oye, con un desfase menor a 300 ms, a cualquier velocidad.
- **Navegadores.** La grabación desde el navegador se probó en Chrome y en Safari de escritorio.
