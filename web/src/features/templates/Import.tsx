import { Upload } from "lucide-react";
import { useRef, useState } from "react";
import { Button } from "@/components/Button.tsx";
import { TextField } from "@/components/Field.tsx";
import { Modal } from "@/components/Modal.tsx";
import { notify } from "@/components/Toaster.tsx";
import { useImportTemplate } from "@/features/templates/templates.api.ts";
import { familyOptions } from "@/features/templates/templates.model.ts";
import { ApiError, messageOf } from "@/lib/errors.ts";
import { formatBytes } from "@/lib/format.ts";
import { limits } from "@/lib/limits.gen.ts";
import type { Family, Template, Upload as UploadType } from "@/lib/types.ts";
import { uploadFile } from "@/lib/upload.ts";

type Props = { open: boolean; onClose: () => void; onDone: (template: Template) => void };

export function Import({ open, onClose, onDone }: Props) {
  const input = useRef<HTMLInputElement | null>(null);
  const [upload, setUpload] = useState<UploadType | null>(null);
  const [busy, setBusy] = useState(false);
  const [name, setName] = useState("");
  const [family, setFamily] = useState<Family>("academic");
  const [error, setError] = useState<string | undefined>();
  const importer = useImportTemplate();

  const close = () => {
    setUpload(null);
    setName("");
    setError(undefined);
    onClose();
  };

  const pick = async (file: File) => {
    setBusy(true);
    try {
      const uploaded = await uploadFile(file);
      setUpload(uploaded);
      setName(file.name.replace(/\.pptx$/i, "").slice(0, limits.TemplateImport.name.maxLength));
    } catch (failure) {
      notify.error(`No se pudo subir ${file.name}`, messageOf(failure));
    } finally {
      setBusy(false);
    }
  };

  return (
    <Modal
      open={open}
      onOpenChange={(next) => !next && close()}
      title="Importar PowerPoint"
      description="Tomamos la paleta, las tipografías y el logo del archivo. Los diseños de las diapositivas siguen siendo los de Framenotes."
      size="md"
    >
      <div className="stack">
        <input
          ref={input}
          type="file"
          hidden
          accept=".pptx"
          onChange={(event) => {
            const file = event.target.files?.[0];
            if (file !== undefined) {
              void pick(file);
            }
            event.target.value = "";
          }}
        />
        <button
          type="button"
          className="dropzone"
          onClick={() => input.current?.click()}
          data-filled={upload !== null || undefined}
        >
          <Upload size={20} aria-hidden="true" />
          {upload === null ? (
            <span>{busy ? "Subiendo…" : "Elige un archivo .pptx"}</span>
          ) : (
            <span>
              {upload.name} · {formatBytes(upload.byte_size)}
            </span>
          )}
        </button>
        {upload === null ? null : (
          <form
            className="stack"
            onSubmit={(event) => {
              event.preventDefault();
              importer.mutate(
                { upload_id: upload.id, name: name.trim(), family },
                {
                  onSuccess: (template) => {
                    close();
                    onDone(template);
                  },
                  onError: (failure) =>
                    failure instanceof ApiError && failure.field === "name"
                      ? setError(failure.message)
                      : notify.error("No se pudo importar", messageOf(failure)),
                },
              );
            }}
          >
            <TextField
              label="Nombre de la plantilla"
              value={name}
              maxLength={limits.TemplateImport.name.maxLength}
              error={error}
              onChange={(event) => setName(event.target.value)}
            />
            <fieldset className="family">
              <legend className="field-label">¿Con qué composición se parece más?</legend>
              <div className="family-options">
                {familyOptions.map((option) => (
                  <label key={option.id} className="family-option" data-selected={family === option.id || undefined}>
                    <input
                      type="radio"
                      name="family"
                      value={option.id}
                      checked={family === option.id}
                      onChange={() => setFamily(option.id)}
                    />
                    <span className="family-label">{option.label}</span>
                    <span className="family-hint">{option.hint}</span>
                  </label>
                ))}
              </div>
            </fieldset>
            <div className="modal-actions">
              <Button type="button" variant="ghost" onClick={close}>
                Cancelar
              </Button>
              <Button
                type="submit"
                variant="primary"
                disabled={name.trim() === ""}
                data-pending={importer.isPending || undefined}
              >
                Importar
              </Button>
            </div>
          </form>
        )}
      </div>
    </Modal>
  );
}
