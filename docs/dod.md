# Framenotes · Definición de terminado

Una feature está terminada cuando cumple todos sus [criterios de aceptación](criterios.md) y cada punto de esta lista. Lo que no se cumple no se presenta como terminado.

## Toda feature

- **Probada en ejecución.** Cada criterio se comprobó en el navegador con documentos y datos reales, no leyendo el código.
- **Pruebas automáticas.** Las reglas de [producto.md](producto.md) que la feature toca (estados, permisos, límites, transiciones) tienen pruebas en el backend, y pasan.
- **Verificación estática en verde.** Tipos, lint y formato pasan en el frontend y en el backend.
- **Responsiva.** El inicio, la biblioteca, presentar y las vistas del invitado se probaron a 375, 1440 y 2560 px; el editor, a 1280, 1440 y 2560 px, y en celular permite ver, presentar y pedir cambios al agente.
- **Estados completos.** Carga con esqueletos, vacío con su siguiente paso y error con su motivo y la forma de salir. Ninguna pantalla queda en blanco ni con huecos.
- **Accesible.** Se usa entera con el teclado, con foco visible, nombres accesibles en los controles y contraste AA.
- **Sin ruido.** Ningún error ni advertencia en la consola del navegador ni en el log del servidor durante su flujo.
- **Permisos.** Lo de un usuario rechaza a quien no tiene sesión y a cualquier otro usuario, y un link compartido no da acceso a nada fuera de su presentación. Ambos casos tienen prueba.
- **Idioma.** Textos de la interfaz y errores de la API en español; código, esquema, rutas y commits en inglés.
- **Código limpio.** Sin comentarios, sin código muerto y sin valores mágicos: las reglas del producto son constantes con nombre.
- **Configuración.** Solo infraestructura y secretos en `.env`; sin valores por defecto; `.env.example` con los secretos en blanco; ningún secreto en el repo.
- **Documentada.** Si cambia la API, el esquema o la forma de correr el proyecto, la documentación se actualiza en el mismo commit.

## Features con el agente (F4, F5, F7, F8, F10)

- **Salida validada.** Cada llamada a una herramienta del agente se valida contra su esquema y contra las reglas antes de aplicarse; si no cumple, el agente recibe el error y corrige, sin dejar la presentación a medias.
- **Sin invento.** Toda cifra viene de una consulta a los datos o de una fuente, y queda registrada con su origen.
- **Evals.** El agente tiene un set de evaluación versionado en el repo (pedidos de generación, de edición y de datos con su resultado esperado) que se corre con un comando y reporta su puntaje; el puntaje actual está en la documentación.
- **Fallo controlado.** Si la IA falla, la presentación queda en su último estado válido y el usuario puede reintentar.

## Features gráficas (F6, F8, F9, F11, F12)

- **Fidelidad.** La diapositiva se ve igual en el editor, al presentar, en el link compartido, en el PDF y en el PPTX (salvo la edición nativa de gráficos en el PPTX).
- **Plantillas de prueba.** Probada con cada plantilla incluida y con una plantilla creada desde un PPTX real.
- **Textos largos.** Ningún texto se sale de su caja: se reduce dentro de un rango o el agente lo acorta, y la diapositiva lo avisa.
