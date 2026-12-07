import { confirm } from "@ui-sdk/react/alert-dialog";
import { AlertTriangle, Download, Link2, Play, TextSelect, Trash2 } from "lucide-react";
import { useState } from "react";
import { Button } from "@/components/Button.tsx";
import { Modal } from "@/components/Modal.tsx";
import { Skeleton } from "@/components/Skeleton.tsx";
import { Spinner } from "@/components/Spinner.tsx";
import { Empty, Failure } from "@/components/States.tsx";
import { TimeChip } from "@/components/TimeChip.tsx";
import { notify } from "@/components/Toaster.tsx";
import { useClips, useDeleteClip, useShareClip } from "@/features/clips/clips.api.ts";
import { clipStatusText } from "@/features/clips/clips.model.ts";
import { urls } from "@/features/meeting/source.model.ts";
import { messageOf } from "@/lib/errors.ts";
import { formatDateTime, formatDuration } from "@/lib/time.model.ts";
import type { Clip } from "@/lib/types.ts";

type Props = { meetingId: number; canCreate: boolean; onSeek: (ms: number) => void; onGoTranscript: () => void };

function shareLink(token: string): string {
  return `${window.location.origin}/c/${token}`;
}

function ClipDialog({ meetingId, clip, onClose }: { meetingId: number; clip: Clip; onClose: () => void }) {
  const share = useShareClip(meetingId);
  const remove = useDeleteClip(meetingId);
  const token = clip.share_token;
  return (
    <Modal
      open
      onOpenChange={(open) => !open && onClose()}
      title={clip.title}
      description={`${formatDuration(clip.end_ms - clip.start_ms)} · ${formatDateTime(clip.created_at)}`}
      size="lg"
    >
      <div className="clip-player">
        <video src={urls.clipVideo(meetingId, clip.id)} controls playsInline preload="metadata" />
      </div>
      <div className="clip-actions">
        <a className="button" data-variant="secondary" href={urls.clipVideo(meetingId, clip.id, true)} download>
          <Download size={16} aria-hidden="true" />
          Descargar
        </a>
        {token === null ? (
          <Button
            variant="secondary"
            disabled={share.isPending}
            onClick={() =>
              share.mutate(
                { clipId: clip.id, enabled: true },
                { onError: (cause) => notify.error("No pudimos crear el enlace", messageOf(cause)) },
              )
            }
          >
            <Link2 size={16} aria-hidden="true" />
            Crear enlace
          </Button>
        ) : (
          <>
            <Button
              variant="secondary"
              onClick={async () => {
                await navigator.clipboard.writeText(shareLink(token));
                notify.success("Enlace copiado");
              }}
            >
              <Link2 size={16} aria-hidden="true" />
              Copiar enlace
            </Button>
            <Button
              variant="ghost"
              disabled={share.isPending}
              onClick={() =>
                share.mutate(
                  { clipId: clip.id, enabled: false },
                  { onError: (cause) => notify.error("No pudimos quitar el enlace", messageOf(cause)) },
                )
              }
            >
              Quitar enlace
            </Button>
          </>
        )}
        <span className="clip-actions-spacer" />
        <Button
          variant="danger"
          disabled={remove.isPending}
          onClick={async () => {
            const sure = await confirm({
              title: "¿Borrar el clip?",
              description: "El video del clip y su enlace dejan de existir. La reunión no cambia.",
              confirmLabel: "Borrar",
              cancelLabel: "Cancelar",
            });
            if (sure) {
              remove.mutate(clip.id, {
                onSuccess: () => {
                  notify.success("Clip borrado");
                  onClose();
                },
                onError: (cause) => notify.error("No pudimos borrar el clip", messageOf(cause)),
              });
            }
          }}
        >
          <Trash2 size={16} aria-hidden="true" />
          Borrar
        </Button>
      </div>
    </Modal>
  );
}

export function Clips({ meetingId, canCreate, onSeek, onGoTranscript }: Props) {
  const clips = useClips(meetingId, true);
  const remove = useDeleteClip(meetingId);
  const [openId, setOpenId] = useState<number | null>(null);
  const items = clips.data ?? [];
  const opened = items.find((clip) => clip.id === openId);

  if (clips.isPending) {
    return (
      <div className="clips-list" role="status" aria-label="Cargando los clips">
        {[0, 1].map((row) => (
          <Skeleton key={row} height={88} />
        ))}
      </div>
    );
  }
  if (clips.isError) {
    return <Failure error={clips.error} onRetry={() => void clips.refetch()} title="No pudimos cargar los clips" />;
  }
  if (items.length === 0) {
    return (
      <Empty
        title="Todavía no hay clips"
        text="Un clip es un tramo corto de la reunión que puedes descargar o compartir con un enlace. Se crea seleccionando texto en la transcripción."
        {...(canCreate
          ? {
              action: (
                <Button variant="primary" onClick={onGoTranscript}>
                  <TextSelect size={16} aria-hidden="true" />
                  Elegir un tramo
                </Button>
              ),
            }
          : {})}
      />
    );
  }
  return (
    <>
      <ul className="clips-list">
        {items.map((clip) => (
          <li className="clip" key={clip.id} data-status={clip.status}>
            <div className="clip-icon" aria-hidden="true">
              {clip.status === "processing" ? (
                <Spinner />
              ) : clip.status === "failed" ? (
                <AlertTriangle size={20} />
              ) : (
                <Play size={20} fill="currentColor" />
              )}
            </div>
            <div className="clip-body">
              <p className="clip-title">{clip.title}</p>
              <p className="clip-meta">
                <TimeChip ms={clip.start_ms} onSeek={onSeek} />
                <span>{formatDuration(clip.end_ms - clip.start_ms)}</span>
                <span className="clip-status">{clipStatusText[clip.status]}</span>
              </p>
              {clip.status === "failed" && clip.failure !== null ? (
                <p className="clip-failure">{clip.failure}</p>
              ) : null}
            </div>
            {clip.status === "ready" ? (
              <Button variant="secondary" size="sm" onClick={() => setOpenId(clip.id)}>
                Ver clip
              </Button>
            ) : null}
            {clip.status === "failed" ? (
              <Button
                variant="secondary"
                size="sm"
                disabled={remove.isPending}
                onClick={() =>
                  remove.mutate(clip.id, {
                    onError: (cause) => notify.error("No pudimos borrar el clip", messageOf(cause)),
                  })
                }
              >
                <Trash2 size={14} aria-hidden="true" />
                Borrar
              </Button>
            ) : null}
          </li>
        ))}
      </ul>
      {opened === undefined ? null : <ClipDialog meetingId={meetingId} clip={opened} onClose={() => setOpenId(null)} />}
    </>
  );
}
