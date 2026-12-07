import { Menu, MenuContent, MenuItem, MenuTrigger } from "@ui-sdk/react/menu";
import { Captions, Check, Maximize, Pause, Play } from "lucide-react";
import { useCallback, useRef } from "react";
import { Button } from "@/components/Button.tsx";
import { Spinner } from "@/components/Spinner.tsx";
import { Tip } from "@/components/Tip.tsx";
import type { ViewMeeting } from "@/features/meeting/meeting.api.ts";
import { formatRate, playbackRates, skipMs } from "@/features/meeting/player.model.ts";
import { type MeetingSource, urls } from "@/features/meeting/source.model.ts";
import { usePlayer, usePlayerState, usePlayerTime } from "@/features/meeting/usePlayer.tsx";
import { Waveform } from "@/features/meeting/Waveform.tsx";
import { formatClock } from "@/lib/time.model.ts";

type Props = {
  source: MeetingSource;
  meeting: ViewMeeting;
  mediaReady: boolean;
  hasSubtitles: boolean;
  failedMessage?: string | undefined;
};

function ClockLabel({ durationMs }: { durationMs: number }) {
  const now = usePlayerTime();
  return (
    <span className="clock">
      {formatClock(now)} <span className="clock-total">/ {formatClock(durationMs)}</span>
    </span>
  );
}

export function Player({ source, meeting, mediaReady, hasSubtitles, failedMessage }: Props) {
  const player = usePlayer();
  const state = usePlayerState();
  const stage = useRef<HTMLDivElement>(null);
  const attach = useCallback((element: HTMLMediaElement | null) => player.attach(element), [player]);
  const portrait = (meeting.height ?? 0) > (meeting.width ?? 0);

  return (
    <div className="player">
      <div
        className="stage"
        ref={stage}
        data-audio={!meeting.has_video || undefined}
        data-portrait={portrait || undefined}
      >
        {mediaReady && meeting.has_video ? (
          <video
            ref={attach}
            className="stage-video"
            src={urls.media(source)}
            poster={urls.poster(source)}
            preload="metadata"
            playsInline
            onClick={() => player.toggle()}
          >
            {hasSubtitles ? <track kind="subtitles" srcLang="es" label="Español" src={urls.subtitles(source)} /> : null}
          </video>
        ) : null}
        {mediaReady && !meeting.has_video ? (
          <>
            <audio ref={attach} src={urls.media(source)} preload="metadata" />
            <Waveform values={meeting.waveform} durationMs={meeting.duration_ms} className="stage-wave" />
          </>
        ) : null}
        {!mediaReady ? (
          <div className="stage-wait">
            {failedMessage === undefined ? <Spinner /> : null}
            <p>{failedMessage ?? "Preparando el video. Estará aquí en cuanto termine esta etapa."}</p>
          </div>
        ) : null}
        {mediaReady && !state.playing ? (
          <button type="button" className="stage-play" aria-label="Reproducir" onClick={() => player.toggle()}>
            <Play size={28} fill="currentColor" aria-hidden="true" />
          </button>
        ) : null}
      </div>
      <div className="controls">
        <Tip label="Reproducir o pausar (espacio)">
          <Button
            variant="ghost"
            size="icon"
            aria-label={state.playing ? "Pausar" : "Reproducir"}
            disabled={!mediaReady}
            onClick={() => player.toggle()}
          >
            {state.playing ? <Pause size={20} fill="currentColor" /> : <Play size={20} fill="currentColor" />}
          </Button>
        </Tip>
        <Tip label="Retroceder 5 segundos (←)">
          <Button
            variant="ghost"
            size="sm"
            className="skip"
            disabled={!mediaReady}
            onClick={() => player.skip(-skipMs)}
            aria-label="Retroceder 5 segundos"
          >
            −5 s
          </Button>
        </Tip>
        <Tip label="Avanzar 5 segundos (→)">
          <Button
            variant="ghost"
            size="sm"
            className="skip"
            disabled={!mediaReady}
            onClick={() => player.skip(skipMs)}
            aria-label="Avanzar 5 segundos"
          >
            +5 s
          </Button>
        </Tip>
        <ClockLabel durationMs={meeting.duration_ms} />
        <span className="controls-spacer" />
        {hasSubtitles ? (
          <Tip label="Subtítulos (C)">
            <Button
              variant="ghost"
              size="icon"
              aria-label="Subtítulos"
              aria-pressed={state.subtitles}
              data-on={state.subtitles || undefined}
              disabled={!mediaReady || !meeting.has_video}
              onClick={() => player.setSubtitles(!state.subtitles)}
            >
              <Captions size={20} />
            </Button>
          </Tip>
        ) : null}
        <Menu onAction={(value) => player.setRate(Number(value))}>
          <Tip label="Velocidad (< >)">
            <MenuTrigger
              className="button rate"
              data-variant="ghost"
              data-size="sm"
              aria-label={`Velocidad ${formatRate(state.rate)}`}
              disabled={!mediaReady}
            >
              {formatRate(state.rate)}
            </MenuTrigger>
          </Tip>
          <MenuContent side="top" align="end" sideOffset={8}>
            {playbackRates.map((rate) => (
              <MenuItem key={rate} value={String(rate)}>
                <span className="rate-check">
                  {rate === state.rate ? <Check size={14} aria-hidden="true" /> : null}
                </span>
                {formatRate(rate)}
              </MenuItem>
            ))}
          </MenuContent>
        </Menu>
        {meeting.has_video ? (
          <Tip label="Pantalla completa">
            <Button
              variant="ghost"
              size="icon"
              aria-label="Pantalla completa"
              disabled={!mediaReady}
              onClick={() => void stage.current?.requestFullscreen()}
            >
              <Maximize size={18} />
            </Button>
          </Tip>
        ) : null}
      </div>
    </div>
  );
}
