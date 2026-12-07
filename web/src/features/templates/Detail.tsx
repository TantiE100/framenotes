import { Check, TriangleAlert } from "lucide-react";
import { Modal } from "@/components/Modal.tsx";
import { Preview } from "@/features/templates/Preview.tsx";
import { matchLabels, reportHeadline } from "@/features/templates/templates.model.ts";
import type { Layout, Template } from "@/lib/types.ts";

const layouts: Layout[] = ["cover", "title_text", "chart", "stat", "table", "quote"];

export function Detail({ template, onClose }: { template: Template | null; onClose: () => void }) {
  const report = template?.import_report ?? null;
  return (
    <Modal
      open={template !== null}
      onOpenChange={(open) => !open && onClose()}
      title={template?.name ?? ""}
      description={
        template === null ? undefined : `${template.theme.fonts.heading.web} y ${template.theme.fonts.body.web}`
      }
      size="lg"
    >
      {template === null ? null : (
        <div className="detail">
          <div className="detail-previews">
            {layouts.map((layout) => (
              <Preview key={layout} theme={template.theme} layout={layout} name={template.name} />
            ))}
          </div>
          <div className="detail-palette" role="group" aria-label="Paleta">
            {template.theme.palette.map((color) => (
              <span key={color} className="swatch" style={{ background: color }} title={color} />
            ))}
          </div>
          {report === null ? null : (
            <section className="report" aria-label="Informe de importación">
              <h3 className="report-title">
                {reportHeadline(report).startsWith("Se importó sin") ? (
                  <Check size={16} aria-hidden="true" />
                ) : (
                  <TriangleAlert size={16} aria-hidden="true" />
                )}
                {reportHeadline(report)}
              </h3>
              <ul className="report-fonts">
                {report.fonts.map((font) => (
                  <li key={font.role}>
                    <span className="eyebrow">{font.role === "heading" ? "Títulos" : "Texto"}</span>
                    {font.original}
                    {font.match === "same" ? "" : ` → ${font.web}`}
                    <span className="report-match" data-match={font.match}>
                      {matchLabels[font.match]}
                    </span>
                  </li>
                ))}
              </ul>
              <ul className="report-notes">
                {report.notes.map((note) => (
                  <li key={note}>{note}</li>
                ))}
              </ul>
            </section>
          )}
        </div>
      )}
    </Modal>
  );
}
