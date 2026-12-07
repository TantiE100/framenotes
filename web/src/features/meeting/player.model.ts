export const playbackRates = [1, 1.25, 1.5, 2] as const;

export const skipMs = 5000;

export function formatRate(rate: number): string {
  return `${String(rate).replace(".", ",")}×`;
}

export function clampTime(ms: number, durationMs: number): number {
  return Math.min(Math.max(0, ms), Math.max(0, durationMs));
}

export function nextRate(rate: number): number {
  const index = playbackRates.indexOf(rate as (typeof playbackRates)[number]);
  return playbackRates[(index + 1) % playbackRates.length] ?? 1;
}

export function parseSeekParam(value: string | null): number | null {
  if (value === null || !/^\d+$/.test(value)) {
    return null;
  }
  return Number(value);
}

export function isTypingTarget(target: EventTarget | null): boolean {
  if (!(target instanceof HTMLElement)) {
    return false;
  }
  return target.isContentEditable || ["INPUT", "TEXTAREA", "SELECT"].includes(target.tagName);
}
