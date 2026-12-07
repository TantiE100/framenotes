import { computed, DestroyRef, effect, inject, untracked } from "@angular/core";

export const POLL_INTERVAL_MS = 2000;

export function poll(active: () => boolean, tick: () => void): void {
  const on = computed(active);
  let timer: ReturnType<typeof setInterval> | undefined;
  const stop = () => {
    if (timer !== undefined) {
      clearInterval(timer);
      timer = undefined;
    }
  };
  effect(() => {
    const running = on();
    untracked(() => {
      stop();
      if (running) {
        timer = setInterval(tick, POLL_INTERVAL_MS);
      }
    });
  });
  inject(DestroyRef).onDestroy(stop);
}
