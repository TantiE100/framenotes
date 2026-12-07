import { Bot, Database, FileText, History as HistoryIcon, Play, Redo2, Undo2 } from "lucide-react";
import { useCallback, useEffect, useMemo, useRef, useState } from "react";
import { Link, useParams } from "react-router";
import { Button } from "@/components/Button.tsx";
import { Confirm } from "@/components/Confirm.tsx";
import { Empty, Failure } from "@/components/States.tsx";
import { Tip } from "@/components/Tip.tsx";
import { notify } from "@/components/Toaster.tsx";
import { Conversation } from "@/features/agent/Conversation.tsx";
import { useRun } from "@/features/agent/useRun.ts";
import { Data } from "@/features/data/Data.tsx";
import { Export } from "@/features/editor/Export.tsx";
import { useEditSlide, usePresentation, useSlideActions } from "@/features/editor/editor.api.ts";
import { neighbourAfterRemoval, nextSelection } from "@/features/editor/editor.model.ts";
import { Filmstrip } from "@/features/editor/Filmstrip.tsx";
import { History } from "@/features/editor/History.tsx";
import { Notes } from "@/features/editor/Notes.tsx";
import { Selection } from "@/features/editor/Selection.tsx";
import { Share } from "@/features/editor/Share.tsx";
import { Templates as TemplateMenu } from "@/features/editor/TemplateMenu.tsx";
import { useMedia } from "@/features/editor/useMedia.ts";
import { Sources } from "@/features/sources/Sources.tsx";
import { ApiError, isNotFound, messageOf } from "@/lib/errors.ts";
import { limits } from "@/lib/limits.gen.ts";
import type { ChartElement, Layout, Selection as Picked, Revision, SlideEdit } from "@/lib/types.ts";
import { SlideProvider } from "@/slides/provider.tsx";
import { SlideView } from "@/slides/Slide.tsx";

type Tab = "agent" | "sources" | "data";

const tabs: Array<{ id: Tab; label: string; icon: typeof Bot }> = [
  { id: "agent", label: "Agente", icon: Bot },
  { id: "sources", label: "Fuentes", icon: FileText },
  { id: "data", label: "Datos", icon: Database },
];

function conflict(error: unknown): boolean {
  return error instanceof ApiError && error.is("revision_conflict");
}

