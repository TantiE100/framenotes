import {
  Command,
  CommandEmpty,
  CommandGroup,
  CommandGroupLabel,
  CommandInput,
  CommandItem,
  CommandItemIcon,
  CommandList,
} from "@ui-sdk/react/command";
import { Dialog, DialogBackdrop, DialogContent, DialogTitle } from "@ui-sdk/react/dialog";
import { Library, ListChecks, MessageSquare, Monitor, Search, Upload, Video } from "lucide-react";
import { useEffect, useMemo, useState } from "react";
import { useNavigate } from "react-router";
import { useMe } from "@/features/auth/auth.api.ts";
import { useMeetings, useSearch } from "@/features/library/library.api.ts";
import { useUploads } from "@/features/upload/Uploads.tsx";
import { limits } from "@/lib/limits.gen.ts";
import { formatClock, formatDate } from "@/lib/time.model.ts";

type Props = { open: boolean; onOpenChange: (open: boolean) => void };

const debounceMs = 220;

function fold(text: string): string {
  return text
    .normalize("NFD")
    .replace(/\p{Diacritic}/gu, "")
    .toLowerCase();
}

export function Palette({ open, onOpenChange }: Props) {
  const navigate = useNavigate();
  const uploads = useUploads();
  const me = useMe();
  const [query, setQuery] = useState("");
  const [settled, setSettled] = useState("");

  useEffect(() => {
    const handler = (event: KeyboardEvent) => {
      if ((event.metaKey || event.ctrlKey) && event.key.toLowerCase() === "k") {
        event.preventDefault();
        onOpenChange(!open);
      }
    };
    window.addEventListener("keydown", handler);
    return () => window.removeEventListener("keydown", handler);
  }, [open, onOpenChange]);

  useEffect(() => {
    const timer = window.setTimeout(() => setSettled(query.trim()), debounceMs);
    return () => window.clearTimeout(timer);
  }, [query]);

  const meetings = useMeetings();
  const search = useSearch(settled);
  const term = fold(query.trim());

  const actions = useMemo(
    () => [
      { value: "go:/", label: "Biblioteca", icon: Library },
      { value: "go:/tasks", label: "Pendientes", icon: ListChecks },
      { value: "go:/ask", label: "Preguntar sobre tus reuniones", icon: MessageSquare },
      { value: "go:/record", label: "Grabar pantalla o cámara", icon: Video },
      { value: "upload", label: "Subir una grabación", icon: Upload },
    ],
    [],
  );

  const shownActions = actions.filter((action) => fold(action.label).includes(term));
  const items = meetings.data?.pages.flatMap((page) => page.items) ?? [];
  const shownMeetings = items.filter((item) => fold(item.title).includes(term)).slice(0, 8);
  const hits = (search.data?.pages.flatMap((page) => page.items) ?? []).slice(0, 8);
  const searching = term.length >= limits.SearchQuery.q.minLength;

  const run = (value: string) => {
    onOpenChange(false);
    if (value === "upload") {
      uploads.pick();
    } else if (value.startsWith("go:")) {
      navigate(value.slice(3));
    } else if (value.startsWith("meeting:")) {
      navigate(`/m/${value.slice(8)}`);
    } else if (value.startsWith("hit:")) {
      const [, id, at] = value.split(":");
      navigate(`/m/${id}?t=${at}`);
    }
  };

  if (me.data === null) {
    return null;
  }

  return (
    <Dialog
      open={open}
      onOpenChange={(next) => {
        onOpenChange(next);
        if (!next) {
          setQuery("");
        }
      }}
    >
      <DialogBackdrop className="backdrop" />
      <DialogContent className="palette" initialFocus="[data-slot='command-input']">
        <DialogTitle className="sr-only">Buscar en la biblioteca</DialogTitle>
        <Command filter={false} onAction={run} query={query} onQueryChange={setQuery} autoHighlight>
          <div className="palette-search">
            <Search size={18} aria-hidden="true" />
            <CommandInput aria-label="Buscar en la biblioteca" placeholder="Busca una reunión o lo que se dijo…" />
            <kbd className="palette-kbd">esc</kbd>
          </div>
          <CommandEmpty className="palette-empty">
            {searching && search.isFetching ? "Buscando…" : "No encontramos nada con esa búsqueda."}
          </CommandEmpty>
          <CommandList className="palette-list scroll-thin">
            {shownActions.length > 0 ? (
              <CommandGroup>
                <CommandGroupLabel>Ir a</CommandGroupLabel>
                {shownActions.map((action) => (
                  <CommandItem key={action.value} value={action.value}>
                    <CommandItemIcon>
                      <action.icon size={16} />
                    </CommandItemIcon>
                    {action.label}
                  </CommandItem>
                ))}
              </CommandGroup>
            ) : null}
            {shownMeetings.length > 0 ? (
              <CommandGroup>
                <CommandGroupLabel>Reuniones</CommandGroupLabel>
                {shownMeetings.map((item) => (
                  <CommandItem key={item.id} value={`meeting:${item.id}`}>
                    <CommandItemIcon>
                      <Monitor size={16} />
                    </CommandItemIcon>
                    <span className="palette-title">{item.title}</span>
                    <span className="palette-meta">{formatDate(item.recorded_at)}</span>
                  </CommandItem>
                ))}
              </CommandGroup>
            ) : null}
            {searching && hits.length > 0 ? (
              <CommandGroup>
                <CommandGroupLabel>Lo que se dijo y se mostró</CommandGroupLabel>
                {hits.map((hit) => (
                  <CommandItem
                    key={`${hit.kind}-${hit.meeting.id}-${hit.at_ms}-${hit.segment_id ?? hit.scene_id}`}
                    value={`hit:${hit.meeting.id}:${hit.at_ms}`}
                  >
                    <CommandItemIcon>
                      <Search size={16} />
                    </CommandItemIcon>
                    <span className="palette-title">{hit.text}</span>
                    <span className="palette-meta">
                      {hit.meeting.title} · {formatClock(hit.at_ms)}
                    </span>
                  </CommandItem>
                ))}
              </CommandGroup>
            ) : null}
          </CommandList>
        </Command>
      </DialogContent>
    </Dialog>
  );
}
