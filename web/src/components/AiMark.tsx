import { Tip } from "@/components/Tip.tsx";

export function AiMark({ label = "Redactado por IA a partir de la reunión" }: { label?: string }) {
  return (
    <Tip label={label}>
      <span className="ai-mark" role="img" aria-label={label}>
        IA
      </span>
    </Tip>
  );
}
