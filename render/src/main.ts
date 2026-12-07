import { Renderer } from "./browser.ts";
import { loadConfig } from "./config.ts";
import { createRenderServer } from "./server.ts";

const config = loadConfig();
const origin = `http://127.0.0.1:${config.port}`;
const renderer = new Renderer(origin, config.channel);
await renderer.start();
const server = createRenderServer(renderer, config.pageDir);
server.listen(config.port, "0.0.0.0", () => console.info(`render listening on ${config.port}`));

async function shutdown() {
  server.close();
  await renderer.stop();
  process.exit(0);
}

process.on("SIGTERM", () => void shutdown());
process.on("SIGINT", () => void shutdown());
