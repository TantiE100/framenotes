import { Menu, MenuContent, MenuItem, MenuTrigger } from "@ui-sdk/react/menu";
import { Ellipsis, Pencil, Star, Trash2, Upload } from "lucide-react";
import { useState } from "react";
import { Button } from "@/components/Button.tsx";
import { Confirm } from "@/components/Confirm.tsx";
import { TextField } from "@/components/Field.tsx";
import { Modal } from "@/components/Modal.tsx";
import { Skeleton } from "@/components/Skeleton.tsx";
import { Failure } from "@/components/States.tsx";
import { notify } from "@/components/Toaster.tsx";
import { useMe } from "@/features/auth/auth.api.ts";
import { Detail } from "@/features/templates/Detail.tsx";
import { Import } from "@/features/templates/Import.tsx";
import { Preview } from "@/features/templates/Preview.tsx";
import {
  useDeleteTemplate,
  useFavoriteTemplate,
  useRenameTemplate,
  useTemplates,
} from "@/features/templates/templates.api.ts";
import { ApiError, messageOf } from "@/lib/errors.ts";
import { limits } from "@/lib/limits.gen.ts";
import type { Template } from "@/lib/types.ts";

function Gallery({
  title,
  items,
  favoriteId,
  onOpen,
  onFavorite,
  onRename,
  onDelete,
}: {
  title: string;
  items: Template[];
  favoriteId: number | null;
  onOpen: (template: Template) => void;
  onFavorite: (template: Template) => void;
  onRename: (template: Template) => void;
  onDelete: (template: Template) => void;
}) {
  return (
    <section className="recent" aria-label={title}>
      <h2 className="section-title">
        {title}
        <span className="section-count">{items.length}</span>
      </h2>
      <div className="grid template-grid">
        {items.map((template) => (
          <article key={template.id} className="card">
            <button
              type="button"
              className="card-link card-button"
              onClick={() => onOpen(template)}
              aria-label={`Ver ${template.name}`}
            >
              <div className="card-cover">
                <Preview theme={template.theme} layout="cover" />
              </div>
              <h3 className="card-title">{template.name}</h3>
              <p className="card-meta">
                {template.origin === "builtin"
                  ? "Incluida"
                  : template.origin === "pptx"
                    ? "Importada de PowerPoint"
                    : "Creada de una presentación"}
              </p>
            </button>
            <div className="card-tools">
              <button
                type="button"
                className="icon-button"
                data-active={favoriteId === template.id || undefined}
                aria-pressed={favoriteId === template.id}
                aria-label={
                  favoriteId === template.id
                    ? `${template.name} es tu plantilla favorita`
                    : `Usar ${template.name} como favorita`
                }
                onClick={() => onFavorite(template)}
              >
                <Star size={16} fill={favoriteId === template.id ? "currentColor" : "none"} />
              </button>
              {template.own ? (
                <Menu onAction={(value) => (value === "rename" ? onRename(template) : onDelete(template))}>
                  <MenuTrigger className="icon-button" aria-label={`Más acciones de ${template.name}`}>
                    <Ellipsis size={16} />
                  </MenuTrigger>
                  <MenuContent align="end">
                    <MenuItem value="rename">
                      <Pencil size={16} aria-hidden="true" />
                      Renombrar
                    </MenuItem>
                    <MenuItem value="delete" destructive>
                      <Trash2 size={16} aria-hidden="true" />
                      Eliminar
                    </MenuItem>
                  </MenuContent>
                </Menu>
              ) : null}
            </div>
          </article>
        ))}
      </div>
    </section>
  );
}

