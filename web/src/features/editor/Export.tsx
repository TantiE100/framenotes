import { Popover, PopoverContent, PopoverTrigger } from "@ui-sdk/react/popover";
import { Download, FileText, Presentation as PresentationIcon } from "lucide-react";
import { useState } from "react";
import { Button } from "@/components/Button.tsx";
import { Spinner } from "@/components/Spinner.tsx";
import { notify } from "@/components/Toaster.tsx";
import { exportFileUrl, useCreateExport, useExportStatus } from "@/features/export/export.api.ts";
import { messageOf } from "@/lib/errors.ts";
import { formatBytes } from "@/lib/format.ts";

type Format = "pdf" | "pptx";

const formats: Array<{ format: Format; label: string; hint: string; icon: typeof FileText }> = [
  { format: "pdf", label: "PDF", hint: "Para enviar o imprimir", icon: FileText },
  { format: "pptx", label: "PowerPoint", hint: "Textos y notas editables", icon: PresentationIcon },
];

export function Export({ presentationId, allowed }: { presentationId: number; allowed: boolean }) {
  const create = useCreateExport(presentationId);
  const [exportId, setExportId] = useState<number | null>(null);
  const status = useExportStatus(presentationId, exportId);
  const current = status.data;
  const working = current !== undefined && (current.status === "queued" || current.status === "rendering");
  return (
    <Popover>
      <PopoverTrigger className="button" data-variant="secondary" data-size="md" disabled={!allowed}>
        <Download size={16} aria-hidden="true" />
        <span className="bar-label">Exportar</span>
      </PopoverTrigger>
      <PopoverContent align="end" className="share-pop">
        <h2 className="pop-title">Exportar</h2>
        <div className="export-formats">
          {formats.map((entry) => (
            <button
              key={entry.format}
              type="button"
              className="export-format"
              disabled={working || create.isPending}
              onClick={() =>
                create.mutate(entry.format, {
                  onSuccess: (created) => setExportId(created.id),
                  onError: (error) => notify.error("No se pudo exportar", messageOf(error)),
                })
              }
            >
              <entry.icon size={20} aria-hidden="true" />
              <span className="export-name">{entry.label}</span>
              <span className="export-hint">{entry.hint}</span>
            </button>
          ))}
        </div>
        {current === undefined ? null : (
          <div className="export-status" role="status" data-status={current.status}>
            {working ? (
              <>
                <Spinner />
                <span>{current.status === "queued" ? "En cola…" : "Armando el archivo…"}</span>
              </>
            ) : current.status === "ready" ? (
              <>
                <span className="export-file">
                  {current.file_name}
                  {current.byte_size === null ? "" : ` · ${formatBytes(current.byte_size)}`}
                </span>
                <Button
                  variant="primary"
                  size="sm"
                  render={<a href={exportFileUrl(presentationId, current.id)} download={current.file_name} />}
                >
                  Descargar
                </Button>
              </>
            ) : (
              <span className="export-failed">{current.failure?.error ?? "No pudimos generar el archivo."}</span>
            )}
          </div>
        )}
      </PopoverContent>
    </Popover>
  );
}
