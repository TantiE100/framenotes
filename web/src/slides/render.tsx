import "@/slides/slides.css";
import { createRoot } from "react-dom/client";
import type { Slide, Theme } from "@/lib/types.ts";
import { SlideEnvContext } from "@/slides/env.ts";
import { loadThemeFonts } from "@/slides/fonts.ts";
import { loadIcons } from "@/slides/icons.ts";
import { type MeasuredSlide, measureSlide } from "@/slides/measure.ts";
import { type FitReport, SlideView } from "@/slides/Slide.tsx";
import { slideWidth } from "@/slides/types.ts";

type Deck = { title: string; theme: Theme; slides: Slide[]; images: Record<string, string> };

const reports = new Map<number, FitReport>();

document.documentElement.style.margin = "0";
document.body.style.margin = "0";

const style = document.createElement("style");
style.textContent = "@page { size: 1920px 1080px; margin: 0 } .slide-host { width: 1920px; break-after: page; }";
document.head.append(style);

async function renderDeck(deck: Deck): Promise<number> {
  await Promise.all([loadThemeFonts(deck.theme), loadIcons()]);
  reports.clear();
  const env = { imageUrl: (assetId: number) => deck.images[String(assetId)] ?? null };
  const root = document.getElementById("root");
  if (root === null) {
    throw new Error("the page has no #root");
  }
  const mounted = createRoot(root);
  mounted.render(
    <SlideEnvContext.Provider value={env}>
      {deck.slides.map((slide, position) => (
        <SlideView
          key={slide.id}
          slide={slide}
          theme={deck.theme}
          index={position + 1}
          total={deck.slides.length}
          deckTitle={deck.title}
          onFit={(report) => reports.set(position, report)}
        />
      ))}
    </SlideEnvContext.Provider>,
  );
  await new Promise<void>((resolve) => requestAnimationFrame(() => requestAnimationFrame(() => resolve())));
  await document.fonts.ready;
  await Promise.all([...document.images].map((image) => image.decode().catch(() => undefined)));
  document.body.dataset["ready"] = "true";
  return deck.slides.length;
}

function measureDeck(): MeasuredSlide[] {
  return [...document.querySelectorAll<HTMLElement>(".slide")].map((slide, position) =>
    measureSlide(slide, reports.get(position)?.overflow ?? []),
  );
}

Object.assign(window, { renderDeck, measureDeck, slideWidth });
