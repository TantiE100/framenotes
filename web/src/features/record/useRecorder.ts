import { useCallback, useEffect, useRef, useState } from "react";
import {
  levelFromSamples,
  permissionMessage,
  pickMimeType,
  type RecordKind,
  recordingName,
} from "@/features/record/record.model.ts";

export type RecorderPhase = "idle" | "requesting" | "recording";

export type Recorder = {
  phase: RecorderPhase;
  kind: RecordKind | null;
  elapsedMs: number;
  level: number;
  error: string | undefined;
  stream: MediaStream | null;
  start: (kind: RecordKind) => Promise<void>;
  stop: () => void;
};

type Options = { maxDurationMs: number | undefined; onFinish: (file: File, kind: RecordKind) => void };

export function useRecorder({ maxDurationMs, onFinish }: Options): Recorder {
  const [phase, setPhase] = useState<RecorderPhase>("idle");
  const [kind, setKind] = useState<RecordKind | null>(null);
  const [elapsedMs, setElapsedMs] = useState(0);
  const [level, setLevel] = useState(0);
  const [error, setError] = useState<string | undefined>();
  const [stream, setStream] = useState<MediaStream | null>(null);
  const recorder = useRef<MediaRecorder | null>(null);
  const cleanup = useRef<(() => void) | null>(null);
  const finish = useRef(onFinish);
  finish.current = onFinish;
  const limit = useRef(maxDurationMs);
  limit.current = maxDurationMs;

  const stop = useCallback(() => {
    if (recorder.current !== null && recorder.current.state !== "inactive") {
      recorder.current.stop();
    }
  }, []);

  const start = useCallback(
    async (next: RecordKind) => {
      setError(undefined);
      setPhase("requesting");
      const owned: MediaStream[] = [];
      let audioContext: AudioContext | null = null;
      try {
        const mic = await navigator.mediaDevices.getUserMedia({ audio: true, video: next === "camera" });
        owned.push(mic);
        let display: MediaStream | null = null;
        if (next === "screen") {
          display = await navigator.mediaDevices.getDisplayMedia({ video: true, audio: true });
          owned.push(display);
        }
        const videoSource = display ?? mic;
        audioContext = new AudioContext();
        const destination = audioContext.createMediaStreamDestination();
        const analyser = audioContext.createAnalyser();
        analyser.fftSize = 512;
        const merge = audioContext.createGain();
        merge.connect(destination);
        merge.connect(analyser);
        for (const source of [mic, display]) {
          if (source !== null && source.getAudioTracks().length > 0) {
            audioContext.createMediaStreamSource(new MediaStream(source.getAudioTracks())).connect(merge);
          }
        }
        const combined = new MediaStream([...videoSource.getVideoTracks(), ...destination.stream.getAudioTracks()]);
        const mimeType = pickMimeType((type) => MediaRecorder.isTypeSupported(type));
        const media = new MediaRecorder(combined, mimeType === undefined ? {} : { mimeType });
        const chunks: Blob[] = [];
        const startedAt = Date.now();
        const samples = new Uint8Array(analyser.fftSize);
        let frame = 0;
        let last = 0;
        const tick = (now: number) => {
          if (now - last > 70) {
            last = now;
            analyser.getByteTimeDomainData(samples);
            setLevel(levelFromSamples(samples));
            const elapsed = Date.now() - startedAt;
            setElapsedMs(elapsed);
            if (limit.current !== undefined && elapsed >= limit.current) {
              stop();
            }
          }
          frame = window.requestAnimationFrame(tick);
        };
        media.ondataavailable = (event) => {
          if (event.data.size > 0) chunks.push(event.data);
        };
        media.onstop = () => {
          window.cancelAnimationFrame(frame);
          const type = media.mimeType === "" ? (mimeType ?? "video/webm") : media.mimeType;
          const blob = new Blob(chunks, { type });
          cleanup.current?.();
          cleanup.current = null;
          recorder.current = null;
          setPhase("idle");
          setKind(null);
          setStream(null);
          setLevel(0);
          finish.current(new File([blob], recordingName(next, new Date(), type), { type }), next);
        };
        for (const track of videoSource.getVideoTracks()) {
          track.addEventListener("ended", stop);
        }
        cleanup.current = () => {
          window.cancelAnimationFrame(frame);
          for (const entry of owned) {
            for (const track of entry.getTracks()) track.stop();
          }
          void audioContext?.close();
        };
        recorder.current = media;
        media.start(1000);
        setStream(videoSource);
        setKind(next);
        setElapsedMs(0);
        setPhase("recording");
        frame = window.requestAnimationFrame(tick);
      } catch (cause) {
        for (const entry of owned) {
          for (const track of entry.getTracks()) track.stop();
        }
        void audioContext?.close();
        setPhase("idle");
        setError(permissionMessage(cause instanceof DOMException ? cause.name : "", next));
      }
    },
    [stop],
  );

  useEffect(
    () => () => {
      if (recorder.current !== null) {
        recorder.current.onstop = null;
        if (recorder.current.state !== "inactive") recorder.current.stop();
      }
      cleanup.current?.();
    },
    [],
  );

  return { phase, kind, elapsedMs, level, error, stream, start, stop };
}
