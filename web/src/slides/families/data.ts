import { box, emptyPlan, pad, rect, tint } from "@/slides/families/common.ts";
import type { Plan, PlanFactory, Shape } from "@/slides/types.ts";

const margin = 80;

function bars(x: number, y: number, fill: string, accent: string): Shape[] {
  const heights = [120, 200, 160, 280, 360, 440];
  return heights.map((height, position) =>
    rect(x + position * 96, y - height, 64, height, position === heights.length - 1 ? accent : fill, {
      opacity: position === heights.length - 1 ? 1 : 0.5,
    }),
  );
}

export const data: PlanFactory = (layout, theme, { index, total, deckTitle, slots }) => {
  const c = theme.colors;
  const chart = {
    barRadius: 0,
    barGap: 0.22,
    gridDash: "4 6",
    gridWidth: 1.5,
    axisLine: true,
    labelSize: 22,
    lineWidth: 4,
    dots: true,
    valueLabels: false,
    panel: true,
    tickLength: 10,
  };
  if (layout === "cover" || layout === "closing" || layout === "section") {
    const closing = layout === "closing";
    const section = layout === "section";
    const plan: Plan = emptyPlan({
      background: c.primary,
      ink: c.on_primary,
      muted: c.on_primary,
      accent: c.accent,
      chart,
      backdrop: "grid",
      logo: { x: margin + 40, y: 120, h: 64 },
      shapes: [
        rect(margin + 40, 290, 6, 360, c.accent),
        ...(section ? [] : bars(1180, 820, c.on_primary, c.accent)),
        rect(margin, 984, 1760, 2, c.on_primary, { opacity: 0.35 }),
      ],
      boxes: {
        title: box(margin + 90, 290, section ? 1500 : 1040, 360, section ? 108 : 100, { anchor: "top" }),
        subtitle: box(margin + 90, 690, 1040, 90, 36, { anchor: "top" }),
        body: box(margin + 90, closing ? 800 : 720, 1040, 150, 30, { anchor: "top" }),
        image: box(1240, 120, 560, 560, 0),
        icon: box(1560, 700, 200, 200, 0),
      },
      extras: [
        { key: "deck", box: box(margin, 1004, 1200, 40, 20, { anchor: "middle" }), text: deckTitle },
        {
          key: "number",
          box: box(1520, 1004, 320, 40, 20, { align: "right", anchor: "middle" }),
          text: `${pad(index)} / ${pad(total)}`,
        },
      ],
    });
    return plan;
  }
  const base = emptyPlan({
    background: tint(c.primary, 0.04),
    ink: c.text,
    muted: c.muted,
    accent: c.accent,
    chart,
    backdrop: "dots",
    extras: [
      { key: "deck", box: box(margin, 22, 1200, 36, 20, { anchor: "middle" }), text: deckTitle },
      {
        key: "number",
        box: box(1520, 22, 320, 36, 20, { align: "right", anchor: "middle" }),
        text: `${pad(index)} / ${pad(total)}`,
      },
    ],
  });
  base.shapes.push(rect(margin, 64, 1760, 2, c.text), rect(margin, 64, 160, 6, c.accent));
  base.boxes.title = box(margin, 90, 1760, 120, 48, { anchor: "middle" });
  base.free = box(margin, 990, 1760, 60, 24);
  const panel = (x: number, y: number, w: number, h: number) =>
    rect(x, y, w, h, "#FFFFFF", { stroke: c.grid, strokeWidth: 2 });
  switch (layout) {
    case "title_text": {
      const withIcon = slots.has("icon");
      base.shapes.push(panel(margin, 230, withIcon ? 1140 : 1760, 740));
      base.boxes.body = box(margin + 48, 270, withIcon ? 1044 : 1664, 660, 46, { anchor: "middle" });
      if (withIcon) {
        base.shapes.push(panel(1260, 230, 580, 740));
        base.boxes.icon = box(1380, 420, 340, 340, 0);
      }
      break;
    }
    case "two_columns":
      base.shapes.push(panel(margin, 230, 860, 740), panel(980, 230, 860, 740));
      base.boxes.left = box(margin + 32, 262, 796, 676, 40, { anchor: "middle", statSize: 170 });
      base.boxes.right = box(1012, 262, 796, 676, 40, { anchor: "middle", statSize: 170 });
      break;
    case "chart":
      base.boxes.chart = box(margin, 230, 1760, 700, 22);
      base.boxes.caption = box(margin, 934, 1760, 56, 24, { anchor: "middle" });
      break;
    case "stat": {
      const withBody = slots.has("body");
      base.shapes.push(panel(margin, 230, withBody ? 1100 : 1760, 740));
      base.boxes.stat = box(margin + 48, 262, withBody ? 1004 : 1664, 676, 280, { anchor: "middle" });
      if (withBody) {
        base.shapes.push(panel(1220, 230, 620, 740));
        base.boxes.body = box(1252, 262, 556, 676, 34, { anchor: "middle" });
      }
      break;
    }
    case "table":
      base.shapes.push(panel(margin, 230, 1760, 700));
      base.boxes.table = box(margin + 32, 262, 1696, 636, 32, { anchor: "middle" });
      base.boxes.caption = box(margin, 934, 1760, 56, 24, { anchor: "middle" });
      break;
    case "quote":
      base.shapes.length = 0;
      base.shapes.push(
        rect(margin, 64, 1760, 2, c.text),
        rect(margin, 64, 160, 6, c.accent),
        panel(240, 250, 1440, 560),
      );
      base.shapes.push(rect(240, 250, 14, 560, c.accent));
      base.boxes.quote = box(320, 270, 1300, 520, 56, { anchor: "middle" });
      base.boxes.icon = box(1540, 840, 140, 140, 0);
      base.boxes.title = box(margin, 90, 1760, 120, 48, { anchor: "middle" });
      break;
    case "image":
      base.shapes.push(panel(margin, 230, 1760, 700));
      base.boxes.image = box(margin + 16, 246, 1728, 668, 0);
      base.boxes.caption = box(margin, 934, 1760, 56, 24, { anchor: "middle" });
      break;
    default:
      break;
  }
  return base;
};
