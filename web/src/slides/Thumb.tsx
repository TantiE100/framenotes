import { memo } from "react";
import type { Slide, Theme } from "@/lib/types.ts";
import { SlideView } from "@/slides/Slide.tsx";

type Props = { slide: Slide; theme: Theme; index: number; total: number; deckTitle: string };

export const Thumb = memo(function Thumb({ slide, theme, index, total, deckTitle }: Props) {
  return (
    <div className="thumb-frame">
      <SlideView slide={slide} theme={theme} index={index} total={total} deckTitle={deckTitle} />
    </div>
  );
});
