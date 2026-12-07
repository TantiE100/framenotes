import { describe, expect, it } from "vitest";
import { applyRunEvent, applySlideEvent, changedElements } from "@/features/agent/agent.model.ts";
import type { Presentation, Run, Slide } from "@/lib/types.ts";
import { slide, title } from "@/slides/build.ts";

const run: Run = {
  id: 1,
  kind: "chat",
  status: "running",
  text: "",
  steps: [],
  outline: null,
  slide_ids: [],
  applied_preferences: [],
  offer: null,
  confirmation: null,
  suggestions: [],
  failure: null,
  revision_id: null,
  can_undo: false,
  created_at: "2026-12-07T10:00:00Z",
  finished_at: null,
};

describe("applyRunEvent", () => {
  it("appends text and keeps steps ordered by position, updating the same id", () => {
    let next = applyRunEvent(run, { event: "text", data: { text: "Hola " } });
    next = applyRunEvent(next, { event: "text", data: { text: "mundo" } });
    expect(next.text).toBe("Hola mundo");
    next = applyRunEvent(next, {
      event: "step",
      data: { id: 2, position: 2, tool: "update_slide", summary: "b", status: "running", slide_ids: [9], error: null },
    });
    next = applyRunEvent(next, {
      event: "step",
      data: { id: 1, position: 1, tool: "query_data", summary: "a", status: "done", slide_ids: [], error: null },
    });
    next = applyRunEvent(next, {
      event: "step",
      data: { id: 2, position: 2, tool: "update_slide", summary: "b", status: "done", slide_ids: [9], error: null },
    });
    expect(next.steps.map((step) => [step.id, step.status])).toEqual([
      [1, "done"],
      [2, "done"],
    ]);
    expect(next.slide_ids).toEqual([9]);
  });

  it("marks the run failed with its failure on error and replaces everything on snapshot", () => {
    const failed = applyRunEvent(run, {
      event: "error",
      data: { error: "La IA no respondió.", code: "ai_unavailable" },
    });
    expect(failed.status).toBe("failed");
    expect(failed.failure?.error).toBe("La IA no respondió.");
    expect(applyRunEvent(failed, { event: "snapshot", data: run }).status).toBe("running");
  });

  it("closes on done with the final status", () => {
    const done = applyRunEvent(run, {
      event: "done",
      data: { status: "awaiting_confirmation", revision: 4, can_undo: false },
    });
    expect(done.status).toBe("awaiting_confirmation");
  });
});

const base = (slides: Slide[]): Presentation => ({ id: 1, title: "x", revision: 1, slides }) as unknown as Presentation;

describe("applySlideEvent", () => {
  const a = slide(1, 1, "title_text", [title("e1", "A")]);
  const b = slide(2, 2, "title_text", [title("e1", "B")]);

  it("adds a created slide in its position and sets the revision", () => {
    const c = slide(3, 1, "cover", [title("e1", "C")]);
    const next = applySlideEvent(base([a, b]), {
      change: "created",
      slide_id: 3,
      slide: c,
      positions: [
        { slide_id: 3, position: 1 },
        { slide_id: 1, position: 2 },
        { slide_id: 2, position: 3 },
      ],
      revision: 5,
    });
    expect(next.slides.map((entry) => entry.id)).toEqual([3, 1, 2]);
    expect(next.revision).toBe(5);
  });

  it("replaces an updated slide and removes a deleted one", () => {
    const updated = { ...a, notes: "nuevo" };
    let next = applySlideEvent(base([a, b]), {
      change: "updated",
      slide_id: 1,
      slide: updated,
      positions: [
        { slide_id: 1, position: 1 },
        { slide_id: 2, position: 2 },
      ],
      revision: 2,
    });
    expect(next.slides[0]?.notes).toBe("nuevo");
    next = applySlideEvent(next, {
      change: "deleted",
      slide_id: 1,
      slide: null,
      positions: [{ slide_id: 2, position: 1 }],
      revision: 3,
    });
    expect(next.slides.map((entry) => [entry.id, entry.position])).toEqual([[2, 1]]);
  });
});

describe("changedElements", () => {
  it("lists only the elements whose content differs", () => {
    const before = slide(1, 1, "title_text", [title("e1", "A"), title("e2", "B")]);
    const after = slide(1, 1, "title_text", [title("e1", "A"), title("e2", "C")]);
    expect([...changedElements(before, after)]).toEqual(["e2"]);
    expect(changedElements(undefined, after).size).toBe(2);
  });
});
