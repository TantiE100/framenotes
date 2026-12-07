import { Popover, PopoverContent, PopoverTrigger } from "@ui-sdk/react/popover";
import { LayoutTemplate } from "lucide-react";
import { Picker } from "@/features/templates/Picker.tsx";
import { useTemplates } from "@/features/templates/templates.api.ts";
import type { Presentation } from "@/lib/types.ts";

type Props = { presentation: Presentation; disabled: boolean; onPick: (templateId: number) => void };

export function Templates({ presentation, disabled, onPick }: Props) {
  const templates = useTemplates();
  return (
    <Popover>
      <PopoverTrigger className="button" data-variant="secondary" data-size="md" disabled={disabled}>
        <LayoutTemplate size={16} aria-hidden="true" />
        <span className="bar-label">{presentation.template?.name ?? "Plantilla"}</span>
      </PopoverTrigger>
      <PopoverContent align="end" className="template-pop">
        <h2 className="pop-title">Cambiar plantilla</h2>
        <p className="pop-text">El contenido se conserva; cambian colores, tipografías y composición.</p>
        {templates.data === undefined ? null : (
          <Picker
            templates={templates.data}
            value={presentation.template?.id ?? null}
            onChange={onPick}
            label="Plantilla"
          />
        )}
      </PopoverContent>
    </Popover>
  );
}
