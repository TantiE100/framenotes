function required(name: string): string {
  const value = process.env[name];
  if (value === undefined || value === "") {
    throw new Error(`${name} is required`);
  }
  return value;
}

export type Config = { port: number; pageDir: string; channel: string | undefined };

export function loadConfig(): Config {
  const port = Number(required("PORT"));
  if (!Number.isInteger(port) || port <= 0) {
    throw new Error("PORT must be a positive integer");
  }
  return { port, pageDir: required("RENDER_PAGE_DIR"), channel: process.env.CHROMIUM_CHANNEL };
}

export const maxBodyBytes = 60 * 1024 * 1024;
export const jobTimeoutMs = 60_000;
export const concurrentJobs = 2;
export const slideWidth = 1920;
export const slideHeight = 1080;
