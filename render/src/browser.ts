import { type Browser, chromium } from "playwright-core";
import { slideHeight, slideWidth } from "./config.ts";
import { type Pictures, pictureKey } from "./pptx.ts";
import type { Deck, MeasuredSlide } from "./types.ts";

type Window = {
  renderDeck: (deck: unknown) => Promise<number>;
  measureDeck: () => MeasuredSlide[];
};

export class Renderer {
  private browser: Browser | undefined;

  private readonly origin: string;
  private readonly channel: string | undefined;

  constructor(origin: string, channel: string | undefined) {
    this.origin = origin;
    this.channel = channel;
  }

  async start(): Promise<void> {
    this.browser = await chromium.launch({
      headless: true,
      ...(this.channel === undefined ? {} : { channel: this.channel }),
    });
  }

  async stop(): Promise<void> {
    await this.browser?.close();
  }

  private async open(deck: Deck, scale: number) {
    if (this.browser === undefined) {
      throw new Error("the renderer is not started");
    }
    const page = await this.browser.newPage({
      viewport: { width: slideWidth, height: slideHeight },
      deviceScaleFactor: scale,
    });
    await page.goto(`${this.origin}/render.html`);
    await page.waitForFunction(() => "renderDeck" in window);
    const count = await page.evaluate((input) => (window as unknown as Window).renderDeck(input), deck);
    return { page, count };
  }

  async pdf(deck: Deck): Promise<Uint8Array> {
    const { page } = await this.open(deck, 1);
    try {
      return await page.pdf({
        width: `${slideWidth}px`,
        height: `${slideHeight}px`,
        printBackground: true,
        preferCSSPageSize: true,
      });
    } finally {
      await page.close();
    }
  }

  async measure(deck: Deck): Promise<{ slides: MeasuredSlide[]; pictures: Pictures }> {
    const { page, count } = await this.open(deck, 2);
    try {
      const slides = await page.evaluate(() => (window as unknown as Window).measureDeck());
      const pictures: Pictures = new Map();
      const nodes = page.locator(".slide");
      for (let position = 0; position < count; position += 1) {
        const box = await nodes.nth(position).boundingBox();
        const entry = slides[position];
        if (box === null || entry === undefined) {
          continue;
        }
        for (const [index, item] of entry.items.entries()) {
          if (item.kind !== "picture" || item.rect.w < 1 || item.rect.h < 1) {
            continue;
          }
          const png = await page.screenshot({
            clip: { x: box.x + item.rect.x, y: box.y + item.rect.y, width: item.rect.w, height: item.rect.h },
            fullPage: true,
          });
          pictures.set(pictureKey(position, index), png.toString("base64"));
        }
      }
      return { slides, pictures };
    } finally {
      await page.close();
    }
  }
}
