import { setupServer } from "msw/node";
import type { Scenario } from "@/test/data.ts";
import { createHandlers, createMock, type Mock } from "@/test/handlers.ts";

export let mock: Mock = createMock("rich", true);

export function resetMock(scenario: Scenario = "rich", signedIn = true): Mock {
  mock = createMock(scenario, signedIn);
  return mock;
}

export const server = setupServer(...createHandlers(() => mock));
