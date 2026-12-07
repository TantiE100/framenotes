import { slideWidth } from "./config.ts";

const widthInches = 13.333;

export function inches(pixels: number): number {
  return (pixels / slideWidth) * widthInches;
}

export function points(pixels: number): number {
  return (pixels * (widthInches * 72)) / slideWidth;
}

export function hex(css: string): string {
  if (css.startsWith("#")) {
    const body = css.slice(1).toUpperCase();
    return body.length === 3 ? [...body].map((char) => char + char).join("") : body.slice(0, 6);
  }
  const parts = css.match(/[\d.]+/g)?.map(Number) ?? [0, 0, 0];
  return parts
    .slice(0, 3)
    .map((value) => Math.round(value).toString(16).padStart(2, "0"))
    .join("")
    .toUpperCase();
}

export function alpha(css: string): number {
  const parts = css.match(/[\d.]+/g)?.map(Number) ?? [];
  return css.startsWith("rgba") && parts[3] !== undefined ? parts[3] : 1;
}

export function transparent(css: string): boolean {
  return css === "transparent" || (css.startsWith("rgba") && alpha(css) === 0);
}

export function firstFamily(stack: string): string {
  const first = stack.split(",")[0] ?? stack;
  return first.trim().replace(/^["']|["']$/g, "");
}
