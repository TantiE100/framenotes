import { Loader2, Plus, Replace, Table2, Trash2 } from "lucide-react";
import { useRef, useState } from "react";
import { Button } from "@/components/Button.tsx";
import { Skeleton } from "@/components/Skeleton.tsx";
import { Empty, Failure } from "@/components/States.tsx";
import { notify } from "@/components/Toaster.tsx";
import { useDatasetActions, useDatasets } from "@/features/data/data.api.ts";
import { messageOf } from "@/lib/errors.ts";
import { formatCount } from "@/lib/format.ts";
import { useLimits } from "@/lib/limits.ts";
import type { ColumnType, Dataset, Presentation } from "@/lib/types.ts";
import { uploadFile } from "@/lib/upload.ts";

const typeLabels: Record<ColumnType, string> = { text: "Texto", number: "Número", date: "Fecha" };

type Props = { presentation: Presentation; onOpenSlide: (slideId: number) => void };

function Preview({ dataset }: { dataset: Dataset }) {
  return (
    <div className="data-preview scroll-thin">
      <table>
        <thead>
          <tr>
            {dataset.columns.map((column) => (
              <th key={column.key}>{column.label}</th>
            ))}
          </tr>
        </thead>
        <tbody>
          {dataset.preview.map((row, rowIndex) => (
            <tr key={rowIndex}>
              {row.map((cell, cellIndex) => (
                <td key={cellIndex} data-number={typeof cell === "number" || undefined}>
                  {typeof cell === "number" ? formatCount(cell) : (cell ?? "")}
                </td>
              ))}
            </tr>
          ))}
        </tbody>
      </table>
    </div>
  );
}

