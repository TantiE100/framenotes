import { createReadStream, existsSync, statSync } from "node:fs";
import type { IncomingMessage, ServerResponse } from "node:http";
import { dirname, resolve } from "node:path";
import { fileURLToPath } from "node:url";
import type { Plugin } from "vite";

const root = resolve(dirname(fileURLToPath(import.meta.url)), "..");
const mediaDirectory = resolve(root, "e2e/.media");
const workerFile = resolve(root, "node_modules/msw/lib/mockServiceWorker.js");

const files: Array<[RegExp, string, string]> = [
  [/^\/api\/meetings\/(10|15)\/media$/, "audio.m4a", "audio/mp4"],
  [/^\/api\/meetings\/11\/media$/, "vertical.mp4", "video/mp4"],
  [/^\/api\/(shared\/)?meetings\/[^/]+\/media$/, "landscape.mp4", "video/mp4"],
  [/^\/api\/(shared\/clips\/[^/]+|meetings\/\d+\/clips\/\d+)\/video$/, "clip.mp4", "video/mp4"],
];

function serve(request: IncomingMessage, response: ServerResponse, path: string, type: string) {
  const size = statSync(path).size;
  const range = /^bytes=(\d*)-(\d*)$/.exec(request.headers.range ?? "");
  const start = range?.[1] ? Number(range[1]) : 0;
  const end = range?.[2] ? Number(range[2]) : size - 1;
  const partial = range !== null;
  response.writeHead(partial ? 206 : 200, {
    "Content-Type": type,
    "Accept-Ranges": "bytes",
    "Content-Length": end - start + 1,
    ...(partial ? { "Content-Range": `bytes ${start}-${end}/${size}` } : {}),
  });
  createReadStream(path, { start, end }).pipe(response);
}

export function mockMedia(): Plugin {
  return {
    name: "framenotes-mock-media",
    configureServer(server) {
      server.middlewares.use((request, response, next) => {
        const url = new URL(request.url ?? "/", "http://localhost");
        if (url.pathname === "/mockServiceWorker.js") {
          response.writeHead(200, { "Content-Type": "text/javascript", "Service-Worker-Allowed": "/" });
          createReadStream(workerFile).pipe(response);
          return;
        }
        for (const [pattern, name, type] of files) {
          const path = resolve(mediaDirectory, name);
          if (pattern.test(url.pathname) && existsSync(path)) {
            serve(request, response, path, type);
            return;
          }
        }
        next();
      });
    },
  };
}
