import { execFileSync } from "node:child_process";
import { existsSync, mkdirSync } from "node:fs";
import { join } from "node:path";
import type { Browser, BrowserContext, Locator, Page } from "@playwright/test";

export function required(name: string): string {
  const value = process.env[name];
  if (value === undefined || value === "") {
    throw new Error(`${name} is required to run the browser tests`);
  }
  return value;
}

export const SCREENSHOTS = join(import.meta.dirname, "screenshots");
const MEDIA = join(import.meta.dirname, ".media");

export const DESKTOP = { width: 1440, height: 900 };
export const PHONE = { width: 375, height: 812 };

export async function desktop(browser: Browser): Promise<BrowserContext> {
  return browser.newContext({ viewport: DESKTOP, permissions: ["clipboard-read", "clipboard-write"] });
}

export async function phone(browser: Browser): Promise<BrowserContext> {
  return browser.newContext({ viewport: PHONE, hasTouch: true, isMobile: true, deviceScaleFactor: 2 });
}

export async function shot(page: Page, name: string, fullPage = false): Promise<void> {
  mkdirSync(SCREENSHOTS, { recursive: true });
  await page.waitForTimeout(500);
  await page.screenshot({ path: join(SCREENSHOTS, `${name}.png`), fullPage });
}

export class Console {
  readonly problems: string[] = [];
  private tolerated = 0;

  constructor(label: string, page: Page) {
    page.on("console", (message) => {
      if (message.type() !== "error" && message.type() !== "warning") {
        return;
      }
      const text = `${label}: ${message.type()}: ${message.text()} ${message.location().url}`;
      if (this.tolerated > 0 && /Failed to load resource: the server responded with a status of 4\d\d/.test(text)) {
        return;
      }
      if (/\/api\/auth\/me/.test(message.location().url) && /status of 401/.test(text)) {
        return;
      }
      if (/\/poster$/.test(message.location().url) && /status of 404/.test(text)) {
        return;
      }
      this.problems.push(text);
    });
    page.on("pageerror", (error) => {
      this.problems.push(`${label}: pageerror: ${error.message}`);
    });
  }

  async tolerating<T>(action: () => Promise<T>): Promise<T> {
    this.tolerated += 1;
    try {
      return await action();
    } finally {
      await new Promise((resolve) => setTimeout(resolve, 300));
      this.tolerated -= 1;
    }
  }
}

export interface Point {
  readonly x: number;
  readonly y: number;
}

export async function touchStroke(page: Page, points: readonly Point[]): Promise<void> {
  const session = await page.context().newCDPSession(page);
  const [first, ...rest] = points;
  if (first === undefined) {
    return;
  }
  await session.send("Input.dispatchTouchEvent", { type: "touchStart", touchPoints: [first] });
  for (const point of rest) {
    await session.send("Input.dispatchTouchEvent", { type: "touchMove", touchPoints: [point] });
  }
  await session.send("Input.dispatchTouchEvent", { type: "touchEnd", touchPoints: [] });
  await session.detach();
}

export async function mouseStroke(page: Page, points: readonly Point[]): Promise<void> {
  const [first, ...rest] = points;
  if (first === undefined) {
    return;
  }
  await page.mouse.move(first.x, first.y);
  await page.mouse.down();
  for (const point of rest) {
    await page.mouse.move(point.x, point.y, { steps: 4 });
  }
  await page.mouse.up();
}

export interface Videos {
  readonly horizontal: string;
  readonly second: string;
  readonly vertical: string;
  readonly silent: string;
}

function ffmpeg(args: string[]): void {
  execFileSync("ffmpeg", ["-y", "-loglevel", "error", ...args]);
}

export function videos(): Videos {
  mkdirSync(MEDIA, { recursive: true });
  const vertical = join(MEDIA, "vertical.mp4");
  const silent = join(MEDIA, "silent.mp4");
  if (!existsSync(vertical)) {
    ffmpeg([
      "-f",
      "lavfi",
      "-i",
      "testsrc2=size=720x1280:rate=30:duration=6",
      "-f",
      "lavfi",
      "-i",
      "sine=frequency=440:duration=6",
      "-c:v",
      "libx264",
      "-pix_fmt",
      "yuv420p",
      "-c:a",
      "aac",
      "-shortest",
      vertical,
    ]);
  }
  if (!existsSync(silent)) {
    ffmpeg([
      "-f",
      "lavfi",
      "-i",
      "testsrc2=size=1280x720:rate=24:duration=6",
      "-c:v",
      "libx264",
      "-pix_fmt",
      "yuv420p",
      "-an",
      silent,
    ]);
  }
  return {
    horizontal: required("E2E_V1"),
    second: required("E2E_V2"),
    vertical,
    silent,
  };
}

export async function login(page: Page, email: string, password: string): Promise<void> {
  await page.goto("/login");
  await page.getByLabel("Correo").fill(email);
  await page.getByLabel("Contraseña", { exact: true }).fill(password);
  await page.getByRole("button", { name: "Entrar" }).click();
  await page.waitForURL("**/projects");
}

export async function createProject(page: Page, name: string, client: string): Promise<void> {
  await page.getByRole("button", { name: "Nuevo proyecto" }).first().click();
  await page.getByLabel("Nombre del proyecto").fill(name);
  await page.getByLabel("Cliente").fill(client);
  await page.getByRole("button", { name: "Crear proyecto" }).click();
  await page.waitForURL(/\/projects\/\d+$/);
}

export async function uploadVersion(page: Page, file: string): Promise<void> {
  await page.getByRole("button", { name: "Subir versión" }).first().click();
  const dialog = page.getByRole("dialog", { name: "Subir versión" });
  await dialog.getByLabel("Elegir archivo de video").setInputFiles(file);
  await dialog.getByRole("button", { name: "Subir", exact: true }).click();
  await page.waitForURL(/\/projects\/\d+\/v\/\d+$/);
}

export async function text(locator: Locator): Promise<string> {
  return ((await locator.textContent()) ?? "").trim();
}

export async function timecode(page: Page): Promise<string> {
  return await text(page.locator(".time .now"));
}