export function Data({ presentation, onOpenSlide }: Props) {
  const datasets = useDatasets(presentation.id);
  const actions = useDatasetActions(presentation.id);
  const limits = useLimits();
  const input = useRef<HTMLInputElement | null>(null);
  const replaceInput = useRef<HTMLInputElement | null>(null);
  const [replacing, setReplacing] = useState<number | null>(null);
  const [open, setOpen] = useState<number | null>(null);

  const attach = async (file: File) => {
    try {
      const upload = await uploadFile(file);
      await actions.attach.mutateAsync({ uploadId: upload.id, sheet: upload.suggested_sheet });
    } catch (error) {
      notify.error(`No se pudo agregar ${file.name}`, messageOf(error));
    }
  };
  const replace = async (file: File, datasetId: number) => {
    try {
      const upload = await uploadFile(file);
      const change = await actions.replace.mutateAsync({
        datasetId,
        uploadId: upload.id,
        sheet: upload.suggested_sheet,
      });
      notify.success(
        "Tabla reemplazada",
        change.recalculated === 0 ? undefined : `Se recalcularon ${change.recalculated} elementos.`,
      );
    } catch (error) {
      notify.error("No se pudo reemplazar", messageOf(error));
    }
  };

  const accept = limits.data?.datasets.extensions.map((entry) => `.${entry}`).join(",");
  return (
    <div className="side-section">
      <div className="side-head">
        <p className="side-lead">Tablas con las que se calculan las cifras y los gráficos.</p>
        <input
          ref={input}
          type="file"
          hidden
          accept={accept}
          onChange={(event) => {
            const file = event.target.files?.[0];
            if (file !== undefined) {
              void attach(file);
            }
            event.target.value = "";
          }}
        />
        <input
          ref={replaceInput}
          type="file"
          hidden
          accept={accept}
          onChange={(event) => {
            const file = event.target.files?.[0];
            if (file !== undefined && replacing !== null) {
              void replace(file, replacing);
            }
            event.target.value = "";
          }}
        />
        <Button size="sm" onClick={() => input.current?.click()} data-pending={actions.attach.isPending || undefined}>
          <Plus size={14} aria-hidden="true" />
          Agregar tabla
        </Button>
      </div>
      {datasets.isPending ? (
        <div className="source-list">
          <Skeleton height={150} radius={10} />
        </div>
      ) : datasets.isError ? (
        <Failure error={datasets.error} onRetry={() => datasets.refetch()} compact />
      ) : datasets.data.length === 0 ? (
        <Empty
          compact
          title="Sin tablas"
          text="Agrega un Excel o CSV y las cifras de las diapositivas se calcularán desde sus filas."
        />
      ) : (
        <ul className="source-list">
          {datasets.data.map((dataset) => (
            <li key={dataset.id} className="source dataset">
              <div className="source-head">
                <Table2 size={16} aria-hidden="true" />
                <span className="source-name">{dataset.name}</span>
                <button
                  type="button"
                  className="icon-button"
                  aria-label={`Reemplazar ${dataset.name}`}
                  onClick={() => {
                    setReplacing(dataset.id);
                    replaceInput.current?.click();
                  }}
                >
                  <Replace size={14} />
                </button>
                <button
                  type="button"
                  className="icon-button"
                  aria-label={`Quitar ${dataset.name}`}
                  onClick={() =>
                    actions.remove.mutate(dataset.id, {
                      onError: (error) => notify.error("No se pudo quitar", messageOf(error)),
                    })
                  }
                >
                  <Trash2 size={14} />
                </button>
              </div>
              <p className="source-meta">
                {formatCount(dataset.row_count)} filas · {dataset.columns.length} columnas
                {dataset.sheet === null ? "" : ` · hoja ${dataset.sheet}`}
              </p>
              <ul className="columns">
                {dataset.columns.map((column) => (
                  <li key={column.key}>
                    <span className="column-name">{column.label}</span>
                    <select
                      className="input column-type"
                      aria-label={`Tipo de ${column.label}`}
                      value={column.type}
                      onChange={(event) =>
                        actions.patch.mutate(
                          {
                            datasetId: dataset.id,
                            sheet: dataset.sheet,
                            types: dataset.columns.map((entry) => ({
                              key: entry.key,
                              type: entry.key === column.key ? (event.target.value as ColumnType) : entry.type,
                            })),
                          },
                          { onError: (error) => notify.error("No se pudo cambiar el tipo", messageOf(error)) },
                        )
                      }
                    >
                      {(Object.keys(typeLabels) as ColumnType[]).map((type) => (
                        <option key={type} value={type}>
                          {typeLabels[type]}
                        </option>
                      ))}
                    </select>
                    {column.empty_count > 0 ? <span className="column-empty">{column.empty_count} vacíos</span> : null}
                  </li>
                ))}
              </ul>
              <button
                type="button"
                className="link"
                aria-expanded={open === dataset.id}
                onClick={() => setOpen(open === dataset.id ? null : dataset.id)}
              >
                {open === dataset.id ? "Ocultar filas" : "Ver primeras filas"}
              </button>
              {open === dataset.id ? <Preview dataset={dataset} /> : null}
              {dataset.findings_status === "pending" ? (
                <p className="source-state">
                  <Loader2 size={13} className="spin" aria-hidden="true" />
                  Buscando hallazgos…
                </p>
              ) : dataset.findings.length === 0 ? null : (
                <div className="findings">
                  <span className="eyebrow">Hallazgos</span>
                  {dataset.findings.map((finding) => (
                    <div key={finding.id} className="finding">
                      <p>{finding.text.replaceAll("{{f1}}", finding.figure.text)}</p>
                      <Button
                        size="sm"
                        variant="ghost"
                        disabled={!presentation.can.edit}
                        onClick={() =>
                          actions.finding.mutate(
                            { datasetId: dataset.id, findingId: finding.id, revision: presentation.revision },
                            {
                              onSuccess: (change) => onOpenSlide(change.slide.id),
                              onError: (error) => notify.error("No se pudo agregar", messageOf(error)),
                            },
                          )
                        }
                      >
                        Agregar diapositiva
                      </Button>
                    </div>
                  ))}
                </div>
              )}
              {dataset.used_by.length === 0 ? null : (
                <div className="source-used">
                  <span className="eyebrow">Usada en</span>
                  {[...new Set(dataset.used_by.map((use) => use.slide_id))].map((slideId) => {
                    const slide = presentation.slides.find((entry) => entry.id === slideId);
                    return slide === undefined ? null : (
                      <button key={slideId} type="button" className="slide-chip" onClick={() => onOpenSlide(slideId)}>
                        {slide.position}
                      </button>
                    );
                  })}
                </div>
              )}
            </li>
          ))}
        </ul>
      )}
    </div>
  );
}
