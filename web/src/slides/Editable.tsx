import { type KeyboardEvent, useEffect, useRef } from "react";
import { limits } from "@/lib/limits.gen.ts";
import type { BulletsElement, Element, Figure, QuoteElement, SlideEdit, TableElement } from "@/lib/types.ts";
import { type Cell, clamp, editsFor, maxTextLength, serialize } from "@/slides/editing.model.ts";
import { splitFigures } from "@/slides/figures.model.ts";

type EditableElement = Element & { type: "title" | "text" | "bullets" | "quote" | "table" };

type Props = {
  element: EditableElement;
  figures: Record<string, Figure>;
  onCommit: (edits: SlideEdit[]) => void;
  onCancel: () => void;
};

function readCells(node: HTMLElement): Cell[] {
  const cells: Cell[] = [];
  for (const child of node.childNodes) {
    if (child instanceof HTMLElement && child.dataset["token"] !== undefined) {
      cells.push({ type: "token", key: child.dataset["token"] });
    } else if (child.nodeType === Node.TEXT_NODE) {
      cells.push({ type: "text", text: child.textContent ?? "" });
    } else if (child instanceof HTMLElement && child.tagName !== "BR") {
      cells.push({ type: "text", text: child.textContent ?? "" });
    }
  }
  return cells;
}

function readText(node: HTMLElement): string {
  return serialize(readCells(node)).replaceAll("\n", " ");
}

function Tokens({ text, figures }: { text: string; figures: Record<string, Figure> }) {
  return (
    <>
      {splitFigures(text).map((piece, position) =>
        piece.type === "text" ? (
          piece.text
        ) : (
          <span key={position} className="figure-chip" contentEditable={false} data-token={piece.key}>
            {figures[piece.key]?.text ?? "—"}
          </span>
        ),
      )}
    </>
  );
}

function focusEnd(node: HTMLElement | null) {
  if (node === null) {
    return;
  }
  node.focus();
  const range = document.createRange();
  range.selectNodeContents(node);
  range.collapse(false);
  const selection = window.getSelection();
  selection?.removeAllRanges();
  selection?.addRange(range);
}

function blocksInsert(event: InputEvent, node: HTMLElement, max: number): boolean {
  if (event.inputType.startsWith("delete") || event.inputType === "historyUndo") {
    return false;
  }
  return readText(node).length >= max && (event.data ?? "x").length > 0;
}

export function Editable({ element, figures, onCommit, onCancel }: Props) {
  const root = useRef<HTMLDivElement | null>(null);
  const done = useRef(false);
  useEffect(() => {
    const first = root.current?.querySelector<HTMLElement>("[contenteditable=true]") ?? null;
    focusEnd(first);
  }, []);
  const finish = (commit: boolean) => {
    if (done.current) {
      return;
    }
    done.current = true;
    if (!commit || root.current === null) {
      onCancel();
      return;
    }
    const fields = [...root.current.querySelectorAll<HTMLElement>("[data-field]")];
    const read = (name: string) => fields.filter((field) => field.dataset["field"] === name).map(readText);
    let edits: SlideEdit[] = [];
    if (element.type === "title" || element.type === "text") {
      edits = editsFor(element, { text: read("text")[0] ?? "", author: "", items: [], header: [], rows: [] });
    } else if (element.type === "bullets") {
      edits = editsFor(element, { text: "", author: "", items: read("item"), header: [], rows: [] });
    } else if (element.type === "quote") {
      edits = editsFor(element, {
        text: read("text")[0] ?? "",
        author: read("author")[0] ?? "",
        items: [],
        header: [],
        rows: [],
      });
    } else {
      const header = read("th");
      const columns = header.length;
      const cells = read("td");
      const rows: string[][] = [];
      for (let at = 0; at < cells.length; at += columns) {
        rows.push(cells.slice(at, at + columns));
      }
      edits = editsFor(element, { text: "", author: "", items: [], header, rows });
    }
    if (edits.length === 0) {
      onCancel();
      return;
    }
    onCommit(edits);
  };
  const leave = (event: React.FocusEvent) => {
    if (root.current !== null && !root.current.contains(event.relatedTarget as Node | null)) {
      finish(true);
    }
  };
  const single = (max: number) => (event: KeyboardEvent<HTMLElement>) => {
    if (event.key === "Enter") {
      event.preventDefault();
      finish(true);
    } else if (event.key === "Escape") {
      event.preventDefault();
      finish(false);
    }
    void max;
  };
  const guard = (max: number) => (event: React.FormEvent<HTMLElement>) => {
    if (blocksInsert(event.nativeEvent as InputEvent, event.currentTarget, max)) {
      event.preventDefault();
    }
  };
  if (element.type === "title" || element.type === "text") {
    const max = maxTextLength(element);
    return (
      <div className="in editing" ref={root} onBlur={leave}>
        <div
          className="editable"
          contentEditable
          suppressContentEditableWarning
          data-field="text"
          data-part={element.type}
          spellCheck={false}
          role="textbox"
          aria-label="Texto de la diapositiva"
          onKeyDown={single(max)}
          onBeforeInput={guard(max)}
        >
          <Tokens text={element.text} figures={figures} />
        </div>
      </div>
    );
  }
  if (element.type === "bullets") {
    return (
      <BulletsEditor element={element} figures={figures} root={root} leave={leave} finish={finish} guard={guard} />
    );
  }
  if (element.type === "quote") {
    return <QuoteEditor element={element} figures={figures} root={root} leave={leave} finish={finish} guard={guard} />;
  }
  return <TableEditor element={element} root={root} leave={leave} finish={finish} />;
}

