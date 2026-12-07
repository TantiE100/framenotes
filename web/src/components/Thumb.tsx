import { type ReactNode, useState } from "react";

type Props = { src: string | undefined; alt?: string; children?: ReactNode; className?: string };

export function Thumb({ src, alt = "", children, className }: Props) {
  const [failed, setFailed] = useState(false);
  const classes = ["thumb", className].filter(Boolean).join(" ");
  return (
    <span className={classes}>
      {src !== undefined && !failed ? (
        <img src={src} alt={alt} loading="lazy" decoding="async" onError={() => setFailed(true)} />
      ) : null}
      {children}
    </span>
  );
}
