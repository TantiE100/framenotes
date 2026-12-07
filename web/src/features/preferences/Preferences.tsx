import { Bot, Pencil, Plus, Trash2 } from "lucide-react";
import { useState } from "react";
import { Button } from "@/components/Button.tsx";
import { Confirm } from "@/components/Confirm.tsx";
import { Modal } from "@/components/Modal.tsx";
import { Skeleton } from "@/components/Skeleton.tsx";
import { Empty, Failure } from "@/components/States.tsx";
import { notify } from "@/components/Toaster.tsx";
import {
  useCreatePreference,
  useDeletePreference,
  usePreferences,
  useUpdatePreference,
} from "@/features/preferences/preferences.api.ts";
import { categories, groupPreferences, validateText } from "@/features/preferences/preferences.model.ts";
import { ApiError, messageOf } from "@/lib/errors.ts";
import { formatDate } from "@/lib/format.ts";
import { limits } from "@/lib/limits.gen.ts";
import type { Preference, PreferenceCategory } from "@/lib/types.ts";

type Draft = { id: number | null; category: PreferenceCategory; text: string };

export function Preferences() {
  const preferences = usePreferences();
  const create = useCreatePreference();
  const update = useUpdatePreference();
  const remove = useDeletePreference();
  const [draft, setDraft] = useState<Draft | null>(null);
  const [error, setError] = useState<string | undefined>();
  const [deleting, setDeleting] = useState<Preference | null>(null);
  const items = preferences.data ?? [];

  const save = () => {
    if (draft === null) {
      return;
    }
    const problem = validateText(draft.text);
    if (problem !== null) {
      setError(problem);
      return;
    }
    const body = { category: draft.category, text: draft.text.trim() };
    const options = {
      onSuccess: () => setDraft(null),
      onError: (failure: unknown) =>
        failure instanceof ApiError && failure.field === "text"
          ? setError(failure.message)
          : notify.error("No se pudo guardar", messageOf(failure)),
    };
    if (draft.id === null) {
      create.mutate(body, options);
    } else {
      update.mutate({ ...body, id: draft.id }, options);
    }
  };

  return (
    <div className="page">
      <header className="page-head">
        <div>
          <h1 className="page-title">Preferencias</h1>
          <p className="page-lead">
            Reglas que el agente aplica en todas tus presentaciones. Las sugiere cuando notas un patrón, o las escribes
            tú.
          </p>
        </div>
        <div className="page-actions">
          <Button
            variant="primary"
            onClick={() => {
              setDraft({ id: null, category: "content", text: "" });
              setError(undefined);
            }}
          >
            <Plus size={16} aria-hidden="true" />
            Nueva preferencia
          </Button>
        </div>
      </header>
      {preferences.isPending ? (
        <div className="pref-grid">
          {Array.from({ length: 4 }, (_, position) => (
            <Skeleton key={position} height={150} radius={12} />
          ))}
        </div>
      ) : preferences.isError ? (
        <Failure
          error={preferences.error}
          onRetry={() => preferences.refetch()}
          title="No pudimos cargar tus preferencias"
        />
      ) : items.length === 0 ? (
        <Empty
          title="Aún no tienes preferencias"
          text="Cuando el agente note que repites un ajuste, te ofrecerá recordarlo. También puedes escribir la primera."
          action={
            <Button
              variant="primary"
              onClick={() => {
                setDraft({ id: null, category: "language_tone", text: "" });
                setError(undefined);
              }}
            >
              Escribir una preferencia
            </Button>
          }
        />
      ) : (
        <div className="pref-grid">
          {groupPreferences(items).map(({ category, items: group }) => (
            <section key={category.id} className="pref-card" aria-label={category.label}>
              <header>
                <h2 className="pref-title">{category.label}</h2>
                <p className="pref-hint">{category.hint}</p>
              </header>
              {group.length === 0 ? (
                <p className="pref-none">Sin reglas en esta categoría.</p>
              ) : (
                <ul className="pref-list">
                  {group.map((item) => (
                    <li key={item.id} className="pref">
                      <p className="pref-text">{item.text}</p>
                      <p className="pref-meta">
                        {item.origin === "offer" ? (
                          <Bot size={12} aria-hidden="true" />
                        ) : (
                          <Pencil size={12} aria-hidden="true" />
                        )}
                        {item.origin === "offer"
                          ? `Sugerida en «${item.presentation?.title ?? "una presentación"}»`
                          : "Escrita por ti"}{" "}
                        · {formatDate(item.created_at)}
                      </p>
                      <div className="pref-tools">
                        <button
                          type="button"
                          className="icon-button"
                          aria-label="Editar preferencia"
                          onClick={() => {
                            setDraft({ id: item.id, category: item.category, text: item.text });
                            setError(undefined);
                          }}
                        >
                          <Pencil size={14} />
                        </button>
                        <button
                          type="button"
                          className="icon-button"
                          aria-label="Eliminar preferencia"
                          onClick={() => setDeleting(item)}
                        >
                          <Trash2 size={14} />
                        </button>
                      </div>
                    </li>
                  ))}
                </ul>
              )}
            </section>
          ))}
        </div>
      )}
      <Modal
        open={draft !== null}
        onOpenChange={(open) => !open && setDraft(null)}
        title={draft?.id === null ? "Nueva preferencia" : "Editar preferencia"}
        size="md"
      >
        {draft === null ? null : (
          <form
            className="stack"
            onSubmit={(event) => {
              event.preventDefault();
              save();
            }}
          >
            <label className="field">
              <span className="field-label">Categoría</span>
              <select
                className="input"
                value={draft.category}
                onChange={(event) => setDraft({ ...draft, category: event.target.value as PreferenceCategory })}
              >
                {categories.map((category) => (
                  <option key={category.id} value={category.id}>
                    {category.label}
                  </option>
                ))}
              </select>
            </label>
            <label className="field">
              <span className="field-label">Regla</span>
              <textarea
                className="input"
                rows={4}
                maxLength={limits.PreferenceInput.text.maxLength}
                value={draft.text}
                placeholder="Ej.: Máximo cuatro viñetas por diapositiva."
                onChange={(event) => {
                  setDraft({ ...draft, text: event.target.value });
                  setError(undefined);
                }}
              />
              <span className="field-hint">
                {draft.text.trim().length} / {limits.PreferenceInput.text.maxLength}
              </span>
              {error === undefined ? null : (
                <span className="field-error" role="alert">
                  {error}
                </span>
              )}
            </label>
            <div className="modal-actions">
              <Button type="button" variant="ghost" onClick={() => setDraft(null)}>
                Cancelar
              </Button>
              <Button type="submit" variant="primary" data-pending={create.isPending || update.isPending || undefined}>
                Guardar
              </Button>
            </div>
          </form>
        )}
      </Modal>
      <Confirm
        open={deleting !== null}
        title="¿Eliminar esta preferencia?"
        description="El agente dejará de aplicarla en tus próximas presentaciones."
        action="Eliminar"
        onCancel={() => setDeleting(null)}
        onConfirm={() =>
          deleting !== null &&
          remove.mutate(deleting.id, { onError: (failure) => notify.error("No se pudo eliminar", messageOf(failure)) })
        }
      />
    </div>
  );
}
