import type { Page } from "@playwright/test";

export const mocked = process.env["E2E_MOCK"] === "1";

export type Scenario = "rich" | "sparse" | "empty";

export const mockAccount = { email: "demo@framenotes.local", password: "demo-password" };

export const widths = { phone: 375, desktop: 1440, wide: 2560 } as const;

export const heights = { phone: 812, desktop: 900, wide: 1440 } as const;

export async function open(page: Page, path: string, scenario: Scenario = "rich", extra = ""): Promise<void> {
  const separator = path.includes("?") ? "&" : "?";
  const suffix = mocked ? `${separator}mock=${scenario}${extra}` : "";
  await page.goto(`${path}${suffix}`);
}

export async function settle(page: Page, ms = 700): Promise<void> {
  await page.waitForLoadState("networkidle");
  await page.evaluate(() => document.fonts.ready);
  await page.waitForTimeout(ms);
}

export async function resize(page: Page, size: keyof typeof widths, height?: number): Promise<void> {
  await page.setViewportSize({ width: widths[size], height: height ?? heights[size] });
}

export async function shot(page: Page, name: string, fullPage = false): Promise<void> {
  const path = `e2e/screenshots/${name}.png`;
  if (!fullPage) {
    await page.screenshot({ path });
    return;
  }
  const original = page.viewportSize();
  const height = await page.evaluate(() => {
    const main = document.querySelector<HTMLElement>(".main");
    return Math.max(document.documentElement.scrollHeight, main?.scrollHeight ?? 0);
  });
  if (original === null || height <= original.height) {
    await page.screenshot({ path });
    return;
  }
  await page.setViewportSize({ width: original.width, height: Math.min(height + 2, 6000) });
  await page.waitForTimeout(400);
  await page.screenshot({ path });
  await page.setViewportSize(original);
}

export async function gaps(page: Page): Promise<string[]> {
  return page.evaluate(() => {
    const issues: string[] = [];
    const width = document.documentElement.clientWidth;
    if (document.documentElement.scrollWidth > width + 1) {
      issues.push(`horizontal overflow: ${document.documentElement.scrollWidth} > ${width}`);
    }
    for (const node of document.querySelectorAll<HTMLElement>("button, a, h1, h2, h3, input, select")) {
      if (node.closest(".film, .picker, .data-preview, .history-list") !== null) {
        continue;
      }
      const rect = node.getBoundingClientRect();
      if (rect.width > 0 && (rect.right > width + 1 || rect.left < -1)) {
        issues.push(`outside viewport: ${node.tagName.toLowerCase()} ${(node.textContent ?? "").trim().slice(0, 30)}`);
      }
    }
    return issues;
  });
}