export function Editor() {
  const id = Number(useParams()["id"]);
  const presentation = usePresentation(id);
  const data = presentation.data;
  const { run, flash, connectionLost, live } = useRun(id, data?.active_run ?? null);
  const edit = useEditSlide(id);
  const actions = useSlideActions(id);
  const [slideId, setSlideId] = useState<number | null>(null);
  const [elementId, setElementId] = useState<string | null>(null);
  const [editingId, setEditingId] = useState<string | null>(null);
  const [tab, setTab] = useState<Tab>("agent");
  const [historyOpen, setHistoryOpen] = useState(false);
  const [deleteOpen, setDeleteOpen] = useState(false);
  const [draft, setDraft] = useState("");
  const [title, setTitle] = useState("");
  const following = useRef(true);
  const stacked = useMedia("(max-width: 879px)");

  const slides = data?.slides ?? [];
  const current = slides.find((slide) => slide.id === slideId) ?? null;
  const element = current?.elements.find((entry) => entry.id === elementId) ?? null;
  const canEdit = data?.can.edit ?? false;
  const total = slides.length;

  useEffect(() => {
    if (data === undefined) {
      return;
    }
    if (live && run?.kind === "generate" && following.current && slides.length > 0) {
      setSlideId(slides[slides.length - 1]?.id ?? null);
      return;
    }
    setSlideId((currentId) => nextSelection(slides, currentId));
  }, [data, live, run?.kind, slides]);

  useEffect(() => {
    if (data !== undefined) {
      setTitle(data.title);
    }
  }, [data?.title, data]);

  const imageUrl = useCallback((assetId: number) => `/api/presentations/${id}/images/${assetId}`, [id]);
  const selection: Picked | null = useMemo(
    () => (slideId === null ? null : { slide_id: slideId, element_id: elementId }),
    [slideId, elementId],
  );

  const fail = useCallback((error: unknown, label: string) => {
    if (conflict(error)) {
      notify.info("La presentación cambió", {
        description: "Mostramos la versión más reciente. Repite tu cambio.",
      } as never);
      return;
    }
    notify.error(label, messageOf(error));
  }, []);

  const send = (edits: SlideEdit[], slide: number) => {
    if (data === undefined || edits.length === 0) {
      return;
    }
    edit.mutate(
      { slideId: slide, revision: data.revision, edits },
      { onError: (error) => fail(error, "No se pudo guardar el cambio") },
    );
  };

  useEffect(() => {
    const onKey = (event: KeyboardEvent) => {
      const target = event.target as HTMLElement | null;
      if (target !== null && (target.isContentEditable || ["INPUT", "TEXTAREA", "SELECT"].includes(target.tagName))) {
        return;
      }
      if ((event.metaKey || event.ctrlKey) && event.key.toLowerCase() === "z" && data !== undefined) {
        event.preventDefault();
        if (event.shiftKey && data.can.redo) {
          actions.redo.mutate(data.revision, { onError: (error) => fail(error, "No se pudo rehacer") });
        } else if (!event.shiftKey && data.can.undo) {
          actions.undo.mutate(data.revision, { onError: (error) => fail(error, "No se pudo deshacer") });
        }
      }
    };
    window.addEventListener("keydown", onKey);
    return () => window.removeEventListener("keydown", onKey);
  }, [data, actions.redo, actions.undo, fail]);

  if (presentation.isPending) {
    return <EditorSkeleton />;
  }
  if (presentation.isError || data === undefined) {
    return (
      <div className="page">
        <Failure
          error={presentation.error}
          onRetry={() => presentation.refetch()}
          title={
            isNotFound(presentation.error) ? "No encontramos esta presentación" : "No pudimos cargar la presentación"
          }
        />
      </div>
    );
  }

  const openSlide = (target: number) => {
    following.current = false;
    setSlideId(target);
    setElementId(null);
  };

  const filmstrip = (horizontal: boolean) => (
    <Filmstrip
      slides={slides}
      theme={data.theme}
      deckTitle={data.title}
      selectedId={slideId}
      disabled={!canEdit}
      horizontal={horizontal}
      onSelect={openSlide}
      onReorder={(ids) =>
        actions.reorder.mutate(
          { revision: data.revision, slideIds: ids },
          { onError: (error) => fail(error, "No se pudo reordenar") },
        )
      }
    />
  );

  const stage = (
    <div className="stage" data-empty={current === null || undefined}>
      {current === null ? (
        <div className="stage-slide stage-wait" role="status" aria-label="Armando la presentación">
          <p>Armando tu presentación…</p>
        </div>
      ) : (
        <div className="stage-slide" key={current.id} data-live={live || undefined}>
          <SlideView
            slide={current}
            theme={data.theme}
            index={current.position}
            total={total}
            deckTitle={data.title}
            interactive
            animate={live}
            selectedId={elementId}
            editingId={editingId}
            flash={
              new Set(
                [...flash].filter((key) => key.startsWith(`${current.id}:`)).map((key) => key.split(":")[1] ?? ""),
              )
            }
            onSelect={(next) => {
              if (editingId !== null && editingId !== next) {
                setEditingId(null);
              }
              setElementId(next);
            }}
            onEdit={(target) => canEdit && setEditingId(target)}
            onCommit={(edits) => {
              setEditingId(null);
              send(edits, current.id);
            }}
            onCancel={() => setEditingId(null)}
          />
        </div>
      )}
    </div>
  );

  const side =
    tab === "agent" ? (
      <Conversation
        presentation={data}
        live={run}
        selection={elementId === null ? null : selection}
        onClearSelection={() => setElementId(null)}
        onRun={() => {
          following.current = true;
        }}
        onOpenSlide={openSlide}
        draft={draft}
        onDraft={setDraft}
      />
    ) : tab === "sources" ? (
      <Sources presentation={data} onOpenSlide={openSlide} />
    ) : (
      <Data presentation={data} onOpenSlide={openSlide} />
    );

  return (
    <SlideProvider imageUrl={imageUrl}>
      <div className="editor" data-stacked={stacked || undefined}>
        <header className="bar">
          <Link to="/" className="bar-back" aria-label="Volver al inicio">
            <span aria-hidden="true">‹</span>
            <span className="bar-label">Inicio</span>
          </Link>
          <label className="sr-only" htmlFor="deck-title">
            Título de la presentación
          </label>
          <input
            id="deck-title"
            className="bar-title"
            value={title}
            maxLength={limits.PresentationPatch.title.maxLength}
            disabled={!canEdit}
            onChange={(event) => setTitle(event.target.value)}
            onBlur={() => {
              const next = title.trim();
              if (next === "" || next === data.title) {
                setTitle(data.title);
                return;
              }
              actions.rename.mutate(
                { title: next, revision: data.revision },
                { onError: (error) => fail(error, "No se pudo renombrar") },
              );
            }}
            onKeyDown={(event) => event.key === "Enter" && event.currentTarget.blur()}
          />
          <div className="bar-actions">
            <Tip label={data.undo_label === null ? "Deshacer" : `Deshacer: ${data.undo_label}`}>
              <Button
                size="icon"
                variant="ghost"
                aria-label="Deshacer"
                disabled={!data.can.undo}
                onClick={() =>
                  actions.undo.mutate(data.revision, { onError: (error) => fail(error, "No se pudo deshacer") })
                }
              >
                <Undo2 size={16} />
              </Button>
            </Tip>
            <Tip label={data.redo_label === null ? "Rehacer" : `Rehacer: ${data.redo_label}`}>
              <Button
                size="icon"
                variant="ghost"
                aria-label="Rehacer"
                disabled={!data.can.redo}
                onClick={() =>
                  actions.redo.mutate(data.revision, { onError: (error) => fail(error, "No se pudo rehacer") })
                }
              >
                <Redo2 size={16} />
              </Button>
            </Tip>
            <Tip label="Historial">
              <Button size="icon" variant="ghost" aria-label="Historial" onClick={() => setHistoryOpen(true)}>
                <HistoryIcon size={16} />
              </Button>
            </Tip>
            <TemplateMenu
              presentation={data}
              disabled={!canEdit}
              onPick={(templateId) =>
                actions.template.mutate(
                  { templateId, revision: data.revision },
                  { onError: (error) => fail(error, "No se pudo cambiar la plantilla") },
                )
              }
            />
            <Share presentation={data} />
            <Export presentationId={id} allowed={data.can.export} />
            <Button variant="primary" render={<Link to={`/p/${id}/present`} />} aria-disabled={total === 0}>
              <Play size={16} aria-hidden="true" />
              <span className="bar-label">Presentar</span>
            </Button>
          </div>
        </header>
        {connectionLost ? (
          <p className="banner" role="status">
            Se perdió la conexión. Reconectando…
          </p>
        ) : null}
        <div className="editor-body">
          <aside className="film" aria-label="Diapositivas">
            {total === 0 ? (
              <ol className="film-list" aria-label="Diapositivas por llegar">
                {Array.from({ length: Math.max(run?.outline?.slides.length ?? 0, 5) }, (_, position) => (
                  <li key={position} className="film-item">
                    <span className="film-number">{position + 1}</span>
                    <span className="film-thumb">
                      <span className="skeleton film-skeleton" />
                    </span>
                  </li>
                ))}
              </ol>
            ) : (
              filmstrip(stacked)
            )}
          </aside>
          <section className="workspace">
            {current === null ? null : (
              <Selection
                slide={current}
                element={element}
                disabled={!canEdit}
                onLayout={(layout: Layout) => send([{ op: "set_layout", layout }], current.id)}
                onDuplicate={() =>
                  actions.duplicate.mutate(
                    { slideId: current.id, revision: data.revision },
                    { onError: (error) => fail(error, "No se pudo duplicar") },
                  )
                }
                onDelete={() => setDeleteOpen(true)}
                onRemoveElement={(target) => {
                  setElementId(null);
                  send([{ op: "remove_element", element_id: target }], current.id);
                }}
                onChart={(chart: ChartElement, change) => {
                  if (chart.query === null) {
                    return;
                  }
                  send(
                    [
                      {
                        op: "set_chart",
                        element_id: chart.id,
                        chart_type: change.chartType ?? chart.chart_type,
                        query: chart.query,
                        category: chart.category,
                        series: chart.series,
                        unit: change.unit === undefined ? chart.unit : change.unit,
                      },
                    ],
                    current.id,
                  );
                }}
                onAsk={() => {
                  setTab("agent");
                  document.getElementById("chat-input")?.focus();
                }}
              />
            )}
            {stage}
            {current === null ? null : (
              <Notes
                key={current.id}
                notes={current.notes}
                disabled={!canEdit}
                onSave={(notes) => send([{ op: "set_notes", notes }], current.id)}
              />
            )}
          </section>
          <aside className="panel" aria-label="Panel del agente">
            <div className="panel-tabs" role="tablist" aria-label="Panel">
              {tabs.map((entry) => (
                <button
                  key={entry.id}
                  type="button"
                  role="tab"
                  aria-selected={tab === entry.id}
                  data-selected={tab === entry.id || undefined}
                  onClick={() => setTab(entry.id)}
                >
                  <entry.icon size={15} aria-hidden="true" />
                  {entry.label}
                </button>
              ))}
            </div>
            <div className="panel-body" role="tabpanel">
              {side}
            </div>
          </aside>
        </div>
        <History
          presentationId={id}
          open={historyOpen}
          disabled={!canEdit}
          onClose={() => setHistoryOpen(false)}
          onRestore={(revision: Revision) =>
            actions.restore.mutate(
              { revisionId: revision.id, revision: data.revision },
              { onSuccess: () => setHistoryOpen(false), onError: (error) => fail(error, "No se pudo restaurar") },
            )
          }
          onRevert={(revision: Revision) =>
            actions.revert.mutate(
              { revisionId: revision.id, revision: data.revision },
              { onSuccess: () => setHistoryOpen(false), onError: (error) => fail(error, "No se pudo deshacer") },
            )
          }
        />
        <Confirm
          open={deleteOpen}
          title={`¿Eliminar la diapositiva ${current?.position ?? ""}?`}
          description="Puedes recuperarla con Deshacer o desde el historial."
          action="Eliminar"
          onCancel={() => setDeleteOpen(false)}
          onConfirm={() => {
            if (current !== null) {
              const next = neighbourAfterRemoval(slides, current.id);
              actions.remove.mutate(
                { slideId: current.id, revision: data.revision },
                { onSuccess: () => setSlideId(next), onError: (error) => fail(error, "No se pudo eliminar") },
              );
            }
          }}
        />
        {total === 0 && !live && data.active_run === null ? (
          <div className="editor-empty">
            <Empty
              title="Esta presentación no tiene diapositivas"
              text="Pídele al agente que arme una desde el panel."
            />
          </div>
        ) : null}
      </div>
    </SlideProvider>
  );
}

function EditorSkeleton() {
  return (
    <div className="editor" aria-busy="true">
      <header className="bar">
        <span className="skeleton" style={{ width: 240, height: 28 }} />
      </header>
      <div className="editor-body">
        <aside className="film">
          {Array.from({ length: 5 }, (_, position) => (
            <span key={position} className="skeleton film-skeleton" />
          ))}
        </aside>
        <section className="workspace">
          <div className="stage">
            <div className="stage-slide stage-wait" />
          </div>
        </section>
        <aside className="panel">
          <span className="skeleton" style={{ width: "100%", height: 120 }} />
        </aside>
      </div>
    </div>
  );
}
