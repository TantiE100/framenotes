import { type ReactNode, useEffect, useMemo, useState } from "react";
import type { Theme } from "@/lib/types.ts";
import { SlideEnvContext } from "@/slides/env.ts";
import { loadThemeFonts } from "@/slides/fonts.ts";
import type { SlideEnv } from "@/slides/types.ts";

export function SlideProvider({ imageUrl, children }: { imageUrl: SlideEnv["imageUrl"]; children: ReactNode }) {
  const env = useMemo(() => ({ imageUrl }), [imageUrl]);
  return <SlideEnvContext.Provider value={env}>{children}</SlideEnvContext.Provider>;
}

export function useThemeFonts(theme: Theme): boolean {
  const [ready, setReady] = useState(false);
  useEffect(() => {
    let active = true;
    void loadThemeFonts(theme).then(() => {
      if (active) {
        setReady(true);
      }
    });
    return () => {
      active = false;
    };
  }, [theme]);
  return ready;
}
