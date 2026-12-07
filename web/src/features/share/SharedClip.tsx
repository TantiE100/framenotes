import { useQuery } from "@tanstack/react-query";
import { useParams } from "react-router";
import { Wordmark } from "@/components/Logo.tsx";
import { Skeleton } from "@/components/Skeleton.tsx";
import { Failure } from "@/components/States.tsx";
import { TimeChip } from "@/components/TimeChip.tsx";
import { urls } from "@/features/meeting/source.model.ts";
import { call, client } from "@/lib/api.ts";
import { isNotFound } from "@/lib/errors.ts";
import { keys } from "@/lib/keys.ts";
import { formatDate, formatDuration } from "@/lib/time.model.ts";

export function SharedClip() {
  const { token = "" } = useParams();
  const clip = useQuery({
    queryKey: keys.clip(token),
    retry: false,
    queryFn: () => call(client.GET("/shared/clips/{token}", { params: { path: { token } } })),
  });
  const data = clip.data;
  return (
    <div className="guest guest-clip">
      <header className="guest-bar">
        <a href="/" className="guest-brand" aria-label="Framenotes">
          <Wordmark />
        </a>
        <span className="guest-note">Clip compartido</span>
      </header>
      <main className="clip-stage">
        {clip.isPending ? (
          <div className="clip-loading" role="status" aria-label="Cargando el clip">
            <Skeleton className="clip-video-skeleton" />
            <Skeleton width="50%" height={30} />
          </div>
        ) : null}
        {clip.isError ? (
          <Failure
            error={clip.error}
            title={isNotFound(clip.error) ? "Este clip no está disponible" : "No pudimos abrir el clip"}
            {...(isNotFound(clip.error) ? {} : { onRetry: () => void clip.refetch() })}
          />
        ) : null}
        {data === undefined ? null : (
          <article className="clip-view">
            <div className="clip-frame" style={{ aspectRatio: `${data.width} / ${data.height}` }}>
              <video src={urls.sharedClipVideo(token)} controls playsInline autoPlay={false} preload="metadata" />
            </div>
            <header className="clip-info">
              <h1 className="clip-heading">{data.title}</h1>
              <p className="clip-source">
                De la reunión <strong>{data.meeting.title}</strong>
              </p>
              <p className="clip-facts">
                <span>{formatDate(data.meeting.recorded_at)}</span>
                <span aria-hidden="true">·</span>
                <span>Dura {formatDuration(data.end_ms - data.start_ms)}</span>
                <span aria-hidden="true">·</span>
                <span>
                  Empieza en <TimeChip ms={data.start_ms} />
                </span>
              </p>
            </header>
          </article>
        )}
      </main>
    </div>
  );
}
