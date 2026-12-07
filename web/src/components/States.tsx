import { RotateCw, TriangleAlert } from "lucide-react";
import type { ReactNode } from "react";
import { Button } from "@/components/Button.tsx";
import { messageOf } from "@/lib/errors.ts";

type EmptyProps = {
  title: string;
  text: string;
  action?: ReactNode;
  sample?: ReactNode;
  compact?: boolean;
};

export function Empty({ title, text, action, sample, compact }: EmptyProps) {
  return (
    <section className="empty" data-compact={compact || undefined}>
      {sample === undefined ? null : (
        <div className="empty-sample" aria-hidden="true">
          {sample}
        </div>
      )}
      <div className="empty-copy">
        <h2 className="empty-title">{title}</h2>
        <p className="empty-text">{text}</p>
        {action === undefined ? null : <div className="empty-action">{action}</div>}
      </div>
    </section>
  );
}

type FailureProps = { error: unknown; onRetry?: () => void; title?: string; compact?: boolean };

export function Failure({ error, onRetry, title = "No pudimos cargar esto", compact }: FailureProps) {
  return (
    <section className="failure" role="alert" data-compact={compact || undefined}>
      <TriangleAlert size={20} className="failure-icon" aria-hidden="true" />
      <div className="failure-copy">
        <h2 className="failure-title">{title}</h2>
        <p className="failure-text">{messageOf(error)}</p>
      </div>
      {onRetry === undefined ? null : (
        <Button onClick={onRetry}>
          <RotateCw size={16} aria-hidden="true" />
          Reintentar
        </Button>
      )}
    </section>
  );
}
