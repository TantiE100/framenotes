import { clampTime } from "@/features/meeting/player.model.ts";

export type PlayerState = {
  playing: boolean;
  rate: number;
  ready: boolean;
  subtitles: boolean;
  hasTracks: boolean;
};

type Listener = () => void;

export type PlayerStore = {
  attach: (element: HTMLMediaElement | null) => void;
  setDuration: (ms: number) => void;
  getTime: () => number;
  getState: () => PlayerState;
  subscribeState: (listener: Listener) => () => void;
  subscribeTime: (listener: Listener) => () => void;
  seek: (ms: number, options?: { play?: boolean }) => void;
  skip: (deltaMs: number) => void;
  toggle: () => void;
  setRate: (rate: number) => void;
  setSubtitles: (enabled: boolean) => void;
};

export function createPlayerStore(): PlayerStore {
  let element: HTMLMediaElement | null = null;
  let durationMs = 0;
  let pending: { ms: number; play: boolean } | null = null;
  let state: PlayerState = { playing: false, rate: 1, ready: false, subtitles: false, hasTracks: false };
  let time = 0;
  let frame = 0;
  const stateListeners = new Set<Listener>();
  const timeListeners = new Set<Listener>();
  let cleanup: (() => void) | null = null;

  const emitState = (next: Partial<PlayerState>) => {
    const merged = { ...state, ...next };
    if ((Object.keys(merged) as Array<keyof PlayerState>).every((key) => merged[key] === state[key])) {
      return;
    }
    state = merged;
    for (const listener of stateListeners) listener();
  };
  const emitTime = (next: number) => {
    time = next;
    for (const listener of timeListeners) listener();
  };
  const loop = () => {
    if (element !== null) {
      emitTime(element.currentTime * 1000);
    }
    frame = window.requestAnimationFrame(loop);
  };
  const startLoop = () => {
    window.cancelAnimationFrame(frame);
    frame = window.requestAnimationFrame(loop);
  };
  const stopLoop = () => window.cancelAnimationFrame(frame);

  const applySeek = (ms: number, play: boolean) => {
    if (element === null) return;
    element.currentTime = clampTime(ms, durationMs || Number.MAX_SAFE_INTEGER) / 1000;
    emitTime(element.currentTime * 1000);
    if (play) void element.play().catch(() => undefined);
  };

  const applySubtitles = (enabled: boolean) => {
    if (element === null) return;
    for (const track of Array.from(element.textTracks)) {
      track.mode = enabled ? "showing" : "hidden";
    }
  };

  return {
    attach(next) {
      cleanup?.();
      cleanup = null;
      stopLoop();
      element = next;
      if (next === null) {
        emitState({ playing: false, ready: false });
        return;
      }
      const onPlay = () => {
        emitState({ playing: true });
        startLoop();
      };
      const onPause = () => {
        emitState({ playing: false });
        stopLoop();
        emitTime(next.currentTime * 1000);
      };
      const onTime = () => emitTime(next.currentTime * 1000);
      const onReady = () => {
        emitState({ ready: true, hasTracks: next.textTracks.length > 0 });
        applySubtitles(state.subtitles);
        if (pending !== null) {
          const request = pending;
          pending = null;
          applySeek(request.ms, request.play);
        }
      };
      next.addEventListener("play", onPlay);
      next.addEventListener("pause", onPause);
      next.addEventListener("ended", onPause);
      next.addEventListener("seeked", onTime);
      next.addEventListener("timeupdate", onTime);
      next.addEventListener("loadedmetadata", onReady);
      next.addEventListener("canplay", onReady);
      cleanup = () => {
        next.removeEventListener("play", onPlay);
        next.removeEventListener("pause", onPause);
        next.removeEventListener("ended", onPause);
        next.removeEventListener("seeked", onTime);
        next.removeEventListener("timeupdate", onTime);
        next.removeEventListener("loadedmetadata", onReady);
        next.removeEventListener("canplay", onReady);
      };
      next.playbackRate = state.rate;
      if (next.readyState >= 1) onReady();
      if (!next.paused) onPlay();
    },
    setDuration(ms) {
      durationMs = ms;
    },
    getTime: () => time,
    getState: () => state,
    subscribeState(listener) {
      stateListeners.add(listener);
      return () => stateListeners.delete(listener);
    },
    subscribeTime(listener) {
      timeListeners.add(listener);
      return () => timeListeners.delete(listener);
    },
    seek(ms, options) {
      const play = options?.play ?? false;
      if (element === null || element.readyState < 1) {
        pending = { ms, play };
        emitTime(ms);
        return;
      }
      applySeek(ms, play);
    },
    skip(deltaMs) {
      const base = element === null ? time : element.currentTime * 1000;
      applySeek(base + deltaMs, false);
    },
    toggle() {
      if (element === null) return;
      if (element.paused) void element.play().catch(() => undefined);
      else element.pause();
    },
    setRate(rate) {
      if (element !== null) element.playbackRate = rate;
      emitState({ rate });
    },
    setSubtitles(enabled) {
      applySubtitles(enabled);
      emitState({ subtitles: enabled });
    },
  };
}
