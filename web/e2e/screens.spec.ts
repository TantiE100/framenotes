import { mkdirSync } from "node:fs";
import { expect, type Page, test } from "@playwright/test";
import { mocked, open, type Scenario, settle } from "./support.ts";

test.skip(!mocked, "the captures need the seeded scenarios of the mock");

const widths = [
  { name: "375", width: 375, height: 812 },
  { name: "1440", width: 1440, height: 900 },
  { name: "2560", width: 2560, height: 1440 },
] as const;

const scenarios: Scenario[] = ["rich", "sparse", "empty"];

type Shot = { name: string; path: string; extra?: string; prepare?: (page: Page) => Promise<void>; only?: Scenario[] };

const screens: Shot[] = [
  { name: "login", path: "/login", extra: "&auth=out" },
  { name: "signup", path: "/signup", extra: "&auth=out" },
  { name: "library", path: "/" },
  { name: "tasks", path: "/tasks" },
  { name: "ask", path: "/ask" },
  { name: "record", path: "/record" },
  { name: "meeting-notes", path: "/m/7", only: ["rich", "sparse"] },
  {
    name: "meeting-transcript",
    path: "/m/7",
    only: ["rich", "sparse"],
    prepare: async (page) => {
      await page.getByRole("tab", { name: "Transcripción" }).click();
    },
  },
  {
    name: "meeting-ask",
    path: "/m/7",
    only: ["rich", "sparse"],
    prepare: async (page) => {
      await page.getByRole("tab", { name: "Preguntar" }).click();
    },
  },
  {
    name: "meeting-clips",
    path: "/m/7",
    only: ["rich", "sparse"],
    prepare: async (page) => {
      await page.getByRole("tab", { name: "Clips" }).click();
    },
  },
  { name: "shared-meeting", path: "/s/revision-demo", extra: "&auth=out", only: ["rich", "sparse"] },
  { name: "shared-clip", path: "/c/clip-demo", extra: "&auth=out", only: ["rich", "sparse"] },
];

const states: Shot[] = [
  { name: "meeting-processing", path: "/m/8" },
  { name: "meeting-audio", path: "/m/10" },
  { name: "meeting-failed", path: "/m/13" },
  { name: "meeting-no-voice", path: "/m/12" },
  { name: "library-loading", path: "/", extra: "&delay=4000" },
  { name: "library-error", path: "/", extra: "&fail=/meetings" },
  { name: "meeting-error", path: "/m/7", extra: "&fail=/meetings/7" },
  { name: "meeting-missing", path: "/m/999" },
  { name: "shared-invalid", path: "/s/no-existe", extra: "&auth=out" },
  { name: "not-found", path: "/ruta-que-no-existe" },
];

mkdirSync("e2e/screenshots", { recursive: true });

for (const viewport of widths) {
  test.describe(`at ${viewport.name}`, () => {
    test.use({ viewport: { width: viewport.width, height: viewport.height } });

    for (const scenario of scenarios) {
      for (const screen of screens) {
        if (screen.only !== undefined && !screen.only.includes(scenario)) continue;
        test(`${screen.name} ${scenario}`, async ({ page }) => {
          const problems: string[] = [];
          page.on("pageerror", (error) => problems.push(error.message));
          await open(page, screen.path, scenario, screen.extra ?? "");
          await settle(page);
          await screen.prepare?.(page);
          await settle(page, 400);
          await page.screenshot({ path: `e2e/screenshots/${screen.name}-${scenario}-${viewport.name}.png` });
          const overflow = await page.evaluate(
            () => document.documentElement.scrollWidth - document.documentElement.clientWidth,
          );
          expect(overflow, "no horizontal scroll").toBeLessThanOrEqual(0);
          expect(problems).toEqual([]);
        });
      }
    }

    for (const state of states) {
      test(`${state.name}`, async ({ page }) => {
        await open(page, state.path, "rich", state.extra ?? "");
        await page.waitForTimeout(state.name === "library-loading" ? 700 : 1500);
        await page.screenshot({ path: `e2e/screenshots/${state.name}-${viewport.name}.png` });
        const overflow = await page.evaluate(
          () => document.documentElement.scrollWidth - document.documentElement.clientWidth,
        );
        expect(overflow, "no horizontal scroll").toBeLessThanOrEqual(0);
      });
    }
  });
}
