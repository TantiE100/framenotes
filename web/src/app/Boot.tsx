import { Wordmark } from "@/components/Logo.tsx";

export function Boot() {
  return (
    <div className="boot" role="status" aria-label="Cargando">
      <Wordmark size={24} />
      <span className="boot-bar" />
    </div>
  );
}
