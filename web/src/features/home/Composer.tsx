import { ArrowUp, FileText, Image as ImageIcon, Loader2, Paperclip, Table2, X } from "lucide-react";
import { type DragEvent, useRef, useState } from "react";
import { useNavigate } from "react-router";
import { Button } from "@/components/Button.tsx";
import { notify } from "@/components/Toaster.tsx";
import { useCreatePresentation } from "@/features/home/home.api.ts";
import {
  type Attachment,
  canSubmit,
  checkFile,
  examplePrompts,
  extensionOf,
  promptMax,
  uploadRefs,
} from "@/features/home/home.model.ts";
import { Picker } from "@/features/templates/Picker.tsx";
import { useTemplates } from "@/features/templates/templates.api.ts";
import { messageOf } from "@/lib/errors.ts";
import { formatBytes } from "@/lib/format.ts";
import { useLimits } from "@/lib/limits.ts";
import { uploadFile } from "@/lib/upload.ts";

function iconFor(name: string) {
  const extension = extensionOf(name);
  if (["xlsx", "csv", "tsv"].includes(extension)) {
    return Table2;
  }
  if (["png", "jpg", "jpeg", "webp"].includes(extension)) {
    return ImageIcon;
  }
  return FileText;
}

export function Composer({ favoriteId }: { favoriteId: number | null }) {
  const navigate = useNavigate();
  const limits = useLimits();
  const templates = useTemplates();
  const create = useCreatePresentation();
  const [prompt, setPrompt] = useState("");
  const [attachments, setAttachments] = useState<Attachment[]>([]);
  const [chosen, setChosen] = useState<number | null>(null);
  const [dragging, setDragging] = useState(false);
  const input = useRef<HTMLInputElement | null>(null);
  const counter = useRef(0);
  const templateId = chosen ?? favoriteId ?? templates.data?.[0]?.id ?? null;

  const attach = (files: File[]) => {
    if (limits.data === undefined) {
      return;
    }
    let current = attachments;
    for (const file of files) {
      const problem = checkFile(file, current, limits.data);
      counter.current += 1;
      const key = `${file.name}-${counter.current}`;
      if (problem !== null) {
        notify.error(`No se adjuntó ${file.name}`, problem);
        continue;
      }
      const entry: Attachment = {
        key,
        name: file.name,
        size: file.size,
        status: "uploading",
        upload: null,
        error: null,
      };
      current = [...current, entry];
      setAttachments((list) => [...list, entry]);
      uploadFile(file).then(
        (upload) =>
          setAttachments((list) => list.map((item) => (item.key === key ? { ...item, status: "done", upload } : item))),
        (error) => {
          notify.error(`No se pudo subir ${file.name}`, messageOf(error));
          setAttachments((list) => list.filter((item) => item.key !== key));
        },
      );
    }
  };

  const submit = () => {
    if (templateId === null || !canSubmit(prompt, attachments, create.isPending)) {
      return;
    }
    create.mutate(
      { prompt: prompt.trim(), template_id: templateId, uploads: uploadRefs(attachments) },
      {
        onSuccess: (presentation) => navigate(`/p/${presentation.id}`),
        onError: (error) => notify.error("No se pudo crear la presentación", messageOf(error)),
      },
    );
  };

  const onDrop = (event: DragEvent) => {
    event.preventDefault();
    setDragging(false);
    attach([...event.dataTransfer.files]);
  };

  return (
    <section
      className="composer"
      data-dragging={dragging || undefined}
      aria-label="Nueva presentación"
      onDragOver={(event) => {
        event.preventDefault();
        setDragging(true);
      }}
      onDragLeave={() => setDragging(false)}
      onDrop={onDrop}
    >
      <div className="composer-top">
        <h1 className="composer-question">¿Qué presentación necesitas?</h1>
        <p className="composer-lead">
          Cuéntalo como se lo dirías a un colega. Adjunta documentos, tablas o imágenes si los tienes.
        </p>
      </div>
      <div className="composer-box">
        <label htmlFor="prompt" className="sr-only">
          Describe tu presentación
        </label>
        <textarea
          id="prompt"
          className="composer-text"
          rows={3}
          maxLength={promptMax}
          placeholder="Ej.: Resultados de ventas del año para el directorio, unas 10 diapositivas"
          value={prompt}
          onChange={(event) => setPrompt(event.target.value)}
          onKeyDown={(event) => {
            if (event.key === "Enter" && (event.metaKey || event.ctrlKey)) {
              submit();
            }
          }}
        />
        {attachments.length === 0 ? null : (
          <ul className="attachments" aria-label="Archivos adjuntos">
            {attachments.map((item) => {
              const Icon = iconFor(item.name);
              return (
                <li key={item.key} className="attachment" data-status={item.status}>
                  {item.status === "uploading" ? (
                    <Loader2 size={16} className="spin" aria-hidden="true" />
                  ) : (
                    <Icon size={16} aria-hidden="true" />
                  )}
                  <span className="attachment-name">{item.name}</span>
                  <span className="attachment-size">{formatBytes(item.size)}</span>
                  <button
                    type="button"
                    className="attachment-remove"
                    aria-label={`Quitar ${item.name}`}
                    onClick={() => setAttachments((list) => list.filter((entry) => entry.key !== item.key))}
                  >
                    <X size={14} />
                  </button>
                </li>
              );
            })}
          </ul>
        )}
        <div className="composer-bar">
          <input
            ref={input}
            type="file"
            multiple
            hidden
            accept={
              limits.data === undefined
                ? undefined
                : [
                    ...limits.data.sources.extensions,
                    ...limits.data.datasets.extensions,
                    ...limits.data.images.extensions,
                  ]
                    .map((entry) => `.${entry}`)
                    .join(",")
            }
            onChange={(event) => {
              attach([...(event.target.files ?? [])]);
              event.target.value = "";
            }}
          />
          <Button variant="ghost" onClick={() => input.current?.click()}>
            <Paperclip size={16} aria-hidden="true" />
            Adjuntar archivos
          </Button>
          <span className="composer-hint">PDF, DOCX, XLSX, CSV o imágenes. También puedes soltarlos aquí.</span>
          <Button
            variant="primary"
            onClick={submit}
            disabled={!canSubmit(prompt, attachments, create.isPending) || templateId === null}
            data-pending={create.isPending || undefined}
          >
            Crear presentación
            <ArrowUp size={16} aria-hidden="true" />
          </Button>
        </div>
      </div>
      <div className="composer-examples">
        {examplePrompts.map((example) => (
          <button key={example} type="button" className="chip" onClick={() => setPrompt(example)}>
            {example}
          </button>
        ))}
      </div>
      <div className="composer-templates">
        <h2 className="section-title">Estilo visual</h2>
        {templates.data === undefined ? null : (
          <Picker templates={templates.data} value={templateId} onChange={setChosen} label="Plantilla" />
        )}
      </div>
    </section>
  );
}
