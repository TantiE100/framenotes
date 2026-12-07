import { useCallback, useEffect, useRef, useState } from "react";
import { conversationFull, type Turn, toMessages } from "@/features/ask/ask.model.ts";
import { ApiError, messageOf } from "@/lib/errors.ts";
import { ask } from "@/lib/stream.ts";

export type Conversation = {
  turns: Turn[];
  busy: boolean;
  full: boolean;
  send: (question: string) => void;
  resend: () => void;
  stop: () => void;
  reset: () => void;
};

export function useAsk(path: string): Conversation {
  const [turns, setTurns] = useState<Turn[]>([]);
  const turnsRef = useRef<Turn[]>([]);
  const controller = useRef<AbortController | null>(null);
  const counter = useRef(0);
  const lastQuestion = useRef("");

  const commit = useCallback((next: Turn[] | ((current: Turn[]) => Turn[])) => {
    const value = typeof next === "function" ? next(turnsRef.current) : next;
    turnsRef.current = value;
    setTurns(value);
  }, []);

  const patchAssistant = useCallback(
    (id: number, patch: (turn: Turn) => Turn) => {
      commit((current) => current.map((turn) => (turn.id === id ? patch(turn) : turn)));
    },
    [commit],
  );

  const run = useCallback(
    (question: string, base: Turn[]) => {
      controller.current?.abort();
      const abort = new AbortController();
      controller.current = abort;
      lastQuestion.current = question;
      const messages = toMessages(base, question);
      counter.current += 2;
      const userId = counter.current - 1;
      const assistantId = counter.current;
      commit([
        ...base,
        { id: userId, role: "user", content: question, citations: [], state: "done" },
        { id: assistantId, role: "assistant", content: "", citations: [], state: "streaming" },
      ]);
      void ask(path, messages, {
        signal: abort.signal,
        onEvent: (event) => {
          if (event.event === "delta") {
            patchAssistant(assistantId, (turn) => ({ ...turn, content: turn.content + event.data.text }));
          } else if (event.event === "citation") {
            patchAssistant(assistantId, (turn) =>
              turn.citations.some((entry) => entry.marker === event.data.marker)
                ? turn
                : { ...turn, citations: [...turn.citations, event.data] },
            );
          } else if (event.event === "done") {
            patchAssistant(assistantId, (turn) => ({ ...turn, state: "done" }));
          } else {
            patchAssistant(assistantId, (turn) => ({ ...turn, state: "error", error: event.data.error }));
          }
        },
      })
        .then(() => {
          patchAssistant(assistantId, (turn) =>
            turn.state === "streaming" && !abort.signal.aborted ? { ...turn, state: "done" } : turn,
          );
        })
        .catch((cause: unknown) => {
          patchAssistant(assistantId, (turn) => ({
            ...turn,
            state: "error",
            error: cause instanceof ApiError ? cause.message : messageOf(cause),
          }));
        });
    },
    [commit, patchAssistant, path],
  );

  useEffect(
    () => () => {
      controller.current?.abort();
    },
    [],
  );

  const busy = turns.some((turn) => turn.state === "streaming");

  return {
    turns,
    busy,
    full: conversationFull(turns),
    send: (question) => {
      const current = turnsRef.current;
      run(question.trim(), current.at(-1)?.state === "error" ? current.slice(0, -2) : current);
    },
    resend: () => {
      const base = turnsRef.current.slice(0, -2);
      run(lastQuestion.current, base);
    },
    stop: () => {
      controller.current?.abort();
      commit((current) => current.map((turn) => (turn.state === "streaming" ? { ...turn, state: "done" } : turn)));
    },
    reset: () => {
      controller.current?.abort();
      commit([]);
    },
  };
}
