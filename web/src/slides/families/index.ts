import type { Family, Layout, Theme } from "@/lib/types.ts";
import { academic } from "@/slides/families/academic.ts";
import { classroom } from "@/slides/families/class.ts";
import { data } from "@/slides/families/data.ts";
import { executive } from "@/slides/families/executive.ts";
import { proposal } from "@/slides/families/proposal.ts";
import type { Plan, PlanContext, PlanFactory } from "@/slides/types.ts";

const factories: Record<Family, PlanFactory> = {
  academic,
  executive,
  proposal,
  data,
  class: classroom,
};

export function planFor(theme: Theme, layout: Layout, context: PlanContext): Plan {
  return factories[theme.family](layout, theme, context);
}
