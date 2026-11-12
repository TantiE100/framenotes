INSERT INTO projects (id, name, client, poster_url, created_at) VALUES
  ('p-trailer', 'Tráiler oficial — Sintel', 'Andina Films', 'media/trailer-poster.jpg', '2026-09-28T14:00:00Z'),
  ('p-teaser', 'Teaser 15s para redes', 'Andina Films', 'media/teaser-poster.jpg', '2026-10-02T16:30:00Z'),
  ('p-bumper', 'Bumper de logo 7s', 'Festival Animarte', 'media/bumper-poster.jpg', '2026-10-09T10:15:00Z');

INSERT INTO versions (id, project_id, number, video_url, fps, uploaded_at, status, decision_by, decision_at) VALUES
  ('v-trailer-1', 'p-trailer', 1, 'media/trailer-v1.mp4', 24, '2026-09-30T18:00:00Z', 'changes_requested', 'Lucía Rojas', '2026-10-01T13:20:00Z'),
  ('v-trailer-2', 'p-trailer', 2, 'media/trailer-v2.mp4', 24, '2026-10-08T21:40:00Z', 'in_review', NULL, NULL),
  ('v-teaser-1', 'p-teaser', 1, 'media/teaser-v1.mp4', 24, '2026-10-04T12:00:00Z', 'approved', 'Lucía Rojas', '2026-10-05T09:10:00Z'),
  ('v-bumper-1', 'p-bumper', 1, 'media/bumper-v1.mp4', 24, '2026-10-10T17:25:00Z', 'in_review', NULL, NULL);

INSERT INTO comments (id, version_id, frame, author, role, text, created_at, resolved, strokes) VALUES
  ('c-1', 'v-trailer-1', 252, 'Lucía Rojas', 'client', 'El texto «Blender Foundation presents» casi no se lee, ¿se puede agrandar?', '2026-10-01T12:58:00Z', 1,
    '[{"tool":"rect","color":"#ffc53d","points":[{"x":0.4,"y":0.44},{"x":0.6,"y":0.56}]}]'),
  ('c-2', 'v-trailer-1', 732, 'Lucía Rojas', 'client', 'En general el tráiler se siente un poco apagado. Subir contraste y color.', '2026-10-01T13:05:00Z', 1, '[]'),
  ('c-3', 'v-trailer-2', 96, 'Lucía Rojas', 'client', 'Los primeros segundos en la nieve siguen muy oscuros. ¿Podemos aclararlos un poco?', '2026-10-09T15:02:00Z', 0,
    '[{"tool":"rect","color":"#ff4d4f","points":[{"x":0.08,"y":0.2},{"x":0.92,"y":0.8}]}]'),
  ('c-4', 'v-trailer-2', 372, 'Lucía Rojas', 'client', 'Este plano del anciano se siente largo, recortaría más o menos un segundo.', '2026-10-09T15:06:00Z', 0, '[]'),
  ('c-5', 'v-trailer-2', 504, 'Lucía Rojas', 'client', '¿Un leve zoom-in hacia ella acá? Que se sienta más la tensión.', '2026-10-09T15:09:00Z', 0,
    '[{"tool":"pen","color":"#ff4d4f","points":[{"x":0.5560,"y":0.4702},{"x":0.5508,"y":0.4950},{"x":0.5436,"y":0.5180},{"x":0.5345,"y":0.5385},{"x":0.5239,"y":0.5561},{"x":0.5120,"y":0.5704},{"x":0.4990,"y":0.5809},{"x":0.4853,"y":0.5875},{"x":0.4713,"y":0.5900},{"x":0.4572,"y":0.5883},{"x":0.4434,"y":0.5824},{"x":0.4303,"y":0.5725},{"x":0.4181,"y":0.5589},{"x":0.4073,"y":0.5419},{"x":0.3979,"y":0.5219},{"x":0.3904,"y":0.4993},{"x":0.3848,"y":0.4748},{"x":0.3813,"y":0.4490},{"x":0.3800,"y":0.4224},{"x":0.3809,"y":0.3958},{"x":0.3840,"y":0.3698},{"x":0.3892,"y":0.3450},{"x":0.3964,"y":0.3220},{"x":0.4055,"y":0.3015},{"x":0.4161,"y":0.2839},{"x":0.4280,"y":0.2696},{"x":0.4410,"y":0.2591},{"x":0.4547,"y":0.2525},{"x":0.4687,"y":0.2500},{"x":0.4828,"y":0.2517},{"x":0.4966,"y":0.2576},{"x":0.5097,"y":0.2675},{"x":0.5219,"y":0.2811},{"x":0.5327,"y":0.2981},{"x":0.5421,"y":0.3181},{"x":0.5496,"y":0.3407},{"x":0.5552,"y":0.3652},{"x":0.5587,"y":0.3910},{"x":0.5600,"y":0.4176},{"x":0.5591,"y":0.4442},{"x":0.5560,"y":0.4702}]}]'),
  ('c-6', 'v-trailer-2', 732, 'Lucía Rojas', 'client', '¡Este plano quedó perfecto con la corrección de color!', '2026-10-09T15:12:00Z', 1, '[]'),
  ('c-7', 'v-trailer-2', 960, 'Lucía Rojas', 'client', 'El logo debería aparecer aquí, junto con el golpe de música. Ahora entra tarde.', '2026-10-09T15:15:00Z', 0,
    '[{"tool":"arrow","color":"#ffc53d","points":[{"x":0.72,"y":0.72},{"x":0.56,"y":0.5}]}]'),
  ('c-8', 'v-trailer-2', 1176, 'Lucía Rojas', 'client', 'Falta agregar el logo de Andina Films en los créditos finales.', '2026-10-09T15:18:00Z', 0,
    '[{"tool":"rect","color":"#ff4d4f","points":[{"x":0.36,"y":0.8},{"x":0.64,"y":0.9}]}]'),
  ('c-9', 'v-teaser-1', 288, 'Lucía Rojas', 'client', 'Ideal para Instagram. Aprobado de mi parte.', '2026-10-05T09:08:00Z', 1, '[]');
