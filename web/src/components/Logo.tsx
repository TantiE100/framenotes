import type { SVGProps } from "react";

const framePath =
  "M6 1h12a4 4 0 0 1 4 4v14a4 4 0 0 1-4 4H6a4 4 0 0 1-4-4V5a4 4 0 0 1 4-4zM3.9 4.5h2v3h-2zM3.9 10.5h2v3h-2zM3.9 16.5h2v3h-2zM18.1 4.5h2v3h-2zM18.1 10.5h2v3h-2zM18.1 16.5h2v3h-2zM8 4.5h8v6.5H8zM8 14h8v1.8H8zM8 17.7h5.5v1.8H8z";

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
      <path fill="currentColor" fillRule="evenodd" d={framePath} />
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
