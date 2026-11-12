import { Point, Project, ReviewComment, Stroke, Version } from './models';

export interface DemoData {
  projects: Project[];
  versions: Version[];
  comments: ReviewComment[];
}

const RED = '#ff4d4f';
const YELLOW = '#ffc53d';

const CLIENT = 'Lucía Rojas';
const EDITOR = 'Santiago Echeverria';

function ellipse(cx: number, cy: number, rx: number, ry: number): Point[] {
  return Array.from({ length: 41 }, (_, i) => {
    const a = (i / 40) * Math.PI * 2 + 0.3;
    return { x: cx + Math.cos(a) * rx, y: cy + Math.sin(a) * ry };
  });
}

const rect = (color: string, x1: number, y1: number, x2: number, y2: number): Stroke => ({
  tool: 'rect',
  color,
  points: [
    { x: x1, y: y1 },
    { x: x2, y: y2 },
  ],
});

const arrow = (color: string, x1: number, y1: number, x2: number, y2: number): Stroke => ({
  tool: 'arrow',
  color,
  points: [
    { x: x1, y: y1 },
    { x: x2, y: y2 },
  ],
});

export function createDemoData(): DemoData {
  const projects: Project[] = [
    {
      id: 'p-trailer',
      name: 'Tráiler oficial — Sintel',
      client: 'Andina Films',
      posterUrl: 'media/trailer-poster.jpg',
      createdAt: '2026-09-28T14:00:00Z',
    },
    {
      id: 'p-teaser',
      name: 'Teaser 15s para redes',
      client: 'Andina Films',
      posterUrl: 'media/teaser-poster.jpg',
      createdAt: '2026-10-02T16:30:00Z',
    },
    {
      id: 'p-bumper',
      name: 'Bumper de logo 7s',
      client: 'Festival Animarte',
      posterUrl: 'media/bumper-poster.jpg',
      createdAt: '2026-10-09T10:15:00Z',
    },
  ];

  const versions: Version[] = [
    {
      id: 'v-trailer-1',
      projectId: 'p-trailer',
      number: 1,
      videoUrl: 'media/trailer-v1.mp4',
      fps: 24,
      uploadedAt: '2026-09-30T18:00:00Z',
      status: 'changes_requested',
      decision: { by: CLIENT, at: '2026-10-01T13:20:00Z' },
    },
    {
      id: 'v-trailer-2',
      projectId: 'p-trailer',
      number: 2,
      videoUrl: 'media/trailer-v2.mp4',
      fps: 24,
      uploadedAt: '2026-10-08T21:40:00Z',
      status: 'in_review',
    },
    {
      id: 'v-teaser-1',
      projectId: 'p-teaser',
      number: 1,
      videoUrl: 'media/teaser-v1.mp4',
      fps: 24,
      uploadedAt: '2026-10-04T12:00:00Z',
      status: 'approved',
      decision: { by: CLIENT, at: '2026-10-05T09:10:00Z' },
    },
    {
      id: 'v-bumper-1',
      projectId: 'p-bumper',
      number: 1,
      videoUrl: 'media/bumper-v1.mp4',
      fps: 24,
      uploadedAt: '2026-10-10T17:25:00Z',
      status: 'in_review',
    },
  ];

  const comments: ReviewComment[] = [
    {
      id: 'c-1',
      versionId: 'v-trailer-1',
      frame: 252,
      author: CLIENT,
      role: 'client',
      text: 'El texto «Blender Foundation presents» casi no se lee, ¿se puede agrandar?',
      createdAt: '2026-10-01T12:58:00Z',
      resolved: true,
      strokes: [rect(YELLOW, 0.4, 0.44, 0.6, 0.56)],
    },
    {
      id: 'c-2',
      versionId: 'v-trailer-1',
      frame: 732,
      author: CLIENT,
      role: 'client',
      text: 'En general el tráiler se siente un poco apagado. Subir contraste y color.',
      createdAt: '2026-10-01T13:05:00Z',
      resolved: true,
      strokes: [],
    },
    {
      id: 'c-3',
      versionId: 'v-trailer-2',
      frame: 96,
      author: CLIENT,
      role: 'client',
      text: 'Los primeros segundos en la nieve siguen muy oscuros. ¿Podemos aclararlos un poco?',
      createdAt: '2026-10-09T15:02:00Z',
      resolved: false,
      strokes: [rect(RED, 0.08, 0.2, 0.92, 0.8)],
    },
    {
      id: 'c-4',
      versionId: 'v-trailer-2',
      frame: 372,
      author: CLIENT,
      role: 'client',
      text: 'Este plano del anciano se siente largo, recortaría más o menos un segundo.',
      createdAt: '2026-10-09T15:06:00Z',
      resolved: false,
      strokes: [],
    },
    {
      id: 'c-5',
      versionId: 'v-trailer-2',
      frame: 504,
      author: CLIENT,
      role: 'client',
      text: '¿Un leve zoom-in hacia ella acá? Que se sienta más la tensión.',
      createdAt: '2026-10-09T15:09:00Z',
      resolved: false,
      strokes: [{ tool: 'pen', color: RED, points: ellipse(0.47, 0.42, 0.09, 0.17) }],
    },
    {
      id: 'c-6',
      versionId: 'v-trailer-2',
      frame: 732,
      author: CLIENT,
      role: 'client',
      text: '¡Este plano quedó perfecto con la corrección de color!',
      createdAt: '2026-10-09T15:12:00Z',
      resolved: true,
      strokes: [],
    },
    {
      id: 'c-7',
      versionId: 'v-trailer-2',
      frame: 960,
      author: CLIENT,
      role: 'client',
      text: 'El logo debería aparecer aquí, junto con el golpe de música. Ahora entra tarde.',
      createdAt: '2026-10-09T15:15:00Z',
      resolved: false,
      strokes: [arrow(YELLOW, 0.72, 0.72, 0.56, 0.5)],
    },
    {
      id: 'c-8',
      versionId: 'v-trailer-2',
      frame: 1176,
      author: CLIENT,
      role: 'client',
      text: 'Falta agregar el logo de Andina Films en los créditos finales.',
      createdAt: '2026-10-09T15:18:00Z',
      resolved: false,
      strokes: [rect(RED, 0.36, 0.8, 0.64, 0.9)],
    },
    {
      id: 'c-9',
      versionId: 'v-teaser-1',
      frame: 288,
      author: CLIENT,
      role: 'client',
      text: 'Ideal para Instagram. Aprobado de mi parte.',
      createdAt: '2026-10-05T09:08:00Z',
      resolved: true,
      strokes: [],
    },
  ];

  return { projects, versions, comments };
}

export const DEMO_USERS = { client: CLIENT, editor: EDITOR };
