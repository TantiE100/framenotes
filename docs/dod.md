# Framenotes · Definición de terminado

Una feature está terminada cuando cumple todos sus [criterios de aceptación](criterios.md) y cada punto de esta lista. Lo que no se cumple no se presenta como terminado.

## Toda feature

- **Probada en ejecución.** Cada criterio se comprobó en el navegador con un video real, no leyendo el código.
- **Pruebas automáticas.** Las reglas de [producto.md](producto.md) que la feature toca (estados, permisos, transiciones) tienen pruebas en el backend, y pasan.
- **Verificación estática en verde.** Tipos, lint y formato pasan en el frontend y en el backend.
- **Responsiva.** Probada a 375 px de ancho (celular) y a 1440 px (escritorio), con mouse y con toque.
- **Estados completos.** Carga con esqueletos, vacío con su siguiente paso y error con su motivo y la forma de salir. Ninguna pantalla queda en blanco.
- **Sin ruido.** Ningún error ni advertencia en la consola del navegador ni en el log del servidor durante su flujo.
- **Permisos.** Lo que es del editor rechaza a quien no tiene sesión, y el link de un cliente no da acceso a nada fuera de su proyecto. Ambos casos tienen prueba.
- **Idioma.** Textos de la interfaz y errores de la API en español; código, esquema, rutas y commits en inglés.
- **Código limpio.** Sin comentarios, sin código muerto y sin valores mágicos: las reglas del producto son constantes con nombre.
- **Configuración.** Solo infraestructura y secretos en `.env`; sin valores por defecto; `.env.example` con los secretos en blanco; ningún secreto en el repo.
- **Documentada.** Si cambia la API, el esquema o la forma de correr el proyecto, la documentación se actualiza en el mismo commit.

## Features con IA (F8, F9, F11)

- **Salida validada.** La respuesta de la IA se valida contra su esquema antes de guardarla o mostrarla; si no lo cumple, se trata como un fallo.
- **Fallo controlado.** Si la IA falla o tarda demasiado, el usuario ve el error y puede reintentar sin perder lo que hizo.
- **Casos borde probados.** Cada caso borde de los criterios de la feature se probó con el video de demostración y quedó registrado con su resultado.
- **Sin invento.** Cada dato que la IA muestra se puede rastrear a un comentario, una tarea, un cuadro o un fragmento de la transcripción del proyecto.

## Features multimedia (F3, F5, F6, F10)

- **Videos de prueba.** Probada con un video horizontal con voz, uno vertical (9:16) y uno sin audio.
- **Precisión de cuadro.** Un comentario creado en un cuadro se vuelve a mostrar en ese mismo cuadro, y su dibujo en la misma posición relativa, a cualquier tamaño del reproductor.
