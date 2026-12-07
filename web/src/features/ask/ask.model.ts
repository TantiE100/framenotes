import { limits } from "@/lib/limits.gen.ts";
import type { AskCitation, ChatMessage } from "@/lib/types.ts";

export type Inline = { kind: "text"; text: string; bold: boolean; italic: boolean } | { kind: "cite"; index: number };

export type Block = { kind: "paragraph"; content: Inline[] } | { kind: "list"; ordered: boolean; items: Inline[][] };

export type Turn = {
  id: number;
  role: ChatMessage["role"];
  content: string;
  citations: AskCitation[];
  state: "streaming" | "done" | "error";
  error?: string;
};

const messageLimit = limits.ChatMessage.content;
const conversationLimit = limits.AskInput.messages;

export function questionError(text: string): string | undefined {
  const value = text.trim();
  if (value.length < messageLimit.minLength) {
    return "Escribe una pregunta.";
  }
  if (value.length > messageLimit.maxLength) {
    return `La pregunta puede tener hasta ${messageLimit.maxLength} caracteres.`;
  }
  return undefined;
}

export function conversationFull(turns: Turn[]): boolean {
  return turns.filter((turn) => turn.state !== "error").length + 2 > conversationLimit.maxItems;
}

export function toMessages(turns: Turn[], question: string): ChatMessage[] {
  const history = turns
    .filter((turn) => turn.state === "done" && turn.content.trim() !== "")
    .map((turn): ChatMessage => ({ role: turn.role, content: turn.content }));
  return [...history, { role: "user", content: question }];
}

export function hideIncompleteMarker(text: string): string {
  return text.replace(/\[[^\]]*$/, "");
}

function inlineOf(text: string): Inline[] {
  const parts: Inline[] = [];
  const pattern = /\*\*([^*]+)\*\*|\*([^*]+)\*/g;
  let cursor = 0;
  for (const match of text.matchAll(pattern)) {
    const at = match.index;
    if (at > cursor) {
      parts.push({ kind: "text", text: text.slice(cursor, at), bold: false, italic: false });
    }
    if (match[1] !== undefined) {
      parts.push({ kind: "text", text: match[1], bold: true, italic: false });
    } else if (match[2] !== undefined) {
      parts.push({ kind: "text", text: match[2], bold: false, italic: true });
    }
    cursor = at + match[0].length;
  }
  if (cursor < text.length) {
    parts.push({ kind: "text", text: text.slice(cursor), bold: false, italic: false });
  }
  return parts;
}

export function withCitations(text: string, citations: AskCitation[]): Inline[] {
  const found: Array<{ index: number; at: number; length: number }> = [];
  citations.forEach((citation, index) => {
    let from = 0;
    for (;;) {
      const at = text.indexOf(citation.marker, from);
      if (at === -1) {
        break;
      }
      found.push({ index, at, length: citation.marker.length });
      from = at + citation.marker.length;
    }
  });
  found.sort((a, b) => a.at - b.at);
  const parts: Inline[] = [];
  let cursor = 0;
  for (const entry of found) {
    if (entry.at < cursor) {
      continue;
    }
    parts.push(...inlineOf(text.slice(cursor, entry.at).replace(/[ \t]+$/, "")));
    parts.push({ kind: "cite", index: entry.index });
    cursor = entry.at + entry.length;
  }
  parts.push(...inlineOf(text.slice(cursor)));
  return parts;
}

export function parseAnswer(text: string, citations: AskCitation[]): Block[] {
  const blocks: Block[] = [];
  const clean = hideIncompleteMarker(text);
  for (const chunk of clean.split(/\n{2,}/)) {
    const lines = chunk.split("\n").filter((line) => line.trim() !== "");
    if (lines.length === 0) {
      continue;
    }
    const bullets = lines.every((line) => /^\s*[-*•]\s+/.test(line));
    const numbered = lines.every((line) => /^\s*\d+[.)]\s+/.test(line));
    if (bullets || numbered) {
      blocks.push({
        kind: "list",
        ordered: numbered,
        items: lines.map((line) => withCitations(line.replace(/^\s*(?:[-*•]|\d+[.)])\s+/, ""), citations)),
      });
    } else {
      blocks.push({ kind: "paragraph", content: withCitations(lines.join(" "), citations) });
    }
  }
  return blocks;
}

export function citationLabel(citation: AskCitation): string {
  return citation.meeting_title;
}
