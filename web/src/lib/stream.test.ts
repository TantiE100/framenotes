import { describe, expect, it } from "vitest";
import { createSseParser } from "@/lib/stream.ts";

describe("createSseParser", () => {
  it("reads events split across chunks", () => {
    const parser = createSseParser();
    expect(parser.feed('event: text\ndata: {"text":"Ho')).toEqual([]);
    expect(parser.feed('la"}\n\n')).toEqual([{ event: "text", data: { text: "Hola" } }]);
  });

  it("ignores pings and unknown events", () => {
    const parser = createSseParser();
    expect(parser.feed(': ping\n\nevent: other\ndata: {}\n\nevent: done\ndata: {"status":"completed"}\n\n')).toEqual([
      { event: "done", data: { status: "completed" } },
    ]);
  });

  it("joins multi-line data and accepts CRLF", () => {
    const parser = createSseParser();
    expect(parser.feed('event: step\r\ndata: {"id":\r\ndata: 3}\r\n\r\n')).toEqual([
      { event: "step", data: { id: 3 } },
    ]);
  });
});
