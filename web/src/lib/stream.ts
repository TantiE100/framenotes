import { apiPrefix } from "@/lib/api.ts";
import { ApiError, networkError, parseError } from "@/lib/errors.ts";
import type {
  Confirmation,
  Failure,
  Offer,
  Outline,
  PresentationEvent,
  Run,
  RunDone,
  SlideEvent,
  Step,
} from "@/lib/types.ts";

export type RunEvent =
  | { event: "snapshot"; data: Run }
  | { event: "text"; data: { text: string } }
  | { event: "step"; data: Step }
  | { event: "outline"; data: Outline }
  | { event: "slide"; data: SlideEvent }
  | { event: "presentation"; data: PresentationEvent }
  | { event: "offer"; data: Offer }
  | { event: "confirmation"; data: Confirmation }
  | { event: "suggestions"; data: { items: string[] } }
  | { event: "done"; data: RunDone }
  | { event: "error"; data: Failure };

const eventNames = [
  "snapshot",
  "text",
  "step",
  "outline",
  "slide",
  "presentation",
  "offer",
  "confirmation",
  "suggestions",
  "done",
  "error",
] as const;

export type SseParser = { feed: (chunk: string) => RunEvent[] };

export function createSseParser(): SseParser {
  let buffer = "";
  return {
    feed(chunk) {
      buffer += chunk.replaceAll("\r\n", "\n");
      const events: RunEvent[] = [];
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

function parseBlock(block: string): RunEvent | undefined {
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
  return { event: name, data: JSON.parse(data.join("\n")) } as RunEvent;
}

export type StreamHandlers = {
  onEvent: (event: RunEvent) => void;
  signal: AbortSignal;
};

export async function streamRun(path: string, handlers: StreamHandlers): Promise<void> {
  let response: Response;
  try {
    response = await globalThis.fetch(`${apiPrefix}${path}`, {
      credentials: "include",
      headers: { Accept: "text/event-stream" },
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
