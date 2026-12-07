import { ArrowDown, ChevronDown, ChevronUp, Clapperboard, Copy, Search, X } from "lucide-react";
import { useCallback, useEffect, useMemo, useRef, useState } from "react";
import { Button } from "@/components/Button.tsx";
import { Skeleton } from "@/components/Skeleton.tsx";
import { Empty } from "@/components/States.tsx";
import { notify } from "@/components/Toaster.tsx";
import { speakerOf, useMeetingContext } from "@/features/meeting/context.tsx";
import { usePlayer, useTimeEffect } from "@/features/meeting/usePlayer.tsx";
import { SegmentRow } from "@/features/transcript/SegmentRow.tsx";
import {
  copyWithTime,
  currentSegment,
  currentWord,
  findMatches,
  flattenWords,
  hitWords,
  orderPositions,
  type Position,
} from "@/features/transcript/transcript.model.ts";
import type { Segment } from "@/lib/types.ts";

type Props = {
  segments: Segment[] | undefined;
  loading: boolean;
  unavailable: string | undefined;
  onCreateClip?: (start: Position, end: Position) => void;
};

type Selection = { start: Position; end: Position; x: number; y: number };

function positionOf(node: Node | null, offset: number): Position | null {
  let element: Node | null = node;
  if (element instanceof Element && element.childNodes[offset] !== undefined) {
    element = element.childNodes[offset] ?? element;
  }
  const holder = element instanceof Element ? element : (element?.parentElement ?? null);
  const word = holder?.closest<HTMLElement>("[data-w]") ?? holder?.querySelector<HTMLElement>("[data-w]") ?? null;
  if (word === null) {
    return null;
  }
  return { segment: Number(word.dataset["s"]), word: Number(word.dataset["w"]) };
}

function reducedMotion(): boolean {
  return window.matchMedia("(prefers-reduced-motion: reduce)").matches;
}

