export const speakerColors = [
  "#3B6EA8",
  "#B4543A",
  "#4E8A5B",
  "#8A5DB0",
  "#B08A2E",
  "#2E8A8A",
  "#A64D79",
  "#6B7280",
] as const;

export function speakerColor(number: number): string {
  const index = (Math.max(1, number) - 1) % speakerColors.length;
  return speakerColors[index] ?? speakerColors[0];
}

export function speakerInitial(label: string): string {
  const match = /^Hablante\s+(\d+)$/.exec(label.trim());
  if (match?.[1] !== undefined) {
    return match[1];
  }
  return label.trim().charAt(0).toUpperCase() || "?";
}

export function colorOfKey(key: string): string {
  let hash = 0;
  for (const char of key) {
    hash = (hash * 31 + char.charCodeAt(0)) >>> 0;
  }
  return speakerColors[hash % speakerColors.length] ?? speakerColors[0];
}
