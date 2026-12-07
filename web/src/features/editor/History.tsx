import { Bot, Pencil, RotateCcw, Undo2, Wand2 } from "lucide-react";
import { Button } from "@/components/Button.tsx";
import { Modal } from "@/components/Modal.tsx";
import { Skeleton } from "@/components/Skeleton.tsx";
import { Failure } from "@/components/States.tsx";
import { useRevisions } from "@/features/editor/editor.api.ts";
import { formatRelative } from "@/lib/format.ts";
import type { Revision } from "@/lib/types.ts";

type Props = {
  presentationId: number;
  open: boolean;
  disabled: boolean;
  onClose: () => void;
  onRestore: (revision: Revision) => void;
  onRevert: (revision: Revision) => void;
};

const authors = {
  user: { label: "Tú", icon: Pencil },
  agent: { label: "Agente", icon: Bot },
  system: { label: "Sistema", icon: Wand2 },
} as const;

export function History({ presentationId, open, disabled, onClose, onRestore, onRevert }: Props) {
  const revisions = useRevisions(presentationId, open);
  return (
    <Modal
      open={open}
      onOpenChange={(next) => !next && onClose()}
      title="Historial"
      description="Cada cambio queda guardado. Puedes volver a una versión o deshacer un cambio del agente."
      size="lg"
    >
      {revisions.isPending ? (
        <div className="history-list">
          {Array.from({ length: 5 }, (_, position) => (
            <Skeleton key={position} height={52} radius={8} />
          ))}
        </div>
      ) : revisions.isError ? (
        <Failure error={revisions.error} onRetry={() => revisions.refetch()} compact />
      ) : (
        <ol className="history-list">
          {revisions.data.map((revision) => {
            const author = authors[revision.author];
            return (
              <li key={revision.id} className="history-item" data-undone={revision.undone_at !== null || undefined}>
                <span className="history-icon" data-author={revision.author}>
                  <author.icon size={16} aria-hidden="true" />
                </span>
                <div className="history-text">
                  <p className="history-summary">{revision.summary}</p>
                  <p className="history-meta">
                    {author.label} · {formatRelative(revision.created_at)}
                    {revision.undone_at === null ? "" : " · Deshecho"}
                  </p>
                </div>
                <div className="history-actions">
                  {revision.can_revert ? (
                    <Button size="sm" variant="ghost" disabled={disabled} onClick={() => onRevert(revision)}>
                      <Undo2 size={14} aria-hidden="true" />
                      Deshacer este cambio
                    </Button>
                  ) : null}
                  {revision.can_restore ? (
                    <Button size="sm" variant="ghost" disabled={disabled} onClick={() => onRestore(revision)}>
                      <RotateCcw size={14} aria-hidden="true" />
                      Volver aquí
                    </Button>
                  ) : null}
                </div>
              </li>
            );
          })}
        </ol>
      )}
    </Modal>
  );
}
