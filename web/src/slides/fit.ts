import { minFitRatio } from "@/slides/types.ts";

export type FitResult = { size: number; overflow: boolean };

const steps = 12;

export function fitSize(base: number, overflows: (size: number) => boolean, ratio = minFitRatio): FitResult {
  if (!overflows(base)) {
    return { size: base, overflow: false };
  }
  const floor = Math.floor(base * ratio);
  if (overflows(floor)) {
    return { size: floor, overflow: true };
  }
  let high = base;
  let low = floor;
  for (let step = 0; step < steps && high - low > 0.5; step += 1) {
    const middle = (high + low) / 2;
    if (overflows(middle)) {
      high = middle;
    } else {
      low = middle;
    }
  }
  return { size: Math.floor(low), overflow: false };
}

export function statSizeFor(text: string, boxWidth: number, designSize: number): number {
  const glyphs = Math.max(text.length, 1);
  return Math.min(designSize, Math.floor(boxWidth / (glyphs * 0.52)));
}
