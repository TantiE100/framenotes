export const timeZone = "America/La_Paz";

const millisecondsPerDay = 86_400_000;
const recentDays = 6;

export function formatClock(ms: number): string {
  const total = Math.max(0, Math.floor(ms / 1000));
  const hours = Math.floor(total / 3600);
  const minutes = Math.floor((total % 3600) / 60);
  const seconds = total % 60;
  const pair = (value: number) => String(value).padStart(2, "0");
  return hours > 0 ? `${hours}:${pair(minutes)}:${pair(seconds)}` : `${pair(minutes)}:${pair(seconds)}`;
}

export function formatDuration(ms: number): string {
  const totalSeconds = Math.max(0, Math.round(ms / 1000));
  if (totalSeconds < 60) {
    return `${totalSeconds} s`;
  }
  const totalMinutes = Math.round(totalSeconds / 60);
  if (totalMinutes < 60) {
    return `${totalMinutes} min`;
  }
  const hours = Math.floor(totalMinutes / 60);
  const minutes = totalMinutes % 60;
  return minutes === 0 ? `${hours} h` : `${hours} h ${String(minutes).padStart(2, "0")} min`;
}

export function formatBytes(bytes: number): string {
  if (bytes >= 1024 ** 3) {
    return `${(bytes / 1024 ** 3).toLocaleString("es-BO", { maximumFractionDigits: 1 })} GB`;
  }
  if (bytes >= 1024 ** 2) {
    return `${Math.round(bytes / 1024 ** 2)} MB`;
  }
  return `${Math.max(1, Math.round(bytes / 1024))} KB`;
}

function part(date: Date, options: Intl.DateTimeFormatOptions): string {
  return new Intl.DateTimeFormat("es-BO", { timeZone, ...options }).format(date);
}

export function dayKey(iso: string): string {
  const date = new Date(iso);
  const year = part(date, { year: "numeric" });
  const month = part(date, { month: "2-digit" });
  const day = part(date, { day: "2-digit" });
  return `${year}-${month}-${day}`;
}

export function formatDate(iso: string): string {
  return part(new Date(iso), { day: "numeric", month: "short", year: "numeric" }).replace(".", "");
}

export function formatDateTime(iso: string): string {
  const date = new Date(iso);
  const day = part(date, { day: "numeric", month: "short" }).replace(".", "");
  const time = part(date, { hour: "2-digit", minute: "2-digit", hour12: false });
  return `${day}, ${time}`;
}

export function formatDue(dueOn: string): string {
  const date = new Date(`${dueOn}T12:00:00Z`);
  return new Intl.DateTimeFormat("es-BO", { timeZone: "UTC", weekday: "short", day: "numeric", month: "short" })
    .format(date)
    .replace(/\./g, "");
}

export type DateGroup = "today" | "week" | "earlier";

export const dateGroupLabels: Record<DateGroup, string> = {
  today: "Hoy",
  week: "Esta semana",
  earlier: "Antes",
};

function dayNumber(key: string): number {
  return Math.floor(Date.parse(`${key}T00:00:00Z`) / millisecondsPerDay);
}

export function dateGroup(iso: string, now: Date): DateGroup {
  const age = dayNumber(dayKey(now.toISOString())) - dayNumber(dayKey(iso));
  if (age <= 0) {
    return "today";
  }
  return age <= recentDays ? "week" : "earlier";
}

export function groupByDate<T>(items: T[], dateOf: (item: T) => string, now: Date) {
  const order: DateGroup[] = ["today", "week", "earlier"];
  const buckets = new Map<DateGroup, T[]>(order.map((group) => [group, []]));
  for (const item of items) {
    buckets.get(dateGroup(dateOf(item), now))?.push(item);
  }
  return order
    .map((group) => ({ group, label: dateGroupLabels[group], items: buckets.get(group) ?? [] }))
    .filter((entry) => entry.items.length > 0);
}

export function initialsOf(name: string): string {
  const words = name.trim().split(/\s+/).filter(Boolean);
  const first = words[0]?.[0] ?? "?";
  const last = words.length > 1 ? (words[words.length - 1]?.[0] ?? "") : "";
  return `${first}${last}`.toUpperCase();
}
