import { describe, expect, it } from "vitest";
import { feed, flush, MALFORMED_EVENT } from "./stream.model";

describe("feed", () => {
  it("parses the three event kinds", () => {
    const result = feed(
      "",
      'event: delta\ndata: {"text":"Hola "}\n\nevent: delta\ndata: {"text":"mundo"}\n\nevent: done\ndata: {}\n\n',
    );
    expect(result.events).toEqual([
      { kind: "delta", text: "Hola " },
      { kind: "delta", text: "mundo" },
      { kind: "done" },
    ]);
    expect(result.buffer).toBe("");
  });

  it("keeps an incomplete block for the next chunk", () => {
    const first = feed("", 'event: delta\ndata: {"te');
    expect(first.events).toEqual([]);
    const second = feed(first.buffer, 'xt":"ok"}\n\n');
    expect(second.events).toEqual([{ kind: "delta", text: "ok" }]);
  });

  it("handles a separator split between chunks", () => {
    const first = feed("", 'event: delta\ndata: {"text":"a"}\n');
    expect(first.events).toEqual([]);
    const second = feed(first.buffer, "\n");
    expect(second.events).toEqual([{ kind: "delta", text: "a" }]);
  });

  it("accepts CRLF line endings", () => {
    const result = feed("", 'event: delta\r\ndata: {"text":"x"}\r\n\r\n');
    expect(result.events).toEqual([{ kind: "delta", text: "x" }]);
  });

  it("keeps accents and line breaks inside the text", () => {
    const result = feed("", 'event: delta\ndata: {"text":"Corazón\\n- uno"}\n\n');
    expect(result.events).toEqual([{ kind: "delta", text: "Corazón\n- uno" }]);
  });

  it("reads an error event", () => {
    const result = feed("", 'event: error\ndata: {"error":"La IA no respondió.","code":"assistant_failed"}\n\n');
    expect(result.events).toEqual([{ kind: "error", message: "La IA no respondió.", code: "assistant_failed" }]);
  });

  it("turns broken data into an error event", () => {
    const result = feed("", "event: delta\ndata: {nope\n\n");
    expect(result.events).toEqual([{ kind: "error", message: MALFORMED_EVENT, code: "unexpected" }]);
    const missing = feed("", 'event: delta\ndata: {"other":1}\n\n');
    expect(missing.events[0]?.kind).toBe("error");
  });

  it("ignores comments and unknown events", () => {
    const result = feed("", ": ping\n\nevent: other\ndata: {}\n\nevent: done\ndata: {}\n\n");
    expect(result.events).toEqual([{ kind: "done" }]);
  });
});

describe("flush", () => {
  it("parses a last block without the trailing blank line", () => {
    expect(flush("event: done\ndata: {}")).toEqual([{ kind: "done" }]);
  });

  it("returns nothing for an empty buffer", () => {
    expect(flush("  \n")).toEqual([]);
  });
});
