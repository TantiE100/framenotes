import type { Page } from "@playwright/test";

export const mocked = process.env["E2E_MOCK"] === "1";

export type Scenario = "rich" | "sparse" | "empty";

export const mockAccount = { email: "lucia@example.com", password: "cuaderno-de-notas" };

export async function open(page: Page, path: string, scenario: Scenario = "rich", extra = ""): Promise<void> {
  const separator = path.includes("?") ? "&" : "?";
  const suffix = mocked ? `${separator}mock=${scenario}${extra}` : "";
  await page.goto(`${path}${suffix}`);
}

export async function settle(page: Page, ms = 600): Promise<void> {
  await page.waitForLoadState("networkidle");
  await page.waitForTimeout(ms);
}
