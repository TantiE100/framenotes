import { createContext } from "react";
import type { SlideEnv } from "@/slides/types.ts";

export const SlideEnvContext = createContext<SlideEnv>({ imageUrl: () => null });
