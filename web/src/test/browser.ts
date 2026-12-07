import { setupWorker } from "msw/browser";
import { createHandlers, type MockOptions } from "@/test/handlers.ts";
import type { Scenario } from "@/test/world.ts";

function optionsFrom(search: string): MockOptions {
  const params = new URLSearchParams(search);
  const scenario = params.get("mock");
  const picked: Scenario = scenario === "sparse" || scenario === "empty" ? scenario : "rich";
  return {
    scenario: picked,
    signedIn: params.get("auth") !== "out",
    delayMs: Number(params.get("delay") ?? 0),
    failing: (params.get("fail") ?? "").split(",").filter(Boolean),
    slowGeneration: params.get("slow") === "1",
  };
}

export async function startMock(): Promise<void> {
  const worker = setupWorker(...createHandlers(optionsFrom(window.location.search)));
  await worker.start({ quiet: true });
}
