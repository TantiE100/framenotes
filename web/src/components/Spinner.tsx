export function Spinner({ label }: { label?: string }) {
  return (
    <span
      className="spinner"
      {...(label === undefined ? { "aria-hidden": true } : { role: "status", "aria-label": label })}
    />
  );
}
