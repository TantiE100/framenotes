import { useQueryClient } from "@tanstack/react-query";
import { Check, FileVideo, X } from "lucide-react";
import { createContext, type ReactNode, useCallback, useContext, useMemo, useRef, useState } from "react";
import { useNavigate } from "react-router";
import { Button } from "@/components/Button.tsx";
import { type UploadHandle, uploadMeeting, useLimits } from "@/features/upload/upload.api.ts";
import { acceptOf, checkFile, titleOf } from "@/features/upload/upload.model.ts";
import { messageOf } from "@/lib/errors.ts";
import { keys } from "@/lib/keys.ts";
import type { Source } from "@/lib/types.ts";

export type UploadItem = {
  id: number;
  name: string;
  progress: number;
  state: "sending" | "done" | "failed";
  error: string | undefined;
  meetingId: number | undefined;
};

type Api = {
  items: UploadItem[];
  pick: () => void;
  send: (files: File[], source?: Source) => number[];
  dismiss: (id: number) => void;
  cancel: (id: number) => void;
};

const Context = createContext<Api | null>(null);

export function useUploads(): Api {
  const value = useContext(Context);
  if (value === null) {
    throw new Error("useUploads needs UploadProvider");
  }
  return value;
}

export function UploadProvider({ children }: { children: ReactNode }) {
  const queryClient = useQueryClient();
  const limits = useLimits();
  const [items, setItems] = useState<UploadItem[]>([]);
  const handles = useRef(new Map<number, UploadHandle>());
  const counter = useRef(0);
  const input = useRef<HTMLInputElement>(null);

  const patch = useCallback((id: number, change: Partial<UploadItem>) => {
    setItems((current) => current.map((item) => (item.id === id ? { ...item, ...change } : item)));
  }, []);

  const dismiss = useCallback((id: number) => {
    setItems((current) => current.filter((item) => item.id !== id));
  }, []);

  const cancel = useCallback(
    (id: number) => {
      handles.current.get(id)?.cancel();
      handles.current.delete(id);
      dismiss(id);
    },
    [dismiss],
  );

  const send = useCallback(
    (files: File[], source: Source = "upload") => {
      const rules = limits.data?.recording;
      const ids: number[] = [];
      for (const file of files) {
        const id = ++counter.current;
        ids.push(id);
        const verdict = rules === undefined ? ({ ok: true } as const) : checkFile(file, rules);
        if (!verdict.ok) {
          setItems((current) => [
            ...current,
            { id, name: file.name, progress: 0, state: "failed", error: verdict.reason, meetingId: undefined },
          ]);
          continue;
        }
        setItems((current) => [
          ...current,
          { id, name: file.name, progress: 0, state: "sending", error: undefined, meetingId: undefined },
        ]);
        const handle = uploadMeeting({
          file,
          title: titleOf(file.name),
          source,
          onProgress: (fraction) => patch(id, { progress: fraction }),
        });
        handles.current.set(id, handle);
        handle.promise.then(
          (meeting) => {
            handles.current.delete(id);
            patch(id, { state: "done", progress: 1, meetingId: meeting.id });
            void queryClient.invalidateQueries({ queryKey: keys.meetings });
          },
          (error: unknown) => {
            if (!handles.current.has(id)) {
              return;
            }
            handles.current.delete(id);
            patch(id, { state: "failed", error: messageOf(error) });
          },
        );
      }
      return ids;
    },
    [limits.data, patch, queryClient],
  );

  const pick = useCallback(() => input.current?.click(), []);

  const value = useMemo(() => ({ items, pick, send, dismiss, cancel }), [items, pick, send, dismiss, cancel]);

  return (
    <Context value={value}>
      {children}
      <input
        ref={input}
        className="sr-only"
        type="file"
        multiple
        tabIndex={-1}
        aria-label="Elegir grabaciones"
        accept={limits.data === undefined ? undefined : acceptOf(limits.data.recording)}
        onChange={(event) => {
          send(Array.from(event.target.files ?? []));
          event.target.value = "";
        }}
      />
      <UploadTray />
    </Context>
  );
}

function UploadTray() {
  const { items, dismiss, cancel } = useUploads();
  const navigate = useNavigate();
  if (items.length === 0) {
    return null;
  }
  return (
    <aside className="uploads" aria-label="Subidas">
      {items.map((item) => (
        <div className="upload" key={item.id} data-state={item.state}>
          <span className="upload-icon" aria-hidden="true">
            {item.state === "done" ? <Check size={16} /> : <FileVideo size={16} />}
          </span>
          <div className="upload-body">
            <p className="upload-name">{item.name}</p>
            {item.state === "sending" ? (
              <div
                className="upload-bar"
                role="progressbar"
                aria-label={`Subiendo ${item.name}`}
                aria-valuemin={0}
                aria-valuemax={100}
                aria-valuenow={Math.round(item.progress * 100)}
              >
                <span style={{ width: `${Math.round(item.progress * 100)}%` }} />
              </div>
            ) : null}
            <p className="upload-status">
              {item.state === "sending" ? `Subiendo… ${Math.round(item.progress * 100)} %` : null}
              {item.state === "done" ? "Subida. Se está procesando." : null}
              {item.state === "failed" ? item.error : null}
            </p>
          </div>
          {item.state === "done" && item.meetingId !== undefined ? (
            <Button
              size="sm"
              onClick={() => {
                navigate(`/m/${item.meetingId}`);
                dismiss(item.id);
              }}
            >
              Abrir
            </Button>
          ) : null}
          <Button
            variant="ghost"
            size="icon"
            className="upload-close"
            aria-label={item.state === "sending" ? `Cancelar la subida de ${item.name}` : "Cerrar"}
            onClick={() => (item.state === "sending" ? cancel(item.id) : dismiss(item.id))}
          >
            <X size={16} />
          </Button>
        </div>
      ))}
    </aside>
  );
}
