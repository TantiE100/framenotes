# Framenotes — PoC en Angular

Plataforma web de revisión y aprobación de video para productoras audiovisuales de Cochabamba. El cliente deja observaciones ancladas al cuadro exacto del video, con dibujos sobre la imagen, y el editor las resuelve como tareas hasta la aprobación de la versión.

Proyecto Procesual — Programación Gráfica y Multimedia I (PGM-611), UNIFRANZ.

## Ejecutar

```bash
cd web
npm install
npm start
```

Abrir http://localhost:4200

## Qué incluye

- Proyectos con versiones y estado (en revisión, cambios solicitados, aprobada)
- Reproductor con navegación cuadro por cuadro y timecode SMPTE
- Timeline con marcadores de comentarios
- Anotación sobre el video (lápiz, flecha, rectángulo) en canvas
- Comentarios con código de tiempo, filtros y resolución
- Perfiles Cliente / Editor y aprobación de versiones
- Persistencia en `localStorage` (botón «Restablecer demo» para volver al estado inicial)

Atajos: `Espacio` reproduce o pausa · `← →` mueven un cuadro · `Shift + ← →` mueven un segundo · `Esc` descarta el dibujo.

## Stack

Angular 22 (standalone, zoneless, signals) · TypeScript · SCSS · HTML5 Video · Canvas 2D

## Agente de IA

La definición del agente usado para desarrollar el frontend está en [`.claude/agents/framenotes-frontend.md`](.claude/agents/framenotes-frontend.md).

## Créditos

Videos de demostración: *Sintel* © Blender Foundation | durian.blender.org, bajo licencia CC BY 3.0.
