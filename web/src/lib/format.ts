const zone = "America/La_Paz";

const dateFormat = new Intl.DateTimeFormat("es-BO", {
  day: "numeric",
  month: "short",
  year: "numeric",
  timeZone: zone,
});
const timeFormat = new Intl.DateTimeFormat("es-BO", {
  hour: "2-digit",
  minute: "2-digit",
  hour12: false,
  timeZone: zone,
});
const dayKey = new Intl.DateTimeFormat("en-CA", { timeZone: zone });

export function formatDate(iso: string): string {
  return dateFormat.format(new Date(iso)).replace(".", "");
}

export function formatTime(iso: string): string {
  return timeFormat.format(new Date(iso));
}

export function formatRelative(iso: string, now = Date.now()): string {
  const then = new Date(iso);
  const minutes = Math.round((now - then.getTime()) / 60_000);
  if (minutes < 1) {
    return "Ahora";
  }
  if (minutes < 60) {
    return `Hace ${minutes} min`;
  }
  const today = dayKey.format(new Date(now));
  const that = dayKey.format(then);
  if (today === that) {
    return `Hoy, ${formatTime(iso)}`;
  }
  const yesterday = dayKey.format(new Date(now - 86_400_000));
  if (yesterday === that) {
    return `Ayer, ${formatTime(iso)}`;
  }
  return formatDate(iso);
}

export function formatBytes(bytes: number): string {
  if (bytes < 1024) {
    return `${bytes} B`;
  }
  if (bytes < 1024 * 1024) {
    return `${Math.round(bytes / 1024)} KB`;
  }
  return `${(bytes / (1024 * 1024)).toFixed(1).replace(".", ",")} MB`;
}

export function formatCount(value: number): string {
  return new Intl.NumberFormat("es-BO").format(value).replaceAll(".", " ");
}

export function plural(count: number, one: string, many: string): string {
  return `${formatCount(count)} ${count === 1 ? one : many}`;
}

export function formatClock(totalSeconds: number): string {
  const minutes = Math.floor(totalSeconds / 60);
  const seconds = totalSeconds % 60;
  return `${String(minutes).padStart(2, "0")}:${String(seconds).padStart(2, "0")}`;
}
