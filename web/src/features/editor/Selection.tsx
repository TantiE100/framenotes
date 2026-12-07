import { Copy, MessageSquareText, Trash2 } from "lucide-react";
import { Button } from "@/components/Button.tsx";
import { chartLabels, elementLabel, layoutLabels } from "@/features/editor/editor.model.ts";
import { limits } from "@/lib/limits.gen.ts";
import type { ChartElement, ChartType, Element, Layout, Slide } from "@/lib/types.ts";

type Props = {
  slide: Slide;
  element: Element | null;
  disabled: boolean;
  onLayout: (layout: Layout) => void;
  onDuplicate: () => void;
  onDelete: () => void;
  onRemoveElement: (id: string) => void;
  onChart: (element: ChartElement, change: { chartType?: ChartType; unit?: string | null }) => void;
  onAsk: () => void;
};

const chartOrder: ChartType[] = ["bar", "bar_horizontal", "line", "area", "pie", "scatter"];

export function Selection({
  slide,
  element,
  disabled,
  onLayout,
  onDuplicate,
  onDelete,
  onRemoveElement,
  onChart,
  onAsk,
}: Props) {
  return (
    <div className="selbar" role="toolbar" aria-label="Opciones de la diapositiva">
      <div className="selbar-group">
        <span className="selbar-label">Diapositiva {slide.position}</span>
        <select
          className="input selbar-select"
          aria-label="Diseño de la diapositiva"
          value={slide.layout}
          disabled={disabled}
          onChange={(event) => onLayout(event.target.value as Layout)}
        >
          {(Object.keys(layoutLabels) as Layout[]).map((layout) => (
            <option key={layout} value={layout}>
              {layoutLabels[layout]}
            </option>
          ))}
        </select>
        <Button size="icon" variant="ghost" aria-label="Duplicar diapositiva" disabled={disabled} onClick={onDuplicate}>
          <Copy size={16} />
        </Button>
        <Button size="icon" variant="ghost" aria-label="Eliminar diapositiva" disabled={disabled} onClick={onDelete}>
          <Trash2 size={16} />
        </Button>
      </div>
      <div className="selbar-group selbar-element" data-empty={element === null || undefined}>
        {element === null ? (
          <span className="selbar-hint">Haz clic en un elemento para editarlo o pedirle un cambio al agente.</span>
        ) : (
          <>
            <span className="selbar-label selbar-chip">{elementLabel(element)}</span>
            {element.type === "chart" ? (
              <>
                <select
                  className="input selbar-select"
                  aria-label="Tipo de gráfico"
                  value={element.chart_type}
                  disabled={disabled || element.query === null}
                  onChange={(event) => onChart(element, { chartType: event.target.value as ChartType })}
                >
                  {chartOrder.map((type) => (
                    <option key={type} value={type}>
                      {chartLabels[type]}
                    </option>
                  ))}
                </select>
                <input
                  key={`${element.id}-${element.unit ?? ""}`}
                  className="input selbar-unit"
                  aria-label="Unidad"
                  placeholder="Unidad"
                  maxLength={limits.SetChartEdit.unit.maxLength}
                  defaultValue={element.unit ?? ""}
                  disabled={disabled || element.query === null}
                  onBlur={(event) => {
                    const value = event.target.value.trim();
                    if (value !== (element.unit ?? "")) {
                      onChart(element, { unit: value === "" ? null : value });
                    }
                  }}
                />
              </>
            ) : null}
            <Button size="sm" variant="ghost" onClick={onAsk}>
              <MessageSquareText size={16} aria-hidden="true" />
              Pedir al agente
            </Button>
            {element.type === "title" || element.type === "icon" ? null : (
              <Button
                size="icon"
                variant="ghost"
                aria-label={`Quitar ${elementLabel(element).toLowerCase()}`}
                disabled={disabled}
                onClick={() => onRemoveElement(element.id)}
              >
                <Trash2 size={16} />
              </Button>
            )}
          </>
        )}
      </div>
    </div>
  );
}
