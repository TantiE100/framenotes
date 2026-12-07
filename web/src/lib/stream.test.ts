import { describe, expect, it } from "vitest";
import { createSseParser } from "@/lib/stream.ts";

describe("createSseParser", () => {
  it("parses complete events", () => {
    const parser = createSseParser();
    const events = parser.feed(
      'event: delta\ndata: {"text":"Hola"}\n\nevent: citation\ndata: {"marker":"[A · 00:01]","meeting_id":1,"meeting_title":"A","at_ms":1000,"scene_id":null}\n\n',
    );
    expect(events.map((event) => event.event)).toEqual(["delta", "citation"]);
    expect(events[0]).toEqual({ event: "delta", data: { text: "Hola" } });
  });

  it("waits for the blank line when a chunk cuts an event", () => {
    const parser = createSseParser();
    expect(parser.feed('event: delta\ndata: {"te')).toEqual([]);
    expect(parser.feed('xt":"a"}\n')).toEqual([]);
    expect(parser.feed("\n")).toEqual([{ event: "delta", data: { text: "a" } }]);
  });

  it("accepts CRLF line endings and the done event", () => {
    const parser = createSseParser();
    expect(parser.feed("event: done\r\ndata: {}\r\n\r\n")).toEqual([{ event: "done", data: {} }]);
  });

  it("ignores events it does not know", () => {
    const parser = createSseParser();
    expect(
      parser.feed('event: ping\ndata: {}\n\nevent: error\ndata: {"error":"Falló","code":"ai_unavailable"}\n\n'),
    ).toEqual([{ event: "error", data: { error: "Falló", code: "ai_unavailable" } }]);
  });
});
