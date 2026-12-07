import { setupWorker } from "msw/browser";
import type { Scenario } from "@/test/data.ts";
import { type Chaos, createHandlers, createMock, type Mock } from "@/test/handlers.ts";

const storageKey = "framenotes-mock";

type Settings = { scenario: Scenario; signedIn: boolean; chaos: Chaos };

function readSettings(): Settings {
  const params = new URLSearchParams(window.location.search);
  const stored: Partial<Settings> = JSON.parse(window.sessionStorage.getItem(storageKey) ?? "{}");
  const scenario = (params.get("mock") as Scenario | null) ?? stored.scenario ?? "rich";
  const signedIn = params.has("auth") ? params.get("auth") !== "out" : (stored.signedIn ?? true);
  const delayParam = params.get("delay");
  const failParam = params.get("fail");
  const chaos: Chaos = {
    delay: delayParam === null ? (stored.chaos?.delay ?? 0) : Number(delayParam),
    failing: failParam === null ? (stored.chaos?.failing ?? []) : failParam.split(",").filter(Boolean),
  };
  const settings = { scenario, signedIn, chaos };
  window.sessionStorage.setItem(storageKey, JSON.stringify(settings));
  return settings;
}

export async function startMock(): Promise<void> {
  const settings = readSettings();
  const mock: Mock = createMock(settings.scenario, settings.signedIn, settings.chaos);
  const worker = setupWorker(...createHandlers(() => mock));
  await worker.start({ onUnhandledFrame: "bypass", quiet: true });
}
