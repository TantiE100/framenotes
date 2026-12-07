import { apiPrefix } from "@/lib/api.ts";
import { ApiError, networkError, parseError } from "@/lib/errors.ts";
import type { AskCitation, ChatMessage } from "@/lib/types.ts";

export type AskEvent =
  | { event: "citation"; data: AskCitation }
  | { event: "delta"; data: { text: string } }
  | { event: "done"; data: Record<string, never> }
  | { event: "error"; data: { error: string; code: string } };

const eventNames = ["citation", "delta", "done", "error"] as const;

export type SseParser = { feed: (chunk: string) => AskEvent[] };

export function createSseParser(): SseParser {
  let buffer = "";
  return {
    feed(chunk) {
      buffer += chunk.replaceAll("\r\n", "\n");
      const events: AskEvent[] = [];
      let boundary = buffer.indexOf("\n\n");
      while (boundary !== -1) {
        const block = buffer.slice(0, boundary);
        buffer = buffer.slice(boundary + 2);
        const event = parseBlock(block);
        if (event !== undefined) {
          events.push(event);
        }
        boundary = buffer.indexOf("\n\n");
      }
      return events;
    },
  };
}

function parseBlock(block: string): AskEvent | undefined {
  let name = "";
  const data: string[] = [];
  for (const line of block.split("\n")) {
    if (line.startsWith("event:")) {
      name = line.slice(6).trim();
    } else if (line.startsWith("data:")) {
      data.push(line.slice(5).replace(/^ /, ""));
    }
  }
  if (!eventNames.includes(name as (typeof eventNames)[number]) || data.length === 0) {
    return undefined;
  }
  return { event: name, data: JSON.parse(data.join("\n")) } as AskEvent;
}

export type AskHandlers = {
  onEvent: (event: AskEvent) => void;
  signal: AbortSignal;
};

export async function ask(path: string, messages: ChatMessage[], handlers: AskHandlers): Promise<void> {
  let response: Response;
  try {
    response = await globalThis.fetch(`${apiPrefix}${path}`, {
      method: "POST",
      credentials: "include",
      headers: { "Content-Type": "application/json", Accept: "text/event-stream" },
      body: JSON.stringify({ messages }),
      signal: handlers.signal,
    });
  } catch (cause) {
    if (handlers.signal.aborted) {
      return;
    }
    throw cause instanceof ApiError ? cause : networkError();
  }
  if (!response.ok || response.body === null) {
    const body: unknown = await response.json().catch(() => null);
    throw parseError(response.status, body, response.headers);
  }
  const parser = createSseParser();
  const reader = response.body.pipeThrough(new TextDecoderStream()).getReader();
  try {
    for (;;) {
      const { done, value } = await reader.read();
      if (done) {
        return;
      }
      for (const event of parser.feed(value)) {
        handlers.onEvent(event);
      }
    }
  } catch (cause) {
    if (handlers.signal.aborted) {
      return;
    }
    throw cause instanceof ApiError ? cause : networkError();
  }
}
