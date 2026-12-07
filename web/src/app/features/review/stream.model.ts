export type SseEvent =
  | { readonly kind: "delta"; readonly text: string }
  | { readonly kind: "done" }
  | { readonly kind: "error"; readonly message: string; readonly code: string };

export interface Feed {
  readonly buffer: string;
  readonly events: SseEvent[];
}

export const MALFORMED_EVENT = "La respuesta del asistente llegó incompleta. Intenta de nuevo.";

function parseBlock(block: string): SseEvent | null {
  let name = "message";
  const data: string[] = [];
  for (const line of block.split("\n")) {
    if (line === "" || line.startsWith(":")) {
      continue;
    }
    const colon = line.indexOf(":");
    const field = colon === -1 ? line : line.slice(0, colon);
    const value = colon === -1 ? "" : line.slice(colon + 1).replace(/^ /, "");
    if (field === "event") {
      name = value;
    } else if (field === "data") {
      data.push(value);
    }
  }
  if (name !== "delta" && name !== "done" && name !== "error") {
    return null;
  }
  if (name === "done") {
    return { kind: "done" };
  }
  let payload: unknown;
  try {
    payload = JSON.parse(data.join("\n"));
  } catch {
    return { kind: "error", message: MALFORMED_EVENT, code: "unexpected" };
  }
  const record = typeof payload === "object" && payload !== null ? (payload as Record<string, unknown>) : {};
  if (name === "delta") {
    return typeof record["text"] === "string"
      ? { kind: "delta", text: record["text"] }
      : { kind: "error", message: MALFORMED_EVENT, code: "unexpected" };
  }
  const message = typeof record["error"] === "string" ? record["error"] : MALFORMED_EVENT;
  const code = typeof record["code"] === "string" ? record["code"] : "unexpected";
  return { kind: "error", message, code };
}

export function feed(buffer: string, chunk: string): Feed {
  const text = (buffer + chunk).replace(/\r\n?/g, "\n");
  const blocks = text.split("\n\n");
  const rest = blocks.pop() ?? "";
  const events: SseEvent[] = [];
  for (const block of blocks) {
    const event = parseBlock(block);
    if (event !== null) {
      events.push(event);
    }
  }
  return { buffer: rest, events };
}

export function flush(buffer: string): SseEvent[] {
  if (buffer.trim() === "") {
    return [];
  }
  const event = parseBlock(buffer);
  return event === null ? [] : [event];
}
