export type Inline =
  | { readonly kind: "text"; readonly text: string }
  | { readonly kind: "bold"; readonly text: string }
  | { readonly kind: "italic"; readonly text: string }
  | { readonly kind: "cite"; readonly version: number; readonly ms: number; readonly label: string };

export type Block =
  | { readonly kind: "paragraph"; readonly inlines: Inline[] }
  | { readonly kind: "quote"; readonly inlines: Inline[] }
  | { readonly kind: "list"; readonly ordered: boolean; readonly items: Inline[][] };

type Style = "text" | "bold" | "italic";

interface Piece {
  readonly text: string;
  readonly style: Style;
}

const BOLD = /\*\*(.+?)\*\*/g;
const ITALIC = /(?<![*\w])\*(?!\s)(.+?)(?<!\s)\*(?![*\w])/g;
const CITATION = /\[v(\d+)\s*[·•]\s*(\d{1,3}):(\d{2})(?::\d{2})?\]/g;

const BULLET = /^\s*[-*•]\s+(.*)$/;
const NUMBERED = /^\s*\d+[.)]\s+(.*)$/;
const HEADING = /^\s*#{1,6}\s+(.*)$/;
const QUOTE = /^\s*>\s?(.*)$/;

function styled(pieces: Piece[], pattern: RegExp, style: Style): Piece[] {
  const result: Piece[] = [];
  for (const piece of pieces) {
    if (piece.style !== "text") {
      result.push(piece);
      continue;
    }
    let last = 0;
    for (const match of piece.text.matchAll(pattern)) {
      const start = match.index ?? 0;
      if (start > last) {
        result.push({ text: piece.text.slice(last, start), style: "text" });
      }
      result.push({ text: match[1] ?? "", style });
      last = start + match[0].length;
    }
    if (last < piece.text.length) {
      result.push({ text: piece.text.slice(last), style: "text" });
    }
  }
  return result;
}

function withCitations(piece: Piece): Inline[] {
  const inlines: Inline[] = [];
  const push = (text: string) => {
    if (text !== "") {
      inlines.push({ kind: piece.style, text });
    }
  };
  let last = 0;
  for (const match of piece.text.matchAll(CITATION)) {
    const start = match.index ?? 0;
    push(piece.text.slice(last, start));
    inlines.push({
      kind: "cite",
      version: Number(match[1]),
      ms: (Number(match[2]) * 60 + Number(match[3])) * 1000,
      label: match[0].slice(1, -1),
    });
    last = start + match[0].length;
  }
  push(piece.text.slice(last));
  return inlines;
}

export function parseInline(text: string): Inline[] {
  const pieces = styled(styled([{ text, style: "text" }], BOLD, "bold"), ITALIC, "italic");
  return pieces.flatMap(withCitations);
}

export function parseMarkdown(text: string): Block[] {
  const blocks: Block[] = [];
  let paragraph: string[] = [];
  let paragraphKind: "paragraph" | "quote" = "paragraph";
  let list: { ordered: boolean; items: Inline[][] } | null = null;

  const closeParagraph = () => {
    if (paragraph.length > 0) {
      blocks.push({ kind: paragraphKind, inlines: parseInline(paragraph.join(" ")) });
      paragraph = [];
    }
  };
  const closeList = () => {
    if (list !== null) {
      blocks.push({ kind: "list", ordered: list.ordered, items: list.items });
      list = null;
    }
  };

  for (const line of text.replace(/\r\n?/g, "\n").split("\n")) {
    const bullet = BULLET.exec(line);
    const numbered = NUMBERED.exec(line);
    const heading = HEADING.exec(line);
    const quote = QUOTE.exec(line);
    const item = bullet ?? numbered;
    if (item !== null) {
      closeParagraph();
      const ordered = bullet === null;
      if (list !== null && list.ordered !== ordered) {
        closeList();
      }
      list ??= { ordered, items: [] };
      list.items.push(parseInline(item[1] ?? ""));
    } else if (line.trim() === "") {
      closeParagraph();
      closeList();
    } else if (heading !== null) {
      closeParagraph();
      closeList();
      blocks.push({ kind: "paragraph", inlines: [{ kind: "bold", text: heading[1] ?? "" }] });
    } else {
      closeList();
      const kind = quote === null ? "paragraph" : "quote";
      if (kind !== paragraphKind) {
        closeParagraph();
        paragraphKind = kind;
      }
      paragraph.push((quote?.[1] ?? line).trim());
    }
  }
  closeParagraph();
  closeList();
  return blocks;
}
