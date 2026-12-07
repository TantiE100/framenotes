import { deckImages } from "@/test/decks.ts";

export function placeholderSvg(assetId: number): string {
  const known = deckImages[assetId];
  const hue = known?.hue ?? (assetId * 47) % 360;
  const label = known?.label ?? `Imagen ${assetId}`;
  return `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 1600 900"><defs><linearGradient id="g" x1="0" y1="0" x2="1" y2="1"><stop offset="0" stop-color="hsl(${hue} 45% 78%)"/><stop offset="1" stop-color="hsl(${(hue + 30) % 360} 40% 58%)"/></linearGradient></defs><rect width="1600" height="900" fill="url(#g)"/><circle cx="1180" cy="260" r="120" fill="hsl(${(hue + 40) % 360} 70% 92%)"/><path d="M0 900 L420 420 L760 720 L1050 520 L1600 900 Z" fill="hsl(${hue} 38% 34%)" opacity="0.85"/><path d="M0 900 L300 640 L640 860 L900 700 L1600 900 Z" fill="hsl(${hue} 34% 24%)" opacity="0.9"/><text x="60" y="110" font-family="sans-serif" font-size="56" fill="#fff" opacity="0.9">${label}</text></svg>`;
}

export function placeholderUrl(assetId: number): string {
  return `data:image/svg+xml;utf8,${encodeURIComponent(placeholderSvg(assetId))}`;
}
