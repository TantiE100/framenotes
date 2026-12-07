import { Search, X } from "lucide-react";
import { useCallback } from "react";
import { useSearchParams } from "react-router";
import { Button } from "@/components/Button.tsx";
import { Skeleton } from "@/components/Skeleton.tsx";
import { Failure } from "@/components/States.tsx";
import { DropOverlay, Dropzone, useFileDrag } from "@/features/library/Dropzone.tsx";
import { useMeetings } from "@/features/library/library.api.ts";
import { libraryLead } from "@/features/library/library.model.ts";
import { MeetingRow } from "@/features/library/MeetingRow.tsx";
import { SearchResults } from "@/features/library/SearchResults.tsx";
import { AskPanel, TasksPanel } from "@/features/library/SidePanels.tsx";
import { useUploads } from "@/features/upload/Uploads.tsx";
import { limits } from "@/lib/limits.gen.ts";
import { groupByDate } from "@/lib/time.model.ts";

function ListSkeleton() {
  return (
    <div className="meeting-skeletons" aria-label="Cargando reuniones" role="status">
      {[0, 1, 2, 3].map((row) => (
        <div className="meeting-skeleton" key={row}>
          <Skeleton className="meeting-skeleton-thumb" />
          <span className="meeting-skeleton-text">
            <Skeleton width="55%" height={18} />
            <Skeleton width="35%" height={13} />
          </span>
        </div>
      ))}
    </div>
  );
}

export function Library() {
  const [params, setParams] = useSearchParams();
  const query = params.get("q") ?? "";
  const meetings = useMeetings();
  const uploads = useUploads();
  const dragging = useFileDrag(useCallback((files: File[]) => uploads.send(files), [uploads.send]));
  const items = meetings.data?.pages.flatMap((page) => page.items) ?? [];
  const searching = query.trim().length >= limits.SearchQuery.q.minLength;

  const setQuery = (value: string) => {
    const next = new URLSearchParams(params);
    if (value === "") {
      next.delete("q");
    } else {
      next.set("q", value);
    }
    setParams(next, { replace: true });
  };

  const groups = groupByDate(items, (item) => item.recorded_at, new Date());

  return (
    <main className="page library">
      <header className="library-head">
        <div className="library-title">
          <h1 className="page-title">Biblioteca</h1>
          <p className="page-lead">{meetings.isSuccess ? libraryLead(items) : "Todo lo que se dijo y se mostró."}</p>
        </div>
        <form className="library-search" role="search" onSubmit={(event) => event.preventDefault()}>
          <Search size={20} aria-hidden="true" />
          <input
            className="library-search-input"
            type="search"
            value={query}
            onChange={(event) => setQuery(event.target.value)}
            placeholder="Busca lo dicho o lo mostrado en pantalla"
            aria-label="Buscar en tu biblioteca"
            maxLength={limits.SearchQuery.q.maxLength}
          />
          {query === "" ? (
            <kbd className="search-kbd">⌘K</kbd>
          ) : (
            <Button variant="ghost" size="icon" aria-label="Borrar la búsqueda" onClick={() => setQuery("")}>
              <X size={16} />
            </Button>
          )}
        </form>
      </header>

      {searching ? (
        <SearchResults query={query.trim()} />
      ) : (
        <div className="library-grid">
          <section className="zone-list" aria-label="Reuniones">
            {meetings.isPending ? <ListSkeleton /> : null}
            {meetings.isError ? <Failure error={meetings.error} onRetry={() => meetings.refetch()} /> : null}
            {meetings.isSuccess && items.length === 0 ? <Dropzone first /> : null}
            {groups.map((group) => (
              <section className="meeting-group" key={group.group} aria-label={group.label}>
                <h2 className="section-title">
                  {group.label} <span className="section-count">{group.items.length}</span>
                </h2>
                <ul className="meeting-list stagger">
                  {group.items.map((meeting, index) => (
                    <MeetingRow key={meeting.id} meeting={meeting} index={index} />
                  ))}
                </ul>
              </section>
            ))}
            {meetings.hasNextPage ? (
              <Button onClick={() => meetings.fetchNextPage()} disabled={meetings.isFetchingNextPage}>
                {meetings.isFetchingNextPage ? "Cargando…" : "Ver reuniones anteriores"}
              </Button>
            ) : null}
            {meetings.isSuccess && items.length > 0 ? <Dropzone /> : null}
          </section>
          <div className="zone-tasks">
            <TasksPanel />
          </div>
          <div className="zone-ask">
            <AskPanel />
          </div>
        </div>
      )}
      {dragging ? <DropOverlay /> : null}
    </main>
  );
}
