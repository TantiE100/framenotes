import { setupServer } from "msw/node";
import { createHandlers, type MockOptions } from "@/test/handlers.ts";

export function createServer(options: Partial<MockOptions> = {}) {
  return setupServer(
    ...createHandlers({ scenario: "rich", signedIn: true, delayMs: 0, failing: [], slowGeneration: false, ...options }),
  );
}
