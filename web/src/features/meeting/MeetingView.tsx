import { useQueryClient } from "@tanstack/react-query";
import { Tabs, TabsList, TabsPanel, TabsTab } from "@ui-sdk/react/tabs";
import { type ReactNode, useCallback, useEffect, useMemo, useRef, useState } from "react";
import { useSearchParams } from "react-router";
import { Skeleton } from "@/components/Skeleton.tsx";
import { Failure } from "@/components/States.tsx";
import { MeetingAsk } from "@/features/ask/MeetingAsk.tsx";
import { ClipCreate } from "@/features/clips/ClipCreate.tsx";
import { Clips } from "@/features/clips/Clips.tsx";
import { useClips } from "@/features/clips/clips.api.ts";
import { MeetingContext, type MeetingContextValue } from "@/features/meeting/context.tsx";
import {
  useMeeting,
  useNotes,
  useScenes,
  useSpeakers,
  useTranscript,
  type ViewMeeting,
} from "@/features/meeting/meeting.api.ts";
import { stageDone } from "@/features/meeting/meeting.model.ts";
import { Player } from "@/features/meeting/Player.tsx";
import { parseSeekParam } from "@/features/meeting/player.model.ts";
import { Scenes } from "@/features/meeting/Scenes.tsx";
import type { MeetingSource } from "@/features/meeting/source.model.ts";
import { Talk } from "@/features/meeting/Talk.tsx";
import { Timeline } from "@/features/meeting/Timeline.tsx";
import { PlayerProvider, usePlayer } from "@/features/meeting/usePlayer.tsx";
import { Notes } from "@/features/notes/Notes.tsx";
import { Transcript } from "@/features/transcript/Transcript.tsx";
import type { Position } from "@/features/transcript/transcript.model.ts";
import { isNotFound } from "@/lib/errors.ts";
import { useMedia } from "@/lib/useMedia.ts";

type TabName = "notes" | "transcript" | "ask" | "clips";

type Props = { source: MeetingSource; head: (meeting: ViewMeeting) => ReactNode; guest?: boolean };

function Loading() {
  return (
    <div className="meeting meeting-loading" role="status" aria-label="Cargando la reunión">
      <div className="watch-main">
        <Skeleton className="stage-skeleton" />
        <Skeleton height={64} />
        <Skeleton height={96} />
      </div>
      <div className="watch-side">
        <Skeleton width="60%" height={34} />
        <Skeleton width="40%" height={16} />
        <Skeleton height={44} />
        {[100, 94, 86, 98, 70].map((width) => (
          <Skeleton key={width} width={`${width}%`} height={18} />
        ))}
      </div>
    </div>
  );
}

