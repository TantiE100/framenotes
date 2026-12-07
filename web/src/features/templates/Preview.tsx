import type { Layout, Theme } from "@/lib/types.ts";
import { SlideProvider } from "@/slides/provider.tsx";
import { SlideView } from "@/slides/Slide.tsx";
import { labSlide } from "@/slides/sample.ts";

const noImages = () => null;

type Props = { theme: Theme; layout?: Layout; name?: string };

export function Preview({ theme, layout = "title_text", name = "Nombre de la presentación" }: Props) {
  return (
    <div className="preview" aria-hidden="true">
      <SlideProvider imageUrl={noImages}>
        <SlideView slide={labSlide(layout, "short", 1)} theme={theme} index={2} total={8} deckTitle={name} />
      </SlideProvider>
    </div>
  );
}
