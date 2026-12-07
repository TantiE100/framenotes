import { Check } from "lucide-react";
import { Preview } from "@/features/templates/Preview.tsx";
import type { Template } from "@/lib/types.ts";

type Props = { templates: Template[]; value: number | null; onChange: (id: number) => void; label: string };

export function Picker({ templates, value, onChange, label }: Props) {
  return (
    <div className="picker" role="radiogroup" aria-label={label}>
      {templates.map((template) => {
        const selected = template.id === value;
        return (
          <button
            key={template.id}
            type="button"
            role="radio"
            aria-checked={selected}
            className="picker-item"
            data-selected={selected || undefined}
            onClick={() => onChange(template.id)}
          >
            <Preview theme={template.theme} layout="cover" />
            <span className="picker-name">
              {template.name}
              {selected ? <Check size={14} aria-hidden="true" /> : null}
            </span>
          </button>
        );
      })}
    </div>
  );
}
