import { Link } from "react-router";
import { formatClock } from "@/lib/time.model.ts";

type Props = { ms: number; onSeek?: (ms: number) => void; to?: string; label?: string };

export function TimeChip({ ms, onSeek, to, label }: Props) {
  const text = formatClock(ms);
  const name = label ?? `Ir al minuto ${text}`;
  if (to !== undefined) {
    return (
      <Link className="time time-button" to={to} aria-label={name} onClick={(event) => event.stopPropagation()}>
        {text}
      </Link>
    );
  }
  if (onSeek === undefined) {
    return <span className="time">{text}</span>;
  }
  return (
    <button
      type="button"
      className="time time-button"
      aria-label={name}
      onClick={(event) => {
        event.stopPropagation();
        onSeek(ms);
      }}
    >
      {text}
    </button>
  );
}
