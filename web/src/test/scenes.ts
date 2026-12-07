import type { MediaKind } from "@/test/data.ts";

function escapeText(text: string): string {
  return text.replaceAll("&", "&amp;").replaceAll("<", "&lt;").replaceAll(">", "&gt;");
}

const palettes = [
  ["#1f2a4d", "#2f4bd8", "#dfe5ff"],
  ["#23352c", "#2e7d4f", "#dff2e6"],
  ["#3a2a2a", "#b4543a", "#fbe6df"],
  ["#2a2f3a", "#8a5db0", "#ece2f5"],
  ["#2b3438", "#2e8a8a", "#dff1f1"],
  ["#38301f", "#b08a2e", "#f6ecd2"],
];

export function slideSvg(seed: number, text: string, media: MediaKind): string {
  const [dark, accent, light] = palettes[seed % palettes.length] ?? palettes[0] ?? ["#222", "#2f4bd8", "#fff"];
  const vertical = media === "vertical";
  const width = vertical ? 720 : 1280;
  const height = vertical ? 1280 : 720;
  const lines = text.split("\n");
  const title = escapeText(lines[0] ?? "");
  const rest = lines.slice(1).map(escapeText);
  const size = vertical ? 54 : 64;
  const barX = vertical ? 60 : 96;
  const bars = Array.from({ length: 5 }, (_, index) => {
    const barHeight = 90 + ((index * 53 + seed * 37) % 160);
    const barWidth = vertical ? 80 : 120;
    const x = barX + index * (barWidth + 24);
    return `<rect x="${x}" y="${height - 80 - barHeight}" width="${barWidth}" height="${barHeight}" rx="8" fill="${accent}" opacity="${0.35 + index * 0.13}"/>`;
  }).join("");
  const body = rest
    .map(
      (line, index) =>
        `<text x="${barX}" y="${(vertical ? 360 : 300) + index * 56}" font-family="Helvetica, Arial, sans-serif" font-size="${vertical ? 34 : 38}" fill="${light}" opacity="0.85">${line}</text>`,
    )
    .join("");
  return `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 ${width} ${height}" width="${width}" height="${height}"><rect width="${width}" height="${height}" fill="${dark}"/><rect x="${barX}" y="${vertical ? 120 : 96}" width="72" height="8" rx="4" fill="${accent}"/><text x="${barX}" y="${vertical ? 240 : 210}" font-family="Helvetica, Arial, sans-serif" font-weight="700" font-size="${size}" fill="#fff">${title}</text>${body}${bars}</svg>`;
}
