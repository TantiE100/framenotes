import { confirm } from "@ui-sdk/react/alert-dialog";
import { Menu, MenuContent, MenuItem, MenuTrigger } from "@ui-sdk/react/menu";
import { Popover, PopoverContent, PopoverTrigger } from "@ui-sdk/react/popover";
import { Switch, SwitchThumb } from "@ui-sdk/react/switch";
import { Copy, Ellipsis, Link2, Pencil, RotateCw, Trash2 } from "lucide-react";
import { type FormEvent, useEffect, useRef, useState } from "react";
import { useNavigate } from "react-router";
import { Button } from "@/components/Button.tsx";
import { notify } from "@/components/Toaster.tsx";
import { useDeleteMeeting, useRenameMeeting, useRetry, useShare } from "@/features/meeting/meeting.api.ts";
import { ApiError, messageOf } from "@/lib/errors.ts";
import { limits } from "@/lib/limits.gen.ts";
import type { Meeting } from "@/lib/types.ts";

const titleLimit = limits.MeetingInput.title;

export function EditableTitle({ meeting }: { meeting: Meeting }) {
  const rename = useRenameMeeting(meeting.id);
  const [editing, setEditing] = useState(false);
  const [value, setValue] = useState(meeting.title);
  const [error, setError] = useState<string | undefined>();
  const input = useRef<HTMLInputElement>(null);
  const cancelled = useRef(false);

  useEffect(() => {
    if (editing) {
      input.current?.focus();
      input.current?.select();
    }
  }, [editing]);

  const close = () => {
    setEditing(false);
    setError(undefined);
  };

  const save = (event?: FormEvent) => {
    event?.preventDefault();
    const title = value.trim();
    if (title.length < titleLimit.minLength) {
      setError("El título no puede quedar vacío.");
      return;
    }
    if (title.length > titleLimit.maxLength) {
      setError(`El título puede tener hasta ${titleLimit.maxLength} caracteres.`);
      return;
    }
    if (title === meeting.title) {
      close();
      return;
    }
    rename.mutate(title, {
      onSuccess: close,
      onError: (cause) => {
        if (cause instanceof ApiError && cause.field === "title") {
          setError(cause.message);
        } else {
          notify.error("No pudimos cambiar el título", messageOf(cause));
        }
      },
    });
  };

  if (!editing) {
    return (
      <h1 className="watch-title">
        <button
          type="button"
          className="title-button"
          aria-label={`${meeting.title}. Cambiar el título`}
          onClick={() => {
            setValue(meeting.title);
            setEditing(true);
          }}
        >
          <span>{meeting.title}</span>
          <Pencil size={16} aria-hidden="true" />
        </button>
      </h1>
    );
  }
  return (
    <form className="title-form" onSubmit={save} noValidate>
      <input
        ref={input}
        className="title-input"
        value={value}
        aria-label="Título de la reunión"
        aria-invalid={error !== undefined || undefined}
        maxLength={titleLimit.maxLength}
        onChange={(event) => {
          setValue(event.target.value);
          setError(undefined);
        }}
        onBlur={() => {
          if (cancelled.current) {
            cancelled.current = false;
            return;
          }
          save();
        }}
        onKeyDown={(event) => {
          if (event.key === "Escape") {
            event.preventDefault();
            cancelled.current = true;
            close();
          }
        }}
      />
      {error === undefined ? null : (
        <p className="field-error" role="alert">
          {error}
        </p>
      )}
    </form>
  );
}

function SharePopover({ meeting }: { meeting: Meeting }) {
  const share = useShare(meeting.id);
  const token = meeting.share_token;
  const link = token === null ? "" : `${window.location.origin}/s/${token}`;
  return (
    <Popover>
      <PopoverTrigger className="button" data-variant="secondary" data-size="md">
        <Link2 size={16} aria-hidden="true" />
        Compartir
        {token === null ? null : <span className="share-dot" role="img" aria-label="Enlace activo" />}
      </PopoverTrigger>
      <PopoverContent side="bottom" align="end" sideOffset={8} className="share-popover">
        <div className="share-row">
          <div>
            <p className="share-title">Enlace de lectura</p>
            <p className="share-text">Quien tenga el enlace puede ver la reunión, sin editar ni preguntar.</p>
          </div>
          <Switch
            className="switch"
            checked={token !== null}
            disabled={share.isPending}
            aria-label="Activar el enlace de lectura"
            onCheckedChange={(next) =>
              share.mutate(next === true, {
                onError: (cause) => notify.error("No pudimos cambiar el enlace", messageOf(cause)),
              })
            }
          >
            <SwitchThumb className="switch-thumb" />
          </Switch>
        </div>
        {token === null ? null : (
          <div className="share-link">
            <input readOnly value={link} aria-label="Enlace" onFocus={(event) => event.currentTarget.select()} />
            <Button
              size="sm"
              variant="secondary"
              onClick={async () => {
                await navigator.clipboard.writeText(link);
                notify.success("Enlace copiado");
              }}
            >
              <Copy size={14} aria-hidden="true" />
              Copiar
            </Button>
          </div>
        )}
      </PopoverContent>
    </Popover>
  );
}

export function MeetingActions({ meeting }: { meeting: Meeting }) {
  const navigate = useNavigate();
  const remove = useDeleteMeeting(meeting.id);
  const retry = useRetry(meeting.id);
  return (
    <div className="meeting-actions">
      <SharePopover meeting={meeting} />
      <Menu
        onAction={async (value) => {
          if (value === "retry") {
            retry.mutate(undefined, {
              onSuccess: () => notify.info("Reintentando el procesamiento"),
              onError: (cause) => notify.error("No pudimos reintentar", messageOf(cause)),
            });
            return;
          }
          const sure = await confirm({
            title: "¿Borrar la reunión?",
            description: "Se borran el video, la transcripción, las notas y los clips. No se puede deshacer.",
            confirmLabel: "Borrar",
            cancelLabel: "Cancelar",
          });
          if (sure) {
            remove.mutate(undefined, {
              onSuccess: () => {
                notify.success("Reunión borrada");
                navigate("/", { replace: true });
              },
              onError: (cause) => notify.error("No pudimos borrar la reunión", messageOf(cause)),
            });
          }
        }}
      >
        <MenuTrigger className="button" data-variant="secondary" data-size="icon" aria-label="Más acciones">
          <Ellipsis size={18} />
        </MenuTrigger>
        <MenuContent side="bottom" align="end" sideOffset={8}>
          {meeting.can.retry ? (
            <MenuItem value="retry">
              <RotateCw size={16} aria-hidden="true" />
              Reintentar el procesamiento
            </MenuItem>
          ) : null}
          <MenuItem value="delete">
            <Trash2 size={16} aria-hidden="true" />
            Borrar la reunión
          </MenuItem>
        </MenuContent>
      </Menu>
    </div>
  );
}