type Shared = {
  root: React.RefObject<HTMLDivElement | null>;
  leave: (event: React.FocusEvent) => void;
  finish: (commit: boolean) => void;
};

function BulletsEditor({
  element,
  figures,
  root,
  leave,
  finish,
  guard,
}: Shared & {
  element: BulletsElement;
  figures: Record<string, Figure>;
  guard: (max: number) => (event: React.FormEvent<HTMLElement>) => void;
}) {
  const max = limits.BulletsElement.items.itemMaxLength;
  const list = useRef<HTMLUListElement | null>(null);
  const onKey = (event: KeyboardEvent<HTMLElement>) => {
    const item = event.currentTarget;
    if (event.key === "Escape") {
      event.preventDefault();
      finish(false);
    } else if (event.key === "Enter") {
      event.preventDefault();
      const count = list.current?.querySelectorAll("li").length ?? 0;
      if (count >= limits.BulletsElement.items.maxItems) {
        return;
      }
      const row = document.createElement("li");
      const field = document.createElement("div");
      field.contentEditable = "true";
      field.dataset["field"] = "item";
      field.className = "editable";
      field.setAttribute("role", "textbox");
      row.append(field);
      item.closest("li")?.after(row);
      field.addEventListener("keydown", (native) => onKey(native as unknown as KeyboardEvent<HTMLElement>));
      field.focus();
    } else if (
      event.key === "Backspace" &&
      readText(item) === "" &&
      (list.current?.querySelectorAll("li").length ?? 0) > 1
    ) {
      event.preventDefault();
      const previous = item.closest("li")?.previousElementSibling ?? item.closest("li")?.nextElementSibling;
      item.closest("li")?.remove();
      focusEnd(previous?.querySelector<HTMLElement>("[contenteditable=true]") ?? null);
    }
  };
  return (
    <div className="in editing" ref={root} onBlur={leave}>
      {element.heading === null ? null : (
        <p className="bullets-heading" data-part="heading">
          {element.heading}
        </p>
      )}
      <ul ref={list}>
        {element.items.map((item, position) => (
          <li key={position} data-part="item">
            <div
              className="editable"
              contentEditable
              suppressContentEditableWarning
              data-field="item"
              role="textbox"
              aria-label={`Viñeta ${position + 1}`}
              spellCheck={false}
              onKeyDown={onKey}
              onBeforeInput={guard(max)}
            >
              <Tokens text={item} figures={figures} />
            </div>
          </li>
        ))}
      </ul>
    </div>
  );
}

function QuoteEditor({
  element,
  figures,
  root,
  leave,
  finish,
  guard,
}: Shared & {
  element: QuoteElement;
  figures: Record<string, Figure>;
  guard: (max: number) => (event: React.FormEvent<HTMLElement>) => void;
}) {
  const onKey = (event: KeyboardEvent<HTMLElement>) => {
    if (event.key === "Escape") {
      event.preventDefault();
      finish(false);
    } else if (event.key === "Enter") {
      event.preventDefault();
    }
  };
  return (
    <div className="in editing" ref={root} onBlur={leave}>
      <blockquote data-part="quote">
        <div
          className="editable"
          contentEditable
          suppressContentEditableWarning
          data-field="text"
          role="textbox"
          aria-label="Cita"
          spellCheck={false}
          onKeyDown={onKey}
          onBeforeInput={guard(limits.QuoteElement.text.maxLength)}
        >
          <Tokens text={element.text} figures={figures} />
        </div>
      </blockquote>
      <p className="quote-author" data-part="author">
        <span
          className="editable"
          contentEditable
          suppressContentEditableWarning
          data-field="author"
          role="textbox"
          aria-label="Autor"
          spellCheck={false}
          onKeyDown={onKey}
          onBeforeInput={guard(limits.QuoteElement.author.maxLength)}
        >
          {element.author ?? ""}
        </span>
      </p>
    </div>
  );
}

function TableEditor({ element, root, leave, finish }: Shared & { element: TableElement }) {
  const max = limits.SetTableEdit.header.itemMaxLength;
  const onKey = (event: KeyboardEvent<HTMLElement>) => {
    if (event.key === "Escape") {
      event.preventDefault();
      finish(false);
    } else if (event.key === "Enter") {
      event.preventDefault();
      finish(true);
    }
  };
  const cellProps = (field: string, label: string) => ({
    contentEditable: true,
    suppressContentEditableWarning: true,
    "data-field": field,
    role: "textbox",
    "aria-label": label,
    spellCheck: false,
    onKeyDown: onKey,
    onBeforeInput: (event: React.FormEvent<HTMLElement>) => {
      if (blocksInsert(event.nativeEvent as InputEvent, event.currentTarget, max)) {
        event.preventDefault();
      }
    },
  });
  return (
    <div className="in editing" ref={root} onBlur={leave}>
      <table>
        <thead>
          <tr>
            {element.header.map((cell, position) => (
              <th key={position} data-part="th">
                <div className="editable" {...cellProps("th", `Encabezado ${position + 1}`)}>
                  {cell}
                </div>
              </th>
            ))}
          </tr>
        </thead>
        <tbody>
          {element.rows.map((row, rowIndex) => (
            <tr key={rowIndex}>
              {row.map((cell, position) => (
                <td key={position} data-part="td">
                  <div className="editable" {...cellProps("td", `Fila ${rowIndex + 1}, columna ${position + 1}`)}>
                    {cell}
                  </div>
                </td>
              ))}
            </tr>
          ))}
        </tbody>
      </table>
    </div>
  );
}

export { clamp };
