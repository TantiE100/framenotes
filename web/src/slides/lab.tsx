import "@/app/tokens.css";
import "@/app/base.css";
import "@/components/components.css";
import "@/slides/slides.css";
import { StrictMode, useEffect, useState } from "react";
import { createRoot } from "react-dom/client";
import type { Family } from "@/lib/types.ts";
import { SlideEnvContext } from "@/slides/env.ts";
import { loadThemeFonts } from "@/slides/fonts.ts";
import { SlideView } from "@/slides/Slide.tsx";
import { labSlide, layouts, type Variant } from "@/slides/sample.ts";
import { themes } from "@/test/themes.ts";

const params = new URLSearchParams(window.location.search);
const family = (params.get("family") ?? "executive") as Family;
const variant = (params.get("variant") ?? "short") as Variant;
const only = params.get("layout");
const animate = params.get("animate") === "1";

const env = {
  imageUrl: (assetId: number) =>
    `data:image/svg+xml;utf8,${encodeURIComponent(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 160 90"><rect width="160" height="90" fill="hsl(${(assetId * 47) % 360} 40% 70%)"/><circle cx="110" cy="30" r="18" fill="hsl(${(assetId * 47 + 40) % 360} 60% 90%)"/><path d="M0 90 L50 40 L90 70 L120 50 L160 90 Z" fill="hsl(${(assetId * 47) % 360} 40% 40%)"/></svg>`)}`,
};

function Lab() {
  const [ready, setReady] = useState(false);
  const theme = themes[family];
  useEffect(() => {
    void loadThemeFonts(theme).then(() => setReady(true));
  }, [theme]);
  if (!ready) {
    return null;
  }
  const chosen = only === null ? layouts : layouts.filter((layout) => layout === only);
  return (
    <SlideEnvContext.Provider value={env}>
      <div
        data-lab-ready
        style={{
          display: "grid",
          gridTemplateColumns: only === null ? "repeat(2, 960px)" : "1920px",
          gap: 24,
          padding: 24,
          background: "#888",
        }}
      >
        {chosen.map((layout, position) => (
          <div key={layout} data-layout-cell={layout} style={{ width: only === null ? 960 : 1920 }}>
            <SlideView
              slide={labSlide(layout, variant, position + 1)}
              theme={theme}
              index={position + 3}
              total={12}
              deckTitle="Resultados de ventas 2026"
              animate={animate}
            />
          </div>
        ))}
      </div>
    </SlideEnvContext.Provider>
  );
}

const root = document.getElementById("root");
if (root !== null) {
  createRoot(root).render(
    <StrictMode>
      <Lab />
    </StrictMode>,
  );
}
