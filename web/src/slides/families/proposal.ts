import { box, ellipse, emptyPlan, pad, rect } from "@/slides/families/common.ts";
import type { PlanFactory } from "@/slides/types.ts";

const margin = 100;

export const proposal: PlanFactory = (layout, theme, { index, total, slots }) => {
  const c = theme.colors;
  const dark = c.text;
  const chart = {
    barRadius: 0,
    barGap: 0.28,
    gridDash: "",
    gridWidth: 2.5,
    axisLine: true,
    labelSize: 26,
    lineWidth: 9,
    dots: true,
    valueLabels: true,
    panel: false,
    tickLength: 0,
  };
  if (layout === "cover") {
    return emptyPlan({
      background: c.primary,
      ink: c.on_primary,
      muted: c.on_primary,
      accent: c.accent,
      chart,
      logo: { x: margin, y: 80, h: 64 },
      shapes: [ellipse(1240, -190, 960, 960, c.accent), rect(0, 900, 1920, 180, dark), rect(1500, 700, 420, 200, dark)],
      boxes: {
        title: box(margin, 250, 1320, 570, 148, { anchor: "bottom" }),
        subtitle: box(margin, 920, 1720, 160, 40, { anchor: "middle", ink: "#FFFFFF" }),
        image: box(1300, 120, 520, 520, 0),
      },
    });
  }
  if (layout === "section") {
    return emptyPlan({
      background: dark,
      ink: "#FFFFFF",
      muted: "#FFFFFF",
      accent: c.accent,
      chart,
      shapes: [rect(0, 0, 56, 1080, c.primary), ellipse(1360, 420, 900, 900, c.primary)],
      boxes: {
        title: box(160, 280, 1300, 520, 132, { anchor: "bottom" }),
        subtitle: box(160, 830, 1200, 120, 40, { anchor: "top" }),
        icon: box(1620, 80, 180, 180, 0, { ink: c.accent }),
      },
    });
  }
  if (layout === "closing") {
    return emptyPlan({
      background: c.primary,
      ink: c.on_primary,
      muted: c.on_primary,
      accent: c.accent,
      chart,
      logo: { x: margin, y: 80, h: 64 },
      shapes: [ellipse(1180, 380, 1100, 1100, c.accent), rect(0, 940, 1920, 140, dark)],
      boxes: {
        title: box(margin, 220, 1300, 440, 140, { anchor: "bottom" }),
        subtitle: box(margin, 700, 1300, 110, 42, { anchor: "top" }),
        body: box(margin, 810, 1300, 110, 32, { anchor: "top" }),
      },
    });
  }
  if (layout === "quote") {
    return emptyPlan({
      background: c.accent,
      ink: dark,
      muted: dark,
      accent: c.primary,
      chart,
      shapes: [rect(0, 0, 56, 1080, c.primary)],
      boxes: {
        quote: box(200, 190, 1560, 700, 74, { anchor: "middle" }),
        icon: box(1640, 880, 140, 140, 0, { ink: c.primary }),
      },
      extras: [],
    });
  }
  const base = emptyPlan({
    background: c.background,
    ink: c.text,
    muted: c.muted,
    accent: c.primary,
    chart,
    extras: [
      {
        key: "number",
        box: box(margin, 1004, 400, 50, 30, { anchor: "middle" }),
        text: `${pad(index)} / ${pad(total)}`,
      },
    ],
  });
  base.shapes.push(rect(0, 88, 48, 130, c.primary), rect(0, 1000, 1920, 4, dark));
  base.boxes.title = box(margin, 70, 1720, 160, 80, { anchor: "middle" });
  base.free = box(margin, 900, 1720, 80, 28);
  switch (layout) {
    case "title_text": {
      base.boxes.body = box(margin, 290, 1140, 660, 54, { anchor: "middle" });
      base.shapes.push(rect(1300, 290, 520, 660, c.primary));
      base.boxes.icon = box(1380, 420, 360, 360, 0, { ink: c.on_primary });
      if (!slots.has("icon")) {
        base.shapes.push(ellipse(1400, 410, 340, 340, c.accent));
      }
      break;
    }
    case "two_columns":
      base.shapes.push(
        rect(margin, 290, 830, 660, "#FFFFFF", { stroke: dark, strokeWidth: 4 }),
        rect(margin, 290, 830, 22, c.primary),
        rect(990, 290, 830, 660, "#FFFFFF", { stroke: dark, strokeWidth: 4 }),
        rect(990, 290, 830, 22, c.accent),
      );
      base.boxes.left = box(margin + 44, 350, 742, 560, 42, { anchor: "middle", statSize: 170 });
      base.boxes.right = box(1034, 350, 742, 560, 42, { anchor: "middle", statSize: 170 });
      break;
    case "chart":
      base.shapes.push(rect(margin, 280, 1720, 650, "#FFFFFF", { stroke: dark, strokeWidth: 4 }));
      base.boxes.chart = box(margin + 24, 296, 1672, 620, 26);
      base.boxes.caption = box(margin, 936, 1720, 56, 28, { anchor: "middle" });
      break;
    case "stat": {
      const withBody = slots.has("body");
      base.shapes.push(rect(margin, 290, withBody ? 1100 : 1720, 660, c.primary));
      base.boxes.stat = box(margin + 40, 310, withBody ? 1020 : 1640, 620, 300, {
        anchor: "middle",
        ink: c.on_primary,
        muted: c.on_primary,
      });
      if (withBody) {
        base.boxes.body = box(1280, 290, 540, 660, 42, { anchor: "middle" });
      }
      break;
    }
    case "table":
      base.boxes.table = box(margin, 290, 1720, 620, 36, { anchor: "middle" });
      base.boxes.caption = box(margin, 936, 1720, 56, 28, { anchor: "middle" });
      break;
    case "image":
      base.boxes.image = box(margin, 280, 1720, 650, 0);
      base.boxes.caption = box(margin, 936, 1720, 56, 28, { anchor: "middle" });
      break;
    default:
      break;
  }
  return base;
};
