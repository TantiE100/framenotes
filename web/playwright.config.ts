import { defineConfig } from "@playwright/test";

function required(name: string): string {
  const value = process.env[name];
  if (value === undefined || value === "") {
    throw new Error(`${name} is required to run the browser tests`);
  }
  return value;
}

export default defineConfig({
  testDir: "e2e",
  testMatch: "**/*.spec.ts",
  timeout: 600_000,
  expect: { timeout: 15_000 },
  workers: 1,
  fullyParallel: false,
  reporter: "list",
  outputDir: "test-results",
  use: {
    baseURL: required("E2E_URL"),
    channel: "chrome",
    headless: true,
    locale: "es-BO",
    timezoneId: "America/La_Paz",
    trace: "off",
  },
});
