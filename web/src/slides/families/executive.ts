import { box, ellipse, emptyPlan, pad, rect, tint } from "@/slides/families/common.ts";
import type { PlanFactory } from "@/slides/types.ts";

const margin = 140;

export const executive: PlanFactory = (layout, theme, { index, total, slots }) => {
  const c = theme.colors;
  const chart = {
    barRadius: 6,
    barGap: 0.42,
    gridDash: "",
    gridWidth: 1.5,
    axisLine: false,
    labelSize: 24,
    lineWidth: 6,
    dots: false,
    valueLabels: true,
    panel: false,
    tickLength: 0,
  };
  const number = {
    key: "number" as const,
    box: box(1560, 1000, 220, 40, 22, { align: "right", anchor: "middle" as const }),
    text: `${pad(index)}  ${pad(total)}`,
  };
  if (layout === "cover") {
    return emptyPlan({
      background: c.background,
      ink: c.text,
      muted: c.muted,
      accent: c.accent,
      chart,
      logo: { x: margin, y: 110, h: 64 },
      shapes: [
        ellipse(1360, -260, 860, 860, c.accent),
        ellipse(1150, 560, 420, 420, tint(c.primary, 0.1)),
        rect(margin, 380, 120, 12, c.accent),
      ],
      boxes: {
        title: box(margin, 420, 1240, 330, 112, { anchor: "top" }),
        subtitle: box(margin, 790, 1100, 140, 40, { anchor: "top" }),
        image: box(1300, 300, 480, 480, 0),
      },
    });
  }
  if (layout === "section" || layout === "closing") {
    return emptyPlan({
      background: c.primary,
      ink: c.on_primary,
      muted: c.on_primary,
      accent: c.accent,
      chart,
      logo: layout === "closing" ? { x: margin, y: 110, h: 64 } : null,
      shapes: [rect(margin, 440, 120, 12, c.accent), ellipse(1420, 540, 760, 760, c.accent, { opacity: 0.9 })],
      boxes: {
        title: box(margin, 490, 1240, 300, 116, { anchor: "top" }),
        subtitle: box(margin, 800, 1100, 100, 40, { anchor: "top" }),
        body: box(margin, 920, 1100, 110, 32, { anchor: "top" }),
        icon: box(1560, 740, 200, 200, 0),
      },
    });
  }
  const base = emptyPlan({
    background: c.background,
    ink: c.text,
    muted: c.muted,
    accent: c.accent,
    chart,
    extras: [number],
  });
  base.free = box(margin, 900, 1640, 80, 26);
  base.shapes.push(rect(margin, 84, 64, 8, c.accent));
  base.boxes.title = box(margin, 110, 1640, 130, 56, { anchor: "top" });
  switch (layout) {
    case "title_text": {
      base.shapes.push(rect(1360, 0, 560, 1080, c.surface));
      base.boxes.body = box(margin, 300, 1100, 640, 40, { anchor: "top" });
      if (slots.has("icon")) {
        base.boxes.icon = box(1480, 400, 320, 320, 0);
      } else {
        base.shapes.push(ellipse(1480, 400, 320, 320, c.accent, { opacity: 0.16 }));
      }
      base.extras = [];
      base.extras.push({
        key: "number",
        box: box(1480, 760, 320, 160, 120, { align: "center", anchor: "middle" }),
        text: pad(index),
      });
      break;
    }
    case "two_columns":
      base.shapes.push(rect(margin, 300, 780, 3, c.text), rect(1000, 300, 780, 3, c.text));
      base.boxes.left = box(margin, 330, 780, 610, 46, { anchor: "middle", statSize: 180 });
      base.boxes.right = box(1000, 330, 780, 610, 46, { anchor: "middle", statSize: 180 });
      break;
    case "chart":
      base.boxes.chart = box(margin, 280, 1640, 640, 24);
      base.boxes.caption = box(margin, 930, 1400, 60, 26, { anchor: "middle" });
      break;
    case "stat": {
      const withBody = slots.has("body");
      base.boxes.stat = box(margin, 280, withBody ? 1000 : 1640, 660, 280, { anchor: "middle" });
      if (withBody) {
        base.shapes.push(rect(1240, 340, 3, 540, c.accent));
        base.boxes.body = box(1290, 280, 490, 660, 38, { anchor: "middle" });
      }
      break;
    }
    case "table":
      base.boxes.table = box(margin, 290, 1640, 620, 36, { anchor: "middle" });
      base.boxes.caption = box(margin, 930, 1400, 60, 26, { anchor: "middle" });
      break;
    case "quote":
      base.shapes.length = 0;
      base.shapes.push(rect(margin, 250, 12, 580, c.accent));
      base.boxes.quote = box(margin + 80, 250, 1500, 580, 64, { anchor: "middle" });
      base.boxes.icon = box(1620, 740, 140, 140, 0);
      break;
    case "image":
      base.shapes.length = 0;
      base.extras = [];
      base.shapes.push(rect(margin, 84, 64, 8, c.accent));
      base.boxes.title = box(margin, 110, 700, 500, 56, { anchor: "top" });
      base.boxes.image = box(960, 0, 960, 1080, 0);
      base.boxes.caption = box(margin, 860, 700, 120, 26, { anchor: "bottom" });
      break;
    default:
      break;
  }
  return base;
};
