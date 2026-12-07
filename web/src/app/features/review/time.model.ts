import type { FrameRate } from "../../core/contract/types";

const EPSILON = 1e-6;

export function framesPerSecond(rate: FrameRate): number {
  return rate.num / rate.den;
}

function base(rate: FrameRate): number {
  return Math.max(1, Math.round(framesPerSecond(rate)));
}

export function frameAtSeconds(seconds: number, rate: FrameRate): number {
  return Math.max(0, Math.floor(seconds * framesPerSecond(rate) + EPSILON));
}

export function frameAtMs(ms: number, rate: FrameRate): number {
  return frameAtSeconds(ms / 1000, rate);
}

export function secondsOfFrame(frame: number, rate: FrameRate): number {
  return (frame + 0.5) / framesPerSecond(rate);
}

export function totalFrames(durationMs: number, rate: FrameRate): number {
  return Math.max(1, Math.ceil((durationMs / 1000) * framesPerSecond(rate) - EPSILON));
}

export function clampFrame(frame: number, total: number): number {
  return Math.min(Math.max(0, frame), Math.max(0, total - 1));
}

export function ratioOfFrame(frame: number, total: number): number {
  return total <= 1 ? 0 : clampFrame(frame, total) / (total - 1);
}

export function frameOfRatio(ratio: number, total: number): number {
  const clamped = Math.min(1, Math.max(0, ratio));
  return clampFrame(Math.round(clamped * (total - 1)), total);
}

function pad(value: number): string {
  return String(value).padStart(2, "0");
}

export function formatTimecode(frame: number, rate: FrameRate): string {
  const perSecond = base(rate);
  const seconds = Math.floor(frame / perSecond);
  return `${pad(Math.floor(seconds / 60))}:${pad(seconds % 60)}:${pad(frame % perSecond)}`;
}

export function formatClock(ms: number): string {
  const seconds = Math.floor(ms / 1000);
  return `${pad(Math.floor(seconds / 60))}:${pad(seconds % 60)}`;
}
