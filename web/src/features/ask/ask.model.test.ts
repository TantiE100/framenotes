import { describe, expect, it } from "vitest";
import {
  conversationFull,
  hideIncompleteMarker,
  parseAnswer,
  questionError,
  type Turn,
  toMessages,
  withCitations,
} from "@/features/ask/ask.model.ts";
import { limits } from "@/lib/limits.gen.ts";
import type { AskCitation } from "@/lib/types.ts";

const citation = (marker: string): AskCitation => ({
  marker,
  meeting_id: 1,
  meeting_title: "Reunión",
  at_ms: 1000,
  scene_id: null,
});

describe("questionError", () => {
  it("rejects empty and oversized questions with the contract limits", () => {
    expect(questionError("   ")).toBeDefined();
    expect(questionError("a".repeat(limits.ChatMessage.content.maxLength))).toBeUndefined();
    expect(questionError("a".repeat(limits.ChatMessage.content.maxLength + 1))).toContain(
      String(limits.ChatMessage.content.maxLength),
    );
  });
});

describe("conversationFull", () => {
  it("is full when another exchange would pass the message limit", () => {
    const turn = (id: number): Turn => ({
      id,
      role: id % 2 ? "user" : "assistant",
      content: "x",
      citations: [],
      state: "done",
    });
    const limit = limits.AskInput.messages.maxItems;
    expect(conversationFull(Array.from({ length: limit - 2 }, (_, index) => turn(index)))).toBe(false);
    expect(conversationFull(Array.from({ length: limit - 1 }, (_, index) => turn(index)))).toBe(true);
  });
});

describe("toMessages", () => {
  it("sends the finished turns and ends with the new question", () => {
    const turns: Turn[] = [
      { id: 1, role: "user", content: "Hola", citations: [], state: "done" },
      { id: 2, role: "assistant", content: "Respuesta", citations: [], state: "done" },
      { id: 3, role: "assistant", content: "", citations: [], state: "error", error: "Falló" },
    ];
    expect(toMessages(turns, "Otra")).toEqual([
      { role: "user", content: "Hola" },
      { role: "assistant", content: "Respuesta" },
      { role: "user", content: "Otra" },
    ]);
  });
});

describe("citations in the answer", () => {
  it("hides a marker that is still arriving", () => {
    expect(hideIncompleteMarker("Dijo eso [Reunión · 0")).toBe("Dijo eso ");
    expect(hideIncompleteMarker("Dijo eso [Reunión · 00:01]")).toBe("Dijo eso [Reunión · 00:01]");
  });

  it("replaces every occurrence of a marker with its number", () => {
    const parts = withCitations("Uno [A · 00:01] y dos [A · 00:01].", [citation("[A · 00:01]")]);
    expect(parts.filter((part) => part.kind === "cite")).toHaveLength(2);
  });

  it("leaves a marker with no citation as plain text", () => {
    const parts = withCitations("Texto [B · 00:02]", [citation("[A · 00:01]")]);
    expect(parts.some((part) => part.kind === "cite")).toBe(false);
  });

  it("builds paragraphs and lists with bold text", () => {
    const blocks = parseAnswer("Primero **uno**.\n\n- a\n- b\n\n1. x\n2. y", []);
    expect(blocks.map((block) => block.kind)).toEqual(["paragraph", "list", "list"]);
    const list = blocks[2];
    expect(list?.kind === "list" && list.ordered).toBe(true);
  });
});
