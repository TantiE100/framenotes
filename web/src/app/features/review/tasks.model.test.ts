import { describe, expect, it } from "vitest";
import type { Task, Verification } from "../../core/contract/types";
import { hasPendingVerification, nextConfirmations, pluralize } from "./tasks.model";

function task(verification: Partial<Verification> | null): Task {
  return {
    id: 1,
    title: "Agrandar el logo",
    at_ms: 1500,
    origin_number: 1,
    status: "open",
    carried: false,
    comment_ids: [12],
    verification:
      verification === null
        ? null
        : {
            id: 4,
            status: "done",
            verdict: "resolved",
            explanation: null,
            confirmation: null,
            confirmed_by: null,
            confirmed_at: null,
            ...verification,
          },
  };
}

describe("hasPendingVerification", () => {
  it("is true while any verification is pending", () => {
    expect(hasPendingVerification([task(null), task({ status: "pending" })])).toBe(true);
  });

  it("is false when none is pending", () => {
    expect(hasPendingVerification([task(null), task({ status: "failed" }), task({ status: "done" })])).toBe(false);
    expect(hasPendingVerification([])).toBe(false);
  });
});

describe("nextConfirmations", () => {
  it("offers both choices before the client decides", () => {
    expect(nextConfirmations(task({})).map((choice) => choice.value)).toEqual(["closed", "reopened"]);
  });

  it("offers the opposite after a decision", () => {
    expect(nextConfirmations(task({ confirmation: "closed" })).map((choice) => choice.value)).toEqual(["reopened"]);
    expect(nextConfirmations(task({ confirmation: "reopened" })).map((choice) => choice.value)).toEqual(["closed"]);
  });
});

describe("pluralize", () => {
  it("uses the singular only for one", () => {
    expect(pluralize(1, "comentario", "comentarios")).toBe("1 comentario");
    expect(pluralize(0, "comentario", "comentarios")).toBe("0 comentarios");
    expect(pluralize(2, "tarea", "tareas")).toBe("2 tareas");
  });
});
