import { defineConfig } from "@playwright/test";

function required(name: string): string {
  const value = process.env[name];
  if (value === undefined || value === "") {
    throw new Error(`${name} is required to run the browser tests`);
  }
  return value;
}

const mocked = process.env["E2E_MOCK"] === "1";

export default defineConfig({
  testDir: "e2e",
  testMatch: "**/*.spec.ts",
  timeout: 180_000,
  expect: { timeout: 15_000 },
  workers: 1,
  fullyParallel: false,
  reporter: "list",
  outputDir: "test-results",
  webServer: mocked
    ? { command: "pnpm start --mode mock", url: required("E2E_URL"), reuseExistingServer: true, timeout: 60_000 }
    : undefined,
  use: {
    baseURL: required("E2E_URL"),
    channel: "chrome",
    headless: true,
    locale: "es-BO",
    timezoneId: "America/La_Paz",
    trace: "off",
    actionTimeout: 15_000,
    permissions: ["camera", "microphone"],
    launchOptions: {
      args: [
        "--autoplay-policy=no-user-gesture-required",
        "--use-fake-ui-for-media-stream",
        "--use-fake-device-for-media-stream",
      ],
    },
  },
});