export function Templates() {
  const templates = useTemplates();
  const me = useMe();
  const favorite = useFavoriteTemplate();
  const rename = useRenameTemplate();
  const remove = useDeleteTemplate();
  const [importing, setImporting] = useState(false);
  const [detail, setDetail] = useState<Template | null>(null);
  const [renaming, setRenaming] = useState<Template | null>(null);
  const [name, setName] = useState("");
  const [renameError, setRenameError] = useState<string | undefined>();
  const [deleting, setDeleting] = useState<Template | null>(null);
  const favoriteId = me.data?.favorite_template_id ?? null;
  const builtin = templates.data?.filter((template) => !template.own) ?? [];
  const own = templates.data?.filter((template) => template.own) ?? [];

  const gallery = (title: string, items: Template[]) => (
    <Gallery
      title={title}
      items={items}
      favoriteId={favoriteId}
      onOpen={setDetail}
      onFavorite={(template) =>
        favorite.mutate(template.id === favoriteId ? null : template.id, {
          onError: (error) => notify.error("No se pudo guardar", messageOf(error)),
        })
      }
      onRename={(template) => {
        setRenaming(template);
        setName(template.name);
        setRenameError(undefined);
      }}
      onDelete={setDeleting}
    />
  );

  return (
    <div className="page">
      <header className="page-head">
        <div>
          <h1 className="page-title">Plantillas</h1>
          <p className="page-lead">
            Elige el aspecto de tus presentaciones o importa el de tu institución desde un PowerPoint.
          </p>
        </div>
        <div className="page-actions">
          <Button variant="primary" onClick={() => setImporting(true)}>
            <Upload size={16} aria-hidden="true" />
            Importar PowerPoint
          </Button>
        </div>
      </header>
      {templates.isPending ? (
        <div className="grid">
          {Array.from({ length: 5 }, (_, position) => (
            <div key={position} className="card">
              <Skeleton height="auto" radius={6} className="card-skeleton" />
              <Skeleton width="60%" height={16} />
            </div>
          ))}
        </div>
      ) : templates.isError ? (
        <Failure error={templates.error} onRetry={() => templates.refetch()} title="No pudimos cargar las plantillas" />
      ) : (
        <>
          {own.length === 0 ? null : gallery("Tus plantillas", own)}
          {gallery("Incluidas", builtin)}
          {own.length > 0 ? null : (
            <p className="template-hint">
              ¿Tu institución tiene una plantilla en PowerPoint? Impórtala y se usará con el mismo cuidado que las
              incluidas.
            </p>
          )}
        </>
      )}
      <Import open={importing} onClose={() => setImporting(false)} onDone={setDetail} />
      <Detail template={detail} onClose={() => setDetail(null)} />
      <Modal
        open={renaming !== null}
        onOpenChange={(open) => !open && setRenaming(null)}
        title="Renombrar plantilla"
        size="sm"
      >
        <form
          className="stack"
          onSubmit={(event) => {
            event.preventDefault();
            if (renaming === null) {
              return;
            }
            rename.mutate(
              { id: renaming.id, name: name.trim() },
              {
                onSuccess: () => setRenaming(null),
                onError: (error) =>
                  error instanceof ApiError && error.field === "name"
                    ? setRenameError(error.message)
                    : notify.error("No se pudo renombrar", messageOf(error)),
              },
            );
          }}
        >
          <TextField
            label="Nombre"
            value={name}
            maxLength={limits.TemplatePatch.name.maxLength}
            error={renameError}
            onChange={(event) => setName(event.target.value)}
          />
          <div className="modal-actions">
            <Button type="button" variant="ghost" onClick={() => setRenaming(null)}>
              Cancelar
            </Button>
            <Button
              type="submit"
              variant="primary"
              disabled={name.trim() === ""}
              data-pending={rename.isPending || undefined}
            >
              Guardar
            </Button>
          </div>
        </form>
      </Modal>
      <Confirm
        open={deleting !== null}
        title={`¿Eliminar «${deleting?.name ?? ""}»?`}
        description="Las presentaciones que la usan conservan su aspecto."
        action="Eliminar"
        onCancel={() => setDeleting(null)}
        onConfirm={() =>
          deleting !== null &&
          remove.mutate(deleting.id, { onError: (error) => notify.error("No se pudo eliminar", messageOf(error)) })
        }
      />
    </div>
  );
}
