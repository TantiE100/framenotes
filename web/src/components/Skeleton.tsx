import type { CSSProperties } from "react";

type Props = { width?: number | string; height?: number | string; radius?: number | string; className?: string };

export function Skeleton({ width, height, radius, className }: Props) {
  const style: CSSProperties = { width, height, borderRadius: radius };
  return <span className={["skeleton", className].filter(Boolean).join(" ")} style={style} aria-hidden="true" />;
}
