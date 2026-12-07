import type { RunEvent } from "@/lib/stream.ts";
import type { Presentation, Run, Slide, SlideEvent } from "@/lib/types.ts";

export function upsertStep(steps: Run["steps"], step: Run["steps"][number]): Run["steps"] {
  const at = steps.findIndex((entry) => entry.id === step.id);
  if (at === -1) {
    return [...steps, step].sort((a, b) => a.position - b.position);
  }
  return steps.map((entry, position) => (position === at ? step : entry));
}

export function applyRunEvent(run: Run, event: RunEvent): Run {
  switch (event.event) {
    case "snapshot":
      return event.data;
    case "text":
      return { ...run, text: run.text + event.data.text };
    case "step":
      return {
        ...run,
        steps: upsertStep(run.steps, event.data),
        slide_ids: [...new Set([...run.slide_ids, ...event.data.slide_ids])],
      };
    case "outline":
      return { ...run, outline: event.data, applied_preferences: event.data.applied_preferences };
    case "offer":
      return { ...run, offer: event.data };
    case "confirmation":
      return { ...run, confirmation: event.data };
    case "suggestions":
      return { ...run, suggestions: event.data.items };
    case "done":
      return { ...run, status: event.data.status, can_undo: event.data.can_undo };
    case "error":
      return { ...run, status: "failed", failure: event.data };
    default:
      return run;
  }
}

export function applySlideEvent(presentation: Presentation, event: SlideEvent): Presentation {
  const order = new Map(event.positions.map((entry) => [entry.slide_id, entry.position]));
  let slides: Slide[];
  if (event.change === "deleted") {
    slides = presentation.slides.filter((slide) => slide.id !== event.slide_id);
  } else if (event.slide === null) {
    slides = presentation.slides;
  } else {
    const incoming = event.slide;
    const exists = presentation.slides.some((slide) => slide.id === incoming.id);
    slides = exists
      ? presentation.slides.map((slide) => (slide.id === incoming.id ? incoming : slide))
      : [...presentation.slides, incoming];
  }
  slides = slides
    .map((slide) => ({ ...slide, position: order.get(slide.id) ?? slide.position }))
    .sort((a, b) => a.position - b.position);
  return { ...presentation, slides, revision: event.revision };
}

export function changedElements(before: Slide | undefined, after: Slide): Set<string> {
  const changed = new Set<string>();
  if (before === undefined) {
    for (const element of after.elements) {
      changed.add(element.id);
    }
    return changed;
  }
  const previous = new Map(before.elements.map((element) => [element.id, JSON.stringify(element)]));
  for (const element of after.elements) {
    if (previous.get(element.id) !== JSON.stringify(element)) {
      changed.add(element.id);
    }
  }
  return changed;
}

export const finishedStatuses: ReadonlySet<Run["status"]> = new Set([
  "completed",
  "cancelled",
  "failed",
  "awaiting_confirmation",
]);

export function isLive(run: Run | null): boolean {
  return run !== null && run.status === "running";
}
