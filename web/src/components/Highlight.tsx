import { Fragment } from "react";

type Range = { start: number; end: number };

export function Highlight({ text, ranges }: { text: string; ranges: Range[] }) {
  const sorted = [...ranges].sort((a, b) => a.start - b.start);
  const parts: Array<{ text: string; mark: boolean }> = [];
  let cursor = 0;
  for (const range of sorted) {
    const start = Math.max(range.start, cursor);
    if (start >= range.end) {
      continue;
    }
    if (start > cursor) {
      parts.push({ text: text.slice(cursor, start), mark: false });
    }
    parts.push({ text: text.slice(start, range.end), mark: true });
    cursor = range.end;
  }
  if (cursor < text.length) {
    parts.push({ text: text.slice(cursor), mark: false });
  }
  return (
    <>
      {parts.map((part, index) => (
        <Fragment key={`${index}-${part.text}`}>{part.mark ? <mark>{part.text}</mark> : part.text}</Fragment>
      ))}
    </>
  );
}
