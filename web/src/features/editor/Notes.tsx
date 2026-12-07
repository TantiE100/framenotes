import { ChevronDown, StickyNote } from "lucide-react";
import { useState } from "react";
import { limits } from "@/lib/limits.gen.ts";

type Props = { notes: string; disabled: boolean; onSave: (notes: string) => void };

export function Notes({ notes, disabled, onSave }: Props) {
  const [open, setOpen] = useState(false);
  const [draft, setDraft] = useState(notes);
  return (
    <section className="notes" data-open={open || undefined}>
      <button type="button" className="notes-toggle" aria-expanded={open} onClick={() => setOpen((value) => !value)}>
        <StickyNote size={16} aria-hidden="true" />
        Notas del orador
        {notes === "" ? (
          <span className="notes-empty">Vacías</span>
        ) : (
          <span className="notes-count">{notes.length} caracteres</span>
        )}
        <ChevronDown size={16} className="notes-chevron" aria-hidden="true" />
      </button>
      {open ? (
        <div className="notes-body">
          <label className="sr-only" htmlFor="notes-text">
            Notas de la diapositiva
          </label>
          <textarea
            id="notes-text"
            className="input notes-text"
            rows={5}
            disabled={disabled}
            maxLength={limits.SetNotesEdit.notes.maxLength}
            placeholder="Lo que dirás en esta diapositiva. Solo tú lo ves y sale al exportar."
            value={draft}
            onChange={(event) => setDraft(event.target.value)}
            onBlur={() => draft !== notes && onSave(draft)}
          />
        </div>
      ) : null}
    </section>
  );
}
