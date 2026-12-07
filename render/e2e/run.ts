import { mkdir, readFile, writeFile } from "node:fs/promises";
import { resolve } from "node:path";
import JSZip from "jszip";
import { PDFDocument } from "pdf-lib";
import { Renderer } from "../src/browser.ts";
import { createRenderServer } from "../src/server.ts";

const port = Number(process.env.PORT);
const pageDir = resolve(process.env.RENDER_PAGE_DIR ?? "");
const base = `http://127.0.0.1:${port}`;
const deck = JSON.parse(await readFile(new URL("./deck.json", import.meta.url), "utf8"));

const renderer = new Renderer(base, process.env.CHROMIUM_CHANNEL);
await renderer.start();
const server = createRenderServer(renderer, pageDir);
await new Promise<void>((done) => server.listen(port, "127.0.0.1", done));

async function post(path: string): Promise<Buffer> {
  const response = await fetch(`${base}${path}`, { method: "POST", body: JSON.stringify(deck) });
  if (!response.ok) {
    throw new Error(`${path} answered ${response.status}: ${await response.text()}`);
  }
  return Buffer.from(await response.arrayBuffer());
}

function check(condition: boolean, message: string) {
  if (!condition) {
    throw new Error(message);
  }
  console.info(`ok  ${message}`);
}

let failed = false;
try {
  await mkdir(new URL("../out/", import.meta.url), { recursive: true });
  const pdf = await post("/pdf");
  const pptx = await post("/pptx");
  await writeFile(new URL("../out/deck.pdf", import.meta.url), pdf);
  await writeFile(new URL("../out/deck.pptx", import.meta.url), pptx);

  const document = await PDFDocument.load(pdf);
  check(document.getPageCount() === deck.slides.length, `the PDF has ${deck.slides.length} pages`);
  check(document.getTitle() === deck.title, "the PDF carries the real title");
  check(document.getAuthor() === deck.author, "the PDF carries the real author");

  const zip = await JSZip.loadAsync(pptx);
  const slides = Object.keys(zip.files).filter((name) => /^ppt\/slides\/slide\d+\.xml$/.test(name));
  check(slides.length === deck.slides.length, `the PPTX has ${deck.slides.length} slides`);
  const first = (await zip.file("ppt/slides/slide1.xml")?.async("string")) ?? "";
  check(first.includes("<a:t>"), "the PPTX texts are editable");
  const notes = Object.keys(zip.files).filter((name) => /^ppt\/notesSlides\/notesSlide\d+\.xml$/.test(name));
  check(notes.length === deck.slides.length, "the PPTX keeps the speaker notes");
  check(
    Object.keys(zip.files).some((name) => name.startsWith("ppt/media/")),
    "the PPTX carries the charts as images",
  );
  const missing = await fetch(`${base}/pdf`, { method: "POST", body: "{}" });
  check(missing.status === 400, "an incomplete deck is rejected with 400");
} catch (error) {
  failed = true;
  console.error(error);
} finally {
  server.close();
  await renderer.stop();
}
process.exit(failed ? 1 : 0);
