import { SegmentedControl, SegmentedControlIndicator, SegmentedControlItem } from "@ui-sdk/react/segmented-control";
import { useSearchParams } from "react-router";
import { Skeleton } from "@/components/Skeleton.tsx";
import { SpeakerMark } from "@/components/SpeakerMark.tsx";
import { Empty, Failure } from "@/components/States.tsx";
import { TaskItem } from "@/features/tasks/TaskItem.tsx";
import { useTaskFilters, useTasks } from "@/features/tasks/tasks.api.ts";
import { groupByOwner, noOwnerKey, noOwnerLabel } from "@/features/tasks/tasks.model.ts";
import { colorOfKey } from "@/lib/speakers.model.ts";
import type { TaskFilters } from "@/lib/types.ts";

export function GhostTasks() {
  return (
    <>
      {[72, 58, 84].map((width) => (
        <div className="ghost-task" key={width}>
          <span className="ghost-check" />
          <span className="ghost-lines">
            <span style={{ width: `${width}%` }} />
            <span style={{ width: `${width - 30}%` }} />
          </span>
        </div>
      ))}
    </>
  );
}

function FilterGroup({
  title,
  items,
  value,
  onChange,
  allLabel,
}: {
  title: string;
  allLabel: string;
  value: string | undefined;
  onChange: (next: string | undefined) => void;
  items: Array<{ key: string; label: string; count: number; color?: string }>;
}) {
  const total = items.reduce((sum, item) => sum + item.count, 0);
  return (
    <section className="filter-group" aria-label={title}>
      <h2 className="eyebrow">{title}</h2>
      <ul className="filter-list">
        <li>
          <button
            type="button"
            className="filter"
            data-active={value === undefined || undefined}
            onClick={() => onChange(undefined)}
          >
            <span className="filter-label">{allLabel}</span>
            <span className="filter-count">{total}</span>
          </button>
        </li>
        {items.map((item) => (
          <li key={item.key}>
            <button
              type="button"
              className="filter"
              data-active={value === item.key || undefined}
              onClick={() => onChange(item.key)}
            >
              {item.color === undefined ? null : <span className="filter-dot" style={{ background: item.color }} />}
              <span className="filter-label">{item.label}</span>
              <span className="filter-count">{item.count}</span>
            </button>
          </li>
        ))}
      </ul>
    </section>
  );
}

function FilterPanel({
  filters,
  owner,
  meeting,
  onOwner,
  onMeeting,
}: {
  filters: TaskFilters;
  owner: string | undefined;
  meeting: string | undefined;
  onOwner: (next: string | undefined) => void;
  onMeeting: (next: string | undefined) => void;
}) {
  return (
    <aside className="task-filters">
      <FilterGroup
        title="Responsable"
        allLabel="Todos"
        value={owner}
        onChange={onOwner}
        items={filters.owners.map((entry) => ({
          key: entry.key,
          label: entry.label,
          count: entry.open_count,
          color: colorOfKey(entry.key),
        }))}
      />
      <FilterGroup
        title="Reunión"
        allLabel="Todas"
        value={meeting}
        onChange={onMeeting}
        items={filters.meetings.map((entry) => ({
          key: String(entry.id),
          label: entry.title,
          count: entry.open_count,
        }))}
      />
    </aside>
  );
}

export function Tasks() {
  const [params, setParams] = useSearchParams();
  const status = params.get("status") === "done" ? "done" : "open";
  const owner = params.get("owner") ?? undefined;
  const meetingParam = params.get("meeting") ?? undefined;
  const meeting = meetingParam === undefined ? undefined : Number(meetingParam);
  const filters = useTaskFilters();
  const tasks = useTasks({
    status,
    ...(owner === undefined ? {} : { owner }),
    ...(meeting === undefined ? {} : { meeting }),
  });
  const openTasks = useTasks({ status: "open" });

  const update = (key: string, value: string | undefined) => {
    const next = new URLSearchParams(params);
    if (value === undefined) {
      next.delete(key);
    } else {
      next.set(key, value);
    }
    setParams(next, { replace: true });
  };

  const groups = groupByOwner(tasks.data ?? []);
  const openCount = openTasks.data?.length ?? 0;
  const empty = tasks.data?.length === 0;
  const noFilters = owner === undefined && meeting === undefined;

  return (
    <main className="page tasks">
      <header className="page-head">
        <div>
          <h1 className="page-title">Pendientes</h1>
          <p className="page-lead">
            {openTasks.isSuccess
              ? openCount === 0
                ? "Nada abierto por ahora."
                : `${openCount} ${openCount === 1 ? "tarea abierta" : "tareas abiertas"} en tus reuniones.`
              : "Todo lo que quedó por hacer en tus reuniones."}
          </p>
        </div>
        <SegmentedControl
          aria-label="Estado"
          className="segmented"
          value={status}
          onValueChange={(next) => update("status", next === "done" ? "done" : undefined)}
        >
          <SegmentedControlIndicator className="segmented-indicator" />
          <SegmentedControlItem className="segmented-item" value="open">
            Abiertas
          </SegmentedControlItem>
          <SegmentedControlItem className="segmented-item" value="done">
            Hechas
          </SegmentedControlItem>
        </SegmentedControl>
      </header>

      <div className="tasks-layout">
        {filters.data !== undefined && (filters.data.owners.length > 0 || filters.data.meetings.length > 0) ? (
          <FilterPanel
            filters={filters.data}
            owner={owner}
            meeting={meetingParam}
            onOwner={(next) => update("owner", next)}
            onMeeting={(next) => update("meeting", next)}
          />
        ) : null}

        <section className="task-groups" aria-label="Tareas">
          {tasks.isPending ? (
            <div className="task-sheet">
              {[0, 1, 2, 3].map((row) => (
                <div className="task-skeleton" key={row}>
                  <Skeleton width={20} height={20} radius={6} />
                  <span>
                    <Skeleton width="70%" height={16} />
                    <Skeleton width="40%" height={12} />
                  </span>
                </div>
              ))}
            </div>
          ) : null}
          {tasks.isError ? <Failure error={tasks.error} onRetry={() => tasks.refetch()} /> : null}
          {empty ? (
            <Empty
              title={
                status === "done"
                  ? "Todavía no marcaste tareas como hechas"
                  : noFilters
                    ? "No hay pendientes abiertos"
                    : "Ninguna tarea coincide con esos filtros"
              }
              text={
                status === "done"
                  ? "Las tareas que marques como hechas se guardan aquí."
                  : noFilters
                    ? "Cuando una reunión mencione algo por hacer, aparecerá aquí con su responsable y su momento."
                    : "Quita un filtro para ver el resto de las tareas."
              }
              sample={<GhostTasks />}
            />
          ) : null}
          {groups.map((group) => (
            <section className="task-sheet" key={group.key} aria-label={group.label}>
              <header className="task-sheet-head">
                <SpeakerMark color={group.color} label={group.key === noOwnerKey ? "?" : group.label} size="lg" />
                <h2 className="task-sheet-title">{group.key === noOwnerKey ? noOwnerLabel : group.label}</h2>
                <span className="section-count">{group.items.length}</span>
              </header>
              <ul className="task-list stagger">
                {group.items.map((task, index) => (
                  <TaskItem key={task.id} task={task} index={index} />
                ))}
              </ul>
            </section>
          ))}
        </section>
      </div>
    </main>
  );
}