function Body({
  source,
  meeting,
  head,
  guest,
}: {
  source: MeetingSource;
  meeting: ViewMeeting;
  head: Props["head"];
  guest: boolean;
}) {
  const player = usePlayer();
  const queryClient = useQueryClient();
  const [params, setParams] = useSearchParams();
  const [tab, setTab] = useState<TabName>("notes");
  const compact = useMedia("(max-width: 1099px)");
  const [clipRange, setClipRange] = useState<{ start: Position; end: Position } | null>(null);
  const seeked = useRef(false);

  const transcript = useTranscript(source, meeting);
  const speakers = useSpeakers(source, meeting);
  const scenes = useScenes(source, meeting);
  const notes = useNotes(source, meeting);
  const owner = meeting.owner;
  const ownerId = source.kind === "owner" ? source.id : 0;
  const clips = useClips(ownerId, !guest && owner !== null);

  const prepared = owner === null || stageDone(owner.stages, "prepare");
  const transcribed = owner === null || stageDone(owner.stages, "transcribe");
  const hasSubtitles = transcribed && meeting.has_speech !== false && meeting.has_video;
  const segments = transcript.data;
  const chapters = notes.data?.chapters ?? [];

  const seek = useCallback((ms: number, options?: { play?: boolean }) => player.seek(ms, options), [player]);

  useEffect(() => {
    const at = parseSeekParam(params.get("t"));
    if (at !== null && prepared && !seeked.current) {
      seeked.current = true;
      player.seek(at);
      const next = new URLSearchParams(params);
      next.delete("t");
      setParams(next, { replace: true });
    }
  }, [params, prepared, player, setParams]);

  const status = owner?.status;
  const previous = useRef(status);
  useEffect(() => {
    if (previous.current === "processing" && status === "ready") {
      void queryClient.invalidateQueries({ queryKey: ["meeting"] });
    }
    previous.current = status;
  }, [status, queryClient]);

  const context = useMemo<MeetingContextValue>(
    () => ({ source, meeting, speakers: speakers.data ?? [], can: owner?.can ?? null, seek }),
    [source, meeting, speakers.data, owner?.can, seek],
  );

  const failedMessage =
    owner?.status === "failed" && !prepared ? "El video no llegó a prepararse. Reintenta el procesamiento." : undefined;
  const clipCount = clips.data?.length ?? 0;

  const extras = (
    <>
      {meeting.has_video ? (
        <Scenes
          source={source}
          scenes={scenes.data ?? []}
          loading={scenes.isPending && prepared && scenes.fetchStatus !== "idle"}
          describing={owner?.status === "processing"}
          pending={owner !== null && owner.status === "processing" && !stageDone(owner.stages, "scenes")}
        />
      ) : null}
      <Talk segments={segments ?? []} />
    </>
  );

  return (
    <MeetingContext value={context}>
      <div className="meeting">
        <div className="watch-main">
          <Player
            source={source}
            meeting={meeting}
            mediaReady={prepared}
            hasSubtitles={hasSubtitles}
            failedMessage={failedMessage}
          />
          <Timeline
            durationMs={meeting.duration_ms}
            waveform={meeting.waveform}
            segments={segments ?? []}
            speakers={meeting.speakers}
            chapters={chapters}
          />
          {compact ? null : extras}
        </div>
        <div className="watch-side">
          {head(meeting)}
          <Tabs value={tab} onValueChange={(value) => setTab(value as TabName)} className="meeting-tabs">
            <TabsList className="tabs-list" aria-label="Contenido de la reunión">
              <TabsTab className="tabs-tab" value="notes">
                Notas
              </TabsTab>
              <TabsTab className="tabs-tab" value="transcript">
                Transcripción
              </TabsTab>
              {guest ? null : (
                <TabsTab className="tabs-tab" value="ask">
                  Preguntar
                </TabsTab>
              )}
              {guest ? null : (
                <TabsTab className="tabs-tab" value="clips">
                  Clips
                  {clipCount > 0 ? <span className="tabs-count">{clipCount}</span> : null}
                </TabsTab>
              )}
            </TabsList>
            <TabsPanel className="tabs-panel" value="notes">
              <Notes
                notes={notes.data}
                loading={notes.isPending && notes.fetchStatus !== "idle"}
                error={notes.error}
                onRetryLoad={() => void notes.refetch()}
              />
              {compact ? <div className="watch-extra">{extras}</div> : null}
            </TabsPanel>
            <TabsPanel className="tabs-panel" value="transcript">
              <Transcript
                segments={segments}
                loading={transcript.isPending && transcript.fetchStatus !== "idle"}
                unavailable={
                  meeting.has_speech === false
                    ? "No se detectó voz en esta grabación."
                    : transcribed
                      ? undefined
                      : "Aparece aquí en cuanto termina la etapa «Transcribiendo»."
                }
                {...(owner?.can.create_clip
                  ? { onCreateClip: (start: Position, end: Position) => setClipRange({ start, end }) }
                  : {})}
              />
            </TabsPanel>
            {guest ? null : (
              <TabsPanel className="tabs-panel" value="ask">
                <MeetingAsk />
              </TabsPanel>
            )}
            {guest ? null : (
              <TabsPanel className="tabs-panel" value="clips">
                <Clips
                  meetingId={ownerId}
                  canCreate={owner?.can.create_clip === true}
                  onSeek={(ms) => seek(ms, { play: true })}
                  onGoTranscript={() => setTab("transcript")}
                />
              </TabsPanel>
            )}
          </Tabs>
        </div>
      </div>
      {segments === undefined || guest ? null : (
        <ClipCreate
          meetingId={ownerId}
          segments={segments}
          initial={clipRange}
          onClose={() => setClipRange(null)}
          onCreated={() => {
            setClipRange(null);
            setTab("clips");
          }}
        />
      )}
    </MeetingContext>
  );
}

export function MeetingView({ source, head, guest = false }: Props) {
  const meeting = useMeeting(source);
  if (meeting.isPending) {
    return <Loading />;
  }
  if (meeting.isError) {
    return (
      <div className="meeting-error">
        <Failure
          error={meeting.error}
          title={isNotFound(meeting.error) ? "Esta reunión no existe" : "No pudimos abrir la reunión"}
          {...(isNotFound(meeting.error) ? {} : { onRetry: () => void meeting.refetch() })}
        />
      </div>
    );
  }
  return (
    <PlayerProvider durationMs={meeting.data.duration_ms}>
      <Body source={source} meeting={meeting.data} head={head} guest={guest} />
    </PlayerProvider>
  );
}
