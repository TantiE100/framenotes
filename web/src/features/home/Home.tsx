import { Search } from "lucide-react";
import { useCallback, useState } from "react";
import { useNavigate } from "react-router";
import { Button } from "@/components/Button.tsx";
import { Confirm } from "@/components/Confirm.tsx";
import { Skeleton } from "@/components/Skeleton.tsx";
import { Empty, Failure } from "@/components/States.tsx";
import { notify } from "@/components/Toaster.tsx";
import { useMe } from "@/features/auth/auth.api.ts";
import { Card } from "@/features/home/Card.tsx";
import { Composer } from "@/features/home/Composer.tsx";
import {
  useCopyExample,
  useDeletePresentation,
  useDuplicatePresentation,
  useExamples,
  usePresentations,
} from "@/features/home/home.api.ts";
import { messageOf } from "@/lib/errors.ts";
import { plural } from "@/lib/format.ts";
import { limits } from "@/lib/limits.gen.ts";
import type { ExampleSummary, PresentationSummary } from "@/lib/types.ts";
import { SlideProvider } from "@/slides/provider.tsx";
import { SlideView } from "@/slides/Slide.tsx";

const noImages = () => null;

function Examples({ items }: { items: ExampleSummary[] }) {
  const copy = useCopyExample();
  const navigate = useNavigate();
  return (
    <section className="examples" aria-label="Ejemplos">
      <h2 className="section-title">Empieza con un ejemplo</h2>
      <div className="grid">
        {items.map((example) => (
          <article key={example.key} className="card">
            <div className="card-link">
              <div className="card-cover">
                <SlideProvider imageUrl={noImages}>
                  <SlideView
                    slide={example.cover}
                    theme={example.theme}
                    index={1}
                    total={example.slide_count}
                    deckTitle={example.title}
                  />
                </SlideProvider>
              </div>
              <h3 className="card-title">{example.title}</h3>
              <p className="card-meta">{example.description}</p>
              <Button
                size="sm"
                data-pending={(copy.isPending && copy.variables === example.key) || undefined}
                onClick={() =>
                  copy.mutate(example.key, {
                    onSuccess: (presentation) => navigate(`/p/${presentation.id}`),
                    onError: (error) => notify.error("No se pudo copiar el ejemplo", messageOf(error)),
                  })
                }
              >
                Usar este ejemplo
              </Button>
            </div>
          </article>
        ))}
      </div>
    </section>
  );
}

export function Home() {
  const me = useMe();
  const [search, setSearch] = useState("");
  const [query, setQuery] = useState("");
  const list = usePresentations(query);
  const examples = useExamples();
  const duplicate = useDuplicatePresentation();
  const remove = useDeletePresentation();
  const [target, setTarget] = useState<PresentationSummary | null>(null);
  const items = list.data?.pages.flatMap((page) => page.items) ?? [];
  const hideRecent = list.isSuccess && items.length === 0 && query === "";
  const imageUrl = useCallback(() => null, []);

  return (
    <div className="page home" data-solo={hideRecent || undefined}>
      <Composer favoriteId={me.data?.favorite_template_id ?? null} />
      {hideRecent ? null : (
        <section className="recent" aria-label="Tus presentaciones">
          <div className="recent-head">
            <h2 className="section-title">
              Tus presentaciones
              {list.data === undefined ? null : <span className="section-count">{items.length}</span>}
            </h2>
            <div className="search">
              <Search size={16} aria-hidden="true" />
              <input
                className="search-input"
                type="search"
                aria-label="Buscar presentaciones"
                placeholder="Buscar por título"
                maxLength={limits.SearchQuery.q.maxLength}
                value={search}
                onChange={(event) => {
                  setSearch(event.target.value);
                  setQuery(event.target.value.trim());
                }}
              />
            </div>
          </div>
          {list.isPending ? (
            <div className="grid">
              {Array.from({ length: 4 }, (_, position) => (
                <div key={position} className="card">
                  <Skeleton height="auto" radius={6} className="card-skeleton" />
                  <Skeleton width="70%" height={16} />
                  <Skeleton width="45%" height={12} />
                </div>
              ))}
            </div>
          ) : list.isError ? (
            <Failure error={list.error} onRetry={() => list.refetch()} title="No pudimos cargar tus presentaciones" />
          ) : items.length === 0 ? (
            query === "" ? (
              examples.data === undefined ? null : (
                <Examples items={examples.data} />
              )
            ) : (
              <Empty compact title="Sin resultados" text={`Ninguna presentación se llama «${query}».`} />
            )
          ) : (
            <>
              <div className="grid">
                {items.map((item) => (
                  <Card
                    key={item.id}
                    item={item}
                    imageUrl={imageUrl}
                    onDuplicate={(id) =>
                      duplicate.mutate(id, {
                        onSuccess: () => notify.success("Presentación duplicada"),
                        onError: (error) => notify.error("No se pudo duplicar", messageOf(error)),
                      })
                    }
                    onDelete={setTarget}
                  />
                ))}
              </div>
              {list.hasNextPage ? (
                <Button onClick={() => list.fetchNextPage()} data-pending={list.isFetchingNextPage || undefined}>
                  Ver más
                </Button>
              ) : null}
              <p className="recent-foot">{plural(items.length, "presentación", "presentaciones")}</p>
            </>
          )}
        </section>
      )}
      {examples.data !== undefined && (items.length > 0 || hideRecent) ? <Examples items={examples.data} /> : null}
      <Confirm
        open={target !== null}
        title={`¿Eliminar «${target?.title ?? ""}»?`}
        description="Se borran sus diapositivas, fuentes y datos. No se puede deshacer."
        action="Eliminar"
        onCancel={() => setTarget(null)}
        onConfirm={() => {
          if (target !== null) {
            remove.mutate(target.id, { onError: (error) => notify.error("No se pudo eliminar", messageOf(error)) });
          }
        }}
      />
    </div>
  );
}
