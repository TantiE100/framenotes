import { FileText, Loader2, Paperclip, Trash2 } from "lucide-react";
import { useRef } from "react";
import { Button } from "@/components/Button.tsx";
import { Skeleton } from "@/components/Skeleton.tsx";
import { Empty, Failure } from "@/components/States.tsx";
import { notify } from "@/components/Toaster.tsx";
import { useAttachSource, useRemoveSource, useSources } from "@/features/sources/sources.api.ts";
import { messageOf } from "@/lib/errors.ts";
import { formatBytes, plural } from "@/lib/format.ts";
import { useLimits } from "@/lib/limits.ts";
import type { Presentation } from "@/lib/types.ts";
import { uploadFile } from "@/lib/upload.ts";

type Props = { presentation: Presentation; onOpenSlide: (slideId: number) => void };

export function Sources({ presentation, onOpenSlide }: Props) {
  const sources = useSources(presentation.id);
  const attach = useAttachSource(presentation.id);
  const remove = useRemoveSource(presentation.id);
  const limits = useLimits();
  const input = useRef<HTMLInputElement | null>(null);
  const add = async (file: File) => {
    try {
      const upload = await uploadFile(file);
      await attach.mutateAsync(upload.id);
    } catch (error) {
      notify.error(`No se pudo agregar ${file.name}`, messageOf(error));
    }
  };
  return (
    <div className="side-section">
      <div className="side-head">
        <p className="side-lead">Documentos que el agente consulta y cita en las diapositivas.</p>
        <input
          ref={input}
          type="file"
          hidden
          accept={limits.data?.sources.extensions.map((entry) => `.${entry}`).join(",")}
          onChange={(event) => {
            const file = event.target.files?.[0];
            if (file !== undefined) {
              void add(file);
            }
            event.target.value = "";
          }}
        />
        <Button size="sm" onClick={() => input.current?.click()} data-pending={attach.isPending || undefined}>
          <Paperclip size={14} aria-hidden="true" />
          Agregar documento
        </Button>
      </div>
      {sources.isPending ? (
        <div className="source-list">
          <Skeleton height={86} radius={10} />
          <Skeleton height={86} radius={10} />
        </div>
      ) : sources.isError ? (
        <Failure error={sources.error} onRetry={() => sources.refetch()} compact />
      ) : sources.data.length === 0 ? (
        <Empty
          compact
          title="Sin documentos"
          text="Agrega un PDF, DOCX, Markdown o texto y el agente podrá usarlo con su página de origen."
        />
      ) : (
        <ul className="source-list">
          {sources.data.map((source) => (
            <li key={source.id} className="source" data-status={source.status}>
              <div className="source-head">
                <FileText size={16} aria-hidden="true" />
                <span className="source-name">{source.name}</span>
                <button
                  type="button"
                  className="icon-button"
                  aria-label={`Quitar ${source.name}`}
                  onClick={() =>
                    remove.mutate(source.id, {
                      onError: (error) => notify.error("No se pudo quitar", messageOf(error)),
                    })
                  }
                >
                  <Trash2 size={14} />
                </button>
              </div>
              <p className="source-meta">
                {formatBytes(source.byte_size)}
                {source.pages === null ? "" : ` · ${plural(source.pages, "página", "páginas")}`}
              </p>
              {source.status === "processing" ? (
                <p className="source-state">
                  <Loader2 size={13} className="spin" aria-hidden="true" />
                  Leyendo el documento…
                </p>
              ) : source.status === "failed" ? (
                <p className="source-error">{source.failure?.error ?? "No se pudo leer el documento."}</p>
              ) : (
                <>
                  <p className="source-summary">{source.summary}</p>
                  {source.outline.length === 0 ? null : (
                    <ul className="source-outline">
                      {source.outline.slice(0, 4).map((entry) => (
                        <li key={`${entry.title}-${entry.page}`}>
                          {entry.title}
                          {entry.page === null ? null : <span>p. {entry.page}</span>}
                        </li>
                      ))}
                    </ul>
                  )}
                  {source.slide_ids.length === 0 ? null : (
                    <div className="source-used">
                      <span className="eyebrow">Citado en</span>
                      {source.slide_ids.map((slideId) => {
                        const slide = presentation.slides.find((entry) => entry.id === slideId);
                        return slide === undefined ? null : (
                          <button
                            key={slideId}
                            type="button"
                            className="slide-chip"
                            onClick={() => onOpenSlide(slideId)}
                          >
                            {slide.position}
                          </button>
                        );
                      })}
                    </div>
                  )}
                </>
              )}
            </li>
          ))}
        </ul>
      )}
    </div>
  );
}
