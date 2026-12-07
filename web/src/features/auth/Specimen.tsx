import { Check } from "lucide-react";
import { useEffect, useState } from "react";
import { specimenPrompt, specimenSlides, specimenSteps, specimenTheme } from "@/features/auth/specimen.model.ts";
import type { Slide } from "@/lib/types.ts";
import { SlideProvider, useThemeFonts } from "@/slides/provider.tsx";
import { SlideView } from "@/slides/Slide.tsx";

const tick = 1000;
const firstSlide = specimenSlides[0] as Slide;
const noImages = () => null;

export function Specimen() {
  const ready = useThemeFonts(specimenTheme);
  const [step, setStep] = useState(0);
  useEffect(() => {
    const total = specimenSteps.length + specimenSlides.length + 3;
    const timer = window.setInterval(() => setStep((current) => (current + 1) % (total + 2)), tick);
    return () => window.clearInterval(timer);
  }, []);
  const stepsShown = Math.min(step, specimenSteps.length);
  const slidesShown = Math.max(0, Math.min(step - specimenSteps.length, specimenSlides.length));
  const current = Math.max(0, slidesShown - 1);
  return (
    <div className="specimen">
      <p className="specimen-prompt">
        <span className="eyebrow">Pedido</span>
        {specimenPrompt}
      </p>
      <ol className="specimen-steps">
        {specimenSteps.map((label, position) => (
          <li key={label} data-state={position < stepsShown ? "done" : "pending"}>
            <span className="specimen-check">{position < stepsShown ? <Check size={12} /> : null}</span>
            {label}
          </li>
        ))}
      </ol>
      <div className="specimen-stage">
        {ready && slidesShown > 0 ? (
          <SlideProvider imageUrl={noImages}>
            <div className="specimen-slide" key={current}>
              <SlideView
                slide={specimenSlides[current] ?? firstSlide}
                theme={specimenTheme}
                index={current + 1}
                total={specimenSlides.length}
                deckTitle="Resultados de ventas 2026"
                animate
              />
            </div>
          </SlideProvider>
        ) : (
          <div className="specimen-wait" />
        )}
      </div>
      <div className="specimen-strip">
        {specimenSlides.map((entry, position) => (
          <div
            key={entry.id}
            className="specimen-thumb"
            data-shown={position < slidesShown || undefined}
            data-current={position === current && slidesShown > 0 ? "" : undefined}
          >
            {ready && position < slidesShown ? (
              <SlideProvider imageUrl={noImages}>
                <SlideView
                  slide={entry}
                  theme={specimenTheme}
                  index={position + 1}
                  total={specimenSlides.length}
                  deckTitle="Resultados de ventas 2026"
                />
              </SlideProvider>
            ) : null}
          </div>
        ))}
      </div>
    </div>
  );
}
