const pad = (n: number) => String(n).padStart(2, '0');

export function frameAt(seconds: number, fps: number): number {
  return Math.floor(seconds * fps + 1e-3);
}

export function timeOfFrame(frame: number, fps: number): number {
  return (frame + 0.5) / fps;
}

export function toTimecode(frame: number, fps: number): string {
  const ff = frame % fps;
  const total = Math.floor(frame / fps);
  const ss = total % 60;
  const mm = Math.floor(total / 60) % 60;
  const hh = Math.floor(total / 3600);
  return `${pad(hh)}:${pad(mm)}:${pad(ss)}:${pad(ff)}`;
}

export function toShortTime(frame: number, fps: number): string {
  const total = Math.floor(frame / fps);
  return `${Math.floor(total / 60)}:${pad(total % 60)}`;
}
