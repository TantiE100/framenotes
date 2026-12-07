import type { SVGProps } from "react";

export function Mark({ size = 24, ...props }: SVGProps<SVGSVGElement> & { size?: number }) {
  return (
    <svg
      xmlns="http://www.w3.org/2000/svg"
      viewBox="0 0 24 24"
      width={size}
      height={size}
      aria-hidden="true"
      {...props}
    >
      <rect x="1.5" y="2.5" width="21" height="11.5" rx="2.2" fill="none" stroke="currentColor" strokeWidth="1.8" />
      <rect x="5" y="6" width="8" height="2" rx="1" fill="currentColor" />
      <rect x="5" y="9.5" width="5" height="1.6" rx="0.8" fill="currentColor" opacity="0.55" />
      <rect x="2.5" y="17" width="19" height="1.9" rx="0.95" fill="currentColor" />
      <rect x="2.5" y="20.6" width="12.5" height="1.9" rx="0.95" fill="currentColor" opacity="0.6" />
    </svg>
  );
}

export function Wordmark({ size = 22 }: { size?: number }) {
  return (
    <span className="wordmark" style={{ fontSize: size }}>
      <Mark size={Math.round(size * 1.15)} />
      <span>Framenotes</span>
    </span>
  );
}
