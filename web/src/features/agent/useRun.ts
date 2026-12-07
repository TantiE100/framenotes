import { useQueryClient } from "@tanstack/react-query";
import { useEffect, useRef, useState } from "react";
import { applyRunEvent, applySlideEvent } from "@/features/agent/agent.model.ts";
import { flashKeys } from "@/features/editor/editor.model.ts";
import { keys } from "@/lib/keys.ts";
import { streamRun } from "@/lib/stream.ts";
import type { Presentation, Run } from "@/lib/types.ts";

const flashMs = 4500;
const reconnectLimit = 4;

export function useRun(presentationId: number, active: Run | null) {
  const queryClient = useQueryClient();
  const [run, setRun] = useState<Run | null>(null);
  const [flash, setFlash] = useState<ReadonlySet<string>>(new Set());
  const [connectionLost, setConnectionLost] = useState(false);
  const timers = useRef<number[]>([]);
  const latest = useRef(active);
  latest.current = active;
  const liveId = active !== null && active.status === "running" ? active.id : null;

  useEffect(() => {
    if (liveId === null) {
      return;
    }
    const controller = new AbortController();
    setConnectionLost(false);
    setRun(latest.current);
    const mark = (found: string[]) => {
      if (found.length === 0) {
        return;
      }
      setFlash((current) => new Set([...current, ...found]));
      timers.current.push(
        window.setTimeout(() => {
          setFlash((current) => {
            const next = new Set(current);
            for (const key of found) {
              next.delete(key);
            }
            return next;
          });
        }, flashMs),
      );
    };
    const settle = () => {
      void queryClient.invalidateQueries({ queryKey: keys.presentation(presentationId) });
      void queryClient.invalidateQueries({ queryKey: keys.messages(presentationId) });
      void queryClient.invalidateQueries({ queryKey: keys.revisions(presentationId) });
      void queryClient.invalidateQueries({ queryKey: keys.presentations });
      void queryClient.invalidateQueries({ queryKey: keys.sources(presentationId) });
      void queryClient.invalidateQueries({ queryKey: keys.datasets(presentationId) });
    };
    const loop = async () => {
      let finished = false;
      for (let attempt = 0; attempt <= reconnectLimit && !finished && !controller.signal.aborted; attempt += 1) {
        try {
          await streamRun(`/presentations/${presentationId}/runs/${liveId}/events`, {
            signal: controller.signal,
            onEvent: (event) => {
              if (event.event === "slide") {
                const current = queryClient.getQueryData<Presentation>(keys.presentation(presentationId));
                if (current !== undefined) {
                  const before = current.slides.find((slide) => slide.id === event.data.slide_id);
                  if (event.data.slide !== null) {
                    mark(flashKeys(before, event.data.slide));
                  }
                  queryClient.setQueryData<Presentation>(
                    keys.presentation(presentationId),
                    applySlideEvent(current, event.data),
                  );
                }
              }
              if (event.event === "presentation") {
                queryClient.setQueryData<Presentation>(keys.presentation(presentationId), (current) =>
                  current === undefined
                    ? current
                    : { ...current, title: event.data.title, theme: event.data.theme, template: event.data.template },
                );
              }
              if (event.event === "done" || event.event === "error") {
                finished = true;
              }
              setRun((current) => (current === null ? current : applyRunEvent(current, event)));
            },
          });
        } catch {
          setConnectionLost(true);
        }
        if (!finished && !controller.signal.aborted) {
          await new Promise((resolve) => window.setTimeout(resolve, 1000 * (attempt + 1)));
          setConnectionLost(false);
        }
      }
      if (!controller.signal.aborted) {
        settle();
        setRun((current) =>
          current !== null && current.status === "running"
            ? {
                ...current,
                status: "failed",
                failure: {
                  error: "Se perdió la conexión con el servidor. Reintenta para continuar.",
                  code: "network" as never,
                },
              }
            : current,
        );
      }
    };
    void loop();
    return () => {
      controller.abort();
      for (const timer of timers.current) {
        window.clearTimeout(timer);
      }
      timers.current = [];
    };
  }, [liveId, presentationId, queryClient]);

  return {
    run: liveId === null && run?.status === "running" ? null : run,
    flash,
    connectionLost,
    live: liveId !== null,
  };
}
