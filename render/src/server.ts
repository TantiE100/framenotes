import { readFile } from "node:fs/promises";
import { createServer, type IncomingMessage, type Server, type ServerResponse } from "node:http";
import { extname, join, normalize } from "node:path";
import type { Renderer } from "./browser.ts";
import { concurrentJobs, jobTimeoutMs, maxBodyBytes } from "./config.ts";
import { Jobs, withTimeout } from "./jobs.ts";
import { stamp } from "./pdf.ts";
import { buildPptx } from "./pptx.ts";
import { type Deck, isDeck } from "./types.ts";

const mime: Record<string, string> = {
  ".html": "text/html; charset=utf-8",
  ".js": "text/javascript",
  ".css": "text/css",
  ".woff2": "font/woff2",
  ".woff": "font/woff",
  ".svg": "image/svg+xml",
  ".json": "application/json",
};

class Rejection extends Error {
  readonly status: number;

  constructor(status: number, message: string) {
    super(message);
    this.status = status;
  }
}

async function readBody(request: IncomingMessage): Promise<unknown> {
  const chunks: Buffer[] = [];
  let size = 0;
  for await (const chunk of request) {
    const buffer = chunk as Buffer;
    size += buffer.length;
    if (size > maxBodyBytes) {
      throw new Rejection(413, "the body is too large");
    }
    chunks.push(buffer);
  }
  try {
    return JSON.parse(Buffer.concat(chunks).toString("utf8"));
  } catch {
    throw new Rejection(400, "the body is not valid JSON");
  }
}

function send(response: ServerResponse, status: number, body: Buffer | string, type: string) {
  response.writeHead(status, { "Content-Type": type, "Cache-Control": "no-store" });
  response.end(body);
}

function fail(response: ServerResponse, status: number, message: string) {
  send(response, status, JSON.stringify({ error: message }), "application/json");
}

async function serveFile(pageDir: string, path: string, response: ServerResponse) {
  const relative = normalize(path === "/" ? "/render.html" : path);
  if (relative.includes("..")) {
    fail(response, 404, "not found");
    return;
  }
  try {
    const body = await readFile(join(pageDir, relative));
    send(response, 200, body, mime[extname(relative)] ?? "application/octet-stream");
  } catch {
    fail(response, 404, "not found");
  }
}

export function createRenderServer(renderer: Renderer, pageDir: string): Server {
  const jobs = new Jobs(concurrentJobs);
  const handle = async (request: IncomingMessage, response: ServerResponse) => {
    const path = new URL(request.url ?? "/", "http://render").pathname;
    if (request.method === "GET" && path === "/health") {
      send(response, 200, JSON.stringify({ status: "ok" }), "application/json");
      return;
    }
    if (request.method === "GET") {
      await serveFile(pageDir, path, response);
      return;
    }
    if (request.method === "POST" && (path === "/pdf" || path === "/pptx")) {
      const body = await readBody(request);
      if (!isDeck(body)) {
        throw new Rejection(400, "the deck is incomplete");
      }
      const deck: Deck = body;
      const result = await jobs.run(() =>
        withTimeout(path === "/pdf" ? makePdf(renderer, deck) : makePptx(renderer, deck), jobTimeoutMs),
      );
      send(
        response,
        200,
        Buffer.from(result),
        path === "/pdf"
          ? "application/pdf"
          : "application/vnd.openxmlformats-officedocument.presentationml.presentation",
      );
      return;
    }
    throw new Rejection(404, "not found");
  };
  return createServer((request, response) => {
    handle(request, response).catch((error: unknown) => {
      const rejection =
        error instanceof Rejection ? error : new Rejection(500, error instanceof Error ? error.message : "failed");
      if (!response.headersSent) {
        fail(response, rejection.status, rejection.message);
      }
    });
  });
}

async function makePdf(renderer: Renderer, deck: Deck): Promise<Uint8Array> {
  return stamp(await renderer.pdf(deck), deck.title, deck.author);
}

async function makePptx(renderer: Renderer, deck: Deck): Promise<Uint8Array> {
  const { slides, pictures } = await renderer.measure(deck);
  return buildPptx(deck, slides, pictures);
}
