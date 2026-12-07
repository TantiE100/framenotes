import { render } from "@testing-library/react";
import { describe, expect, it } from "vitest";
import { SlideProvider } from "@/slides/provider.tsx";
import { SlideView } from "@/slides/Slide.tsx";
import { labSlide, layouts, variants } from "@/slides/sample.ts";
import { families, themes } from "@/test/themes.ts";

describe("every layout of every template", () => {
  for (const family of families) {
    for (const layout of layouts) {
      for (const variant of variants) {
        it(`${family} ${layout} ${variant} renders its elements`, () => {
          const slide = labSlide(layout, variant, 1);
          const { container, unmount } = render(
            <SlideProvider imageUrl={() => null}>
              <SlideView slide={slide} theme={themes[family]} index={2} total={5} deckTitle="Presentación" />
            </SlideProvider>,
          );
          expect(container.querySelector(".slide")).not.toBeNull();
          const rendered = container.querySelectorAll(".slide .el[data-id]").length;
          expect(rendered).toBe(slide.elements.length);
          unmount();
        });
      }
    }
  }
});
