import { createContext, type ReactNode, useContext, useEffect, useRef, useSyncExternalStore } from "react";
import { isTypingTarget, playbackRates, skipMs } from "@/features/meeting/player.model.ts";
import { createPlayerStore, type PlayerState, type PlayerStore } from "@/features/meeting/player.store.ts";

const Context = createContext<PlayerStore | null>(null);

export function PlayerProvider({ children, durationMs }: { children: ReactNode; durationMs: number }) {
  const store = useRef<PlayerStore>(null);
  if (store.current === null) {
    store.current = createPlayerStore();
  }
  const current = store.current;
  current.setDuration(durationMs);

  useEffect(() => {
    const handler = (event: KeyboardEvent) => {
      if (event.defaultPrevented || event.metaKey || event.ctrlKey || event.altKey || isTypingTarget(event.target)) {
        return;
      }
      const target = event.target as HTMLElement;
      if (
        event.key === " " &&
        ((target.tagName === "BUTTON" && target.getAttribute("role") !== "tab") || target.tagName === "A")
      ) {
        return;
      }
      if (event.key === " " || event.key.toLowerCase() === "k") {
        event.preventDefault();
        current.toggle();
      } else if (event.key === "ArrowLeft") {
        event.preventDefault();
        current.skip(-skipMs);
      } else if (event.key === "ArrowRight") {
        event.preventDefault();
        current.skip(skipMs);
      } else if (event.key.toLowerCase() === "c") {
        current.setSubtitles(!current.getState().subtitles);
      } else if (event.key === "<" || event.key === ">") {
        const rate = current.getState().rate;
        const index = playbackRates.indexOf(rate as (typeof playbackRates)[number]);
        const next =
          playbackRates[Math.min(playbackRates.length - 1, Math.max(0, index + (event.key === ">" ? 1 : -1)))];
        current.setRate(next ?? 1);
      }
    };
    window.addEventListener("keydown", handler);
    return () => window.removeEventListener("keydown", handler);
  }, [current]);

  return <Context value={current}>{children}</Context>;
}

export function usePlayer(): PlayerStore {
  const value = useContext(Context);
  if (value === null) {
    throw new Error("usePlayer needs PlayerProvider");
  }
  return value;
}

export function usePlayerState(): PlayerState {
  const player = usePlayer();
  return useSyncExternalStore(player.subscribeState, player.getState);
}

export function usePlayerTime(): number {
  const player = usePlayer();
  return useSyncExternalStore(player.subscribeTime, player.getTime);
}

export function useTimeEffect(listener: (ms: number) => void) {
  const player = usePlayer();
  const ref = useRef(listener);
  ref.current = listener;
  useEffect(() => {
    const run = () => ref.current(player.getTime());
    run();
    return player.subscribeTime(run);
  }, [player]);
}

export function usePlayerSelect<T>(selector: (ms: number) => T): T {
  const player = usePlayer();
  return useSyncExternalStore(player.subscribeTime, () => selector(player.getTime()));
}