export function Transcript({ segments, loading, unavailable, onCreateClip }: Props) {
  const { speakers, can, seek } = useMeetingContext();
  const player = usePlayer();
  const scroller = useRef<HTMLDivElement>(null);
  const [following, setFollowing] = useState(true);
  const followingRef = useRef(true);
  const [query, setQuery] = useState("");
  const [matchIndex, setMatchIndex] = useState(0);
  const [editing, setEditing] = useState<number | null>(null);
  const [selection, setSelection] = useState<Selection | null>(null);
  const seenSegments = useRef(segments);
  const lastWord = useRef(-1);
  const lastSegment = useRef(-1);
  const list = segments ?? [];
  const words = useMemo(() => flattenWords(list), [list]);
  const matches = useMemo(() => findMatches(list, query), [list, query]);
  const editable = can?.edit_transcript === true;

  followingRef.current = following;

  const play = useCallback((ms: number) => seek(ms, { play: true }), [seek]);

  const hitsBySegment = useMemo(() => {
    const result = new Map<number, { words: Set<number>; current: number | undefined }>();
    const grouped = new Map<number, typeof matches>();
    for (const match of matches) {
      grouped.set(match.segment, [...(grouped.get(match.segment) ?? []), match]);
    }
    for (const [segmentIndex, group] of grouped) {
      const segment = list[segmentIndex];
      if (segment !== undefined) {
        result.set(segmentIndex, { words: hitWords(segment, group), current: undefined });
      }
    }
    const active = matches[matchIndex];
    if (active !== undefined) {
      const segment = list[active.segment];
      if (segment !== undefined) {
        const own = [...hitWords(segment, [active])][0];
        const entry = result.get(active.segment);
        if (entry !== undefined) {
          entry.current = own;
        }
      }
    }
    return result;
  }, [matches, matchIndex, list]);

  const scrollTo = useCallback((segmentIndex: number) => {
    const box = scroller.current;
    const target = box?.querySelector<HTMLElement>(`[data-seg="${segmentIndex}"]`);
    if (box === null || box === undefined || target === null || target === undefined) {
      return;
    }
    const boxRect = box.getBoundingClientRect();
    const rect = target.getBoundingClientRect();
    const top = box.scrollTop + rect.top - boxRect.top - box.clientHeight / 3;
    box.scrollTo({ top: Math.max(0, top), behavior: reducedMotion() ? "auto" : "smooth" });
  }, []);

  useTimeEffect((ms) => {
    if (seenSegments.current !== segments) {
      seenSegments.current = segments;
      lastWord.current = -1;
      lastSegment.current = -1;
    }
    const box = scroller.current;
    if (box === null || words.length === 0) {
      return;
    }
    const index = currentWord(words, ms);
    if (index !== lastWord.current) {
      box.querySelector("[data-current]")?.removeAttribute("data-current");
      lastWord.current = index;
      const word = words[index];
      if (word !== undefined) {
        box.querySelector(`[data-s="${word.segment}"][data-w="${word.word}"]`)?.setAttribute("data-current", "");
      }
    }
    const segmentIndex = currentSegment(list, ms);
    if (segmentIndex !== lastSegment.current) {
      box.querySelector("[data-active]")?.removeAttribute("data-active");
      lastSegment.current = segmentIndex;
      box.querySelector(`[data-seg="${segmentIndex}"]`)?.setAttribute("data-active", "");
      if (followingRef.current && segmentIndex >= 0) {
        scrollTo(segmentIndex);
      }
    }
  });

  useEffect(() => {
    const box = scroller.current;
    if (box === null) {
      return;
    }
    const stop = () => setFollowing(false);
    const keys = (event: KeyboardEvent) => {
      if (["PageUp", "PageDown", "Home", "End"].includes(event.key)) {
        stop();
      }
    };
    box.addEventListener("wheel", stop, { passive: true });
    box.addEventListener("touchmove", stop, { passive: true });
    box.addEventListener("keydown", keys);
    return () => {
      box.removeEventListener("wheel", stop);
      box.removeEventListener("touchmove", stop);
      box.removeEventListener("keydown", keys);
    };
  }, []);

  useEffect(() => {
    const handler = () => {
      const selected = window.getSelection();
      const box = scroller.current;
      if (selected === null || selected.isCollapsed || selected.rangeCount === 0 || box === null) {
        setSelection(null);
        return;
      }
      const range = selected.getRangeAt(0);
      if (!box.contains(range.commonAncestorContainer)) {
        setSelection(null);
        return;
      }
      const from = positionOf(range.startContainer, range.startOffset);
      let to = positionOf(range.endContainer, Math.max(0, range.endOffset - 1));
      if (from === null || to === null) {
        setSelection(null);
        return;
      }
      if (range.endOffset === 0 && range.endContainer.nodeType === Node.ELEMENT_NODE) {
        to = positionOf(range.endContainer.previousSibling, 0) ?? to;
      }
      const [start, end] = orderPositions(from, to);
      const rect = range.getBoundingClientRect();
      setSelection({ start, end, x: rect.left + rect.width / 2, y: rect.top });
    };
    document.addEventListener("selectionchange", handler);
    return () => document.removeEventListener("selectionchange", handler);
  }, []);

  const goTo = (index: number) => {
    if (matches.length === 0) {
      return;
    }
    const next = (index + matches.length) % matches.length;
    setMatchIndex(next);
    setFollowing(false);
    const match = matches[next];
    if (match !== undefined) {
      scrollTo(match.segment);
    }
  };

  if (loading) {
    return (
      <div className="transcript-skeleton" role="status" aria-label="Cargando la transcripción">
        {[0, 1, 2, 3, 4].map((row) => (
          <div key={row} className="segment-skeleton">
            <Skeleton width={96} height={14} />
            <Skeleton width="92%" height={14} />
            <Skeleton width="70%" height={14} />
          </div>
        ))}
      </div>
    );
  }
  if (unavailable !== undefined) {
    return <Empty compact title="Todavía no hay transcripción" text={unavailable} />;
  }
  if (list.length === 0) {
    return (
      <Empty compact title="No hay transcripción" text="Esta grabación no tiene fragmentos de voz para mostrar." />
    );
  }

  return (
    <div className="transcript">
      <div className="transcript-bar">
        <label className="transcript-search">
          <Search size={16} aria-hidden="true" />
          <input
            type="search"
            value={query}
            placeholder="Buscar en la reunión"
            aria-label="Buscar en la transcripción"
            onChange={(event) => {
              setQuery(event.target.value);
              setMatchIndex(0);
            }}
            onKeyDown={(event) => {
              if (event.key === "Enter") {
                event.preventDefault();
                goTo(matchIndex + (event.shiftKey ? -1 : 1));
              }
            }}
          />
          {query === "" ? null : (
            <span className="transcript-count" aria-live="polite">
              {matches.length === 0 ? "Sin coincidencias" : `${matchIndex + 1} de ${matches.length}`}
            </span>
          )}
        </label>
        {query === "" ? null : (
          <>
            <Button
              variant="ghost"
              size="icon"
              aria-label="Coincidencia anterior"
              disabled={matches.length === 0}
              onClick={() => goTo(matchIndex - 1)}
            >
              <ChevronUp size={18} />
            </Button>
            <Button
              variant="ghost"
              size="icon"
              aria-label="Coincidencia siguiente"
              disabled={matches.length === 0}
              onClick={() => goTo(matchIndex + 1)}
            >
              <ChevronDown size={18} />
            </Button>
            <Button variant="ghost" size="icon" aria-label="Borrar la búsqueda" onClick={() => setQuery("")}>
              <X size={16} />
            </Button>
          </>
        )}
      </div>
      <div
        className="transcript-scroll scroll-thin"
        ref={scroller}
        onClick={(event) => {
          const word = (event.target as HTMLElement).closest<HTMLElement>("[data-w]");
          if (word === null || window.getSelection()?.isCollapsed === false) {
            return;
          }
          const segment = list[Number(word.dataset["s"])];
          const target = segment?.words[Number(word.dataset["w"])];
          if (target !== undefined) {
            play(target.start_ms);
            setFollowing(true);
          }
        }}
        onDoubleClick={(event) => {
          const segment = (event.target as HTMLElement).closest<HTMLElement>("[data-editable]");
          if (segment !== null && (event.target as HTMLElement).closest("[data-w]") !== null) {
            window.getSelection()?.removeAllRanges();
            setEditing(Number(segment.dataset["id"]));
          }
        }}
      >
        {list.map((segment, index) => (
          <SegmentRow
            key={segment.id}
            segment={segment}
            index={index}
            speaker={speakerOf(speakers, segment.speaker_id)}
            editable={editable}
            hits={hitsBySegment.get(index)?.words}
            currentHit={hitsBySegment.get(index)?.current}
            editing={editing === segment.id}
            onSeek={play}
            onEdit={setEditing}
          />
        ))}
      </div>
      {following ? null : (
        <Button
          variant="primary"
          size="sm"
          className="follow"
          onClick={() => {
            setFollowing(true);
            const index = currentSegment(list, player.getTime());
            if (index >= 0) {
              scrollTo(index);
            }
          }}
        >
          <ArrowDown size={14} aria-hidden="true" />
          Volver al momento actual
        </Button>
      )}
      {selection === null ? null : (
        <div
          className="selection-bar"
          style={{ left: selection.x, top: selection.y }}
          role="toolbar"
          aria-label="Acciones sobre el texto seleccionado"
          onMouseDown={(event) => event.preventDefault()}
        >
          {can?.create_clip === true && onCreateClip !== undefined ? (
            <Button
              size="sm"
              variant="primary"
              onClick={() => {
                onCreateClip(selection.start, selection.end);
                window.getSelection()?.removeAllRanges();
              }}
            >
              <Clapperboard size={14} aria-hidden="true" />
              Crear clip
            </Button>
          ) : null}
          <Button
            size="sm"
            onClick={async () => {
              const text = copyWithTime(
                list,
                selection.start,
                selection.end,
                (id) => speakerOf(speakers, id)?.label ?? "Hablante",
              );
              await navigator.clipboard.writeText(text);
              notify.success("Copiado con el tiempo");
              window.getSelection()?.removeAllRanges();
            }}
          >
            <Copy size={14} aria-hidden="true" />
            Copiar con el tiempo
          </Button>
        </div>
      )}
    </div>
  );
}
