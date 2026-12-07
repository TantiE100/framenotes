import { Mic, SearchX } from "lucide-react";
import { Link } from "react-router";
import { Button } from "@/components/Button.tsx";
import { Highlight } from "@/components/Highlight.tsx";
import { Skeleton } from "@/components/Skeleton.tsx";
import { SpeakerMark, speakerStyle } from "@/components/SpeakerMark.tsx";
import { Empty, Failure } from "@/components/States.tsx";
import { Thumb } from "@/components/Thumb.tsx";
import { useSearch } from "@/features/library/library.api.ts";
import { groupHits } from "@/features/library/library.model.ts";
import { meetingLink, urls } from "@/features/meeting/source.model.ts";
import { formatClock, formatDate } from "@/lib/time.model.ts";
import type { SearchHit } from "@/lib/types.ts";

function SpeechHit({ hit }: { hit: SearchHit }) {
  return (
    <li>
      <Link className="hit" to={meetingLink(hit.meeting.id, hit.at_ms)}>
        <span className="hit-time">{formatClock(hit.at_ms)}</span>
        <span className="hit-body">
          <span className="hit-speaker">
            {hit.speaker === null ? null : (
              <>
                <SpeakerMark number={hit.speaker.number} label={hit.speaker.label} size="sm" />
                <span className="speaker-name" style={speakerStyle(hit.speaker.number)}>
                  {hit.speaker.label}
                </span>
              </>
            )}
          </span>
          <span className="hit-text">
            <Highlight text={hit.text} ranges={hit.highlights} />
          </span>
        </span>
      </Link>
    </li>
  );
}

function ScreenHit({ hit }: { hit: SearchHit }) {
  return (
    <li>
      <Link className="screen-hit" to={meetingLink(hit.meeting.id, hit.at_ms)}>
        <Thumb
          src={
            hit.scene_id === null ? undefined : urls.sceneThumbnail({ kind: "owner", id: hit.meeting.id }, hit.scene_id)
          }
          className="screen-hit-thumb"
        >
          <span className="thumb-time">{formatClock(hit.at_ms)}</span>
        </Thumb>
        <span className="screen-hit-body">
          <span className="screen-hit-meeting">{hit.meeting.title}</span>
          <span className="screen-hit-text">
            <Highlight text={hit.text} ranges={hit.highlights} />
          </span>
        </span>
      </Link>
    </li>
  );
}

export function SearchResults({ query }: { query: string }) {
  const search = useSearch(query);
  if (search.isPending) {
    return (
      <div className="results">
        <div className="results-zone">
          {[0, 1, 2, 3].map((row) => (
            <div className="hit-skeleton" key={row}>
              <Skeleton width={44} height={14} />
              <span>
                <Skeleton width="30%" height={14} />
                <Skeleton width="90%" height={14} />
              </span>
            </div>
          ))}
        </div>
        <div className="results-zone">
          {[0, 1].map((row) => (
            <div className="hit-skeleton" key={row}>
              <Skeleton width={128} height={72} radius={8} />
              <span>
                <Skeleton width="50%" height={14} />
                <Skeleton width="90%" height={14} />
              </span>
            </div>
          ))}
        </div>
      </div>
    );
  }
  if (search.isError) {
    return <Failure error={search.error} onRetry={() => search.refetch()} title="No pudimos buscar" />;
  }
  const hits = search.data.pages.flatMap((page) => page.items);
  const speech = hits.filter((hit) => hit.kind === "speech");
  const screen = hits.filter((hit) => hit.kind === "screen");
  if (hits.length === 0) {
    return (
      <Empty
        title={`Nada con «${query}»`}
        text="Busca por una palabra que se dijo o por texto que se mostró en pantalla. No distingue mayúsculas ni tildes."
        sample={<SearchX size={28} />}
      />
    );
  }
  return (
    <div className="results">
      <section className="results-zone" aria-label="Fragmentos">
        <h2 className="section-title">
          Fragmentos <span className="section-count">{speech.length}</span>
        </h2>
        {speech.length === 0 ? (
          <Empty compact title="Nada dicho" text="Ninguna reunión tiene esa expresión en su transcripción." />
        ) : (
          groupHits(speech).map((group) => (
            <div className="hit-group" key={group.meetingId}>
              <p className="hit-group-title">
                <Mic size={14} aria-hidden="true" />
                <span>{group.title}</span>
                <span className="hit-group-date">{formatDate(group.recordedAt)}</span>
              </p>
              <ul className="stagger">
                {group.hits.map((hit, index) => (
                  <SpeechHit key={`${hit.segment_id}-${hit.at_ms}-${index}`} hit={hit} />
                ))}
              </ul>
            </div>
          ))
        )}
      </section>
      <section className="results-zone" aria-label="En pantalla">
        <h2 className="section-title">
          En pantalla <span className="section-count">{screen.length}</span>
        </h2>
        {screen.length === 0 ? (
          <Empty
            compact
            title="Nada en pantalla"
            text="Ninguna escena tiene ese texto en sus diapositivas o ventanas."
          />
        ) : (
          <ul className="screen-hits stagger">
            {screen.map((hit, index) => (
              <ScreenHit key={`${hit.scene_id}-${index}`} hit={hit} />
            ))}
          </ul>
        )}
      </section>
      {search.hasNextPage ? (
        <div className="results-more">
          <Button onClick={() => search.fetchNextPage()} disabled={search.isFetchingNextPage}>
            {search.isFetchingNextPage ? "Cargando…" : "Ver más resultados"}
          </Button>
        </div>
      ) : null}
    </div>
  );
}
