export type Step = "next" | "previous" | "first" | "last";

export function clampIndex(index: number, total: number): number {
  return Math.max(0, Math.min(index, total - 1));
}

export function stepIndex(index: number, total: number, step: Step): number {
  switch (step) {
    case "next":
      return clampIndex(index + 1, total);
    case "previous":
      return clampIndex(index - 1, total);
    case "first":
      return 0;
    case "last":
      return clampIndex(total - 1, total);
  }
}

export function stepForKey(key: string): Step | null {
  if (["ArrowRight", "ArrowDown", "PageDown", " ", "Enter"].includes(key)) {
    return "next";
  }
  if (["ArrowLeft", "ArrowUp", "PageUp", "Backspace"].includes(key)) {
    return "previous";
  }
  if (key === "Home") {
    return "first";
  }
  if (key === "End") {
    return "last";
  }
  return null;
}

export function stepForSwipe(deltaX: number, deltaY: number): Step | null {
  if (Math.abs(deltaX) < 48 || Math.abs(deltaX) < Math.abs(deltaY) * 1.2) {
    return null;
  }
  return deltaX < 0 ? "next" : "previous";
}

export function stepForTap(x: number, width: number): Step {
  return x < width * 0.3 ? "previous" : "next";
}

export function direction(from: number, to: number): "forward" | "backward" {
  return to >= from ? "forward" : "backward";
}
