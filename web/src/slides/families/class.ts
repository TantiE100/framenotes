import { box, ellipse, emptyPlan, pad, rect, tint } from "@/slides/families/common.ts";
import type { PlanFactory } from "@/slides/types.ts";

const margin = 100;

export const classroom: PlanFactory = (layout, theme, { index, slots }) => {
  const c = theme.colors;
  const [first, second, third] = [
    theme.palette[0] ?? c.primary,
    theme.palette[1] ?? c.accent,
    theme.palette[2] ?? c.accent,
  ];
  const chart = {
    barRadius: 14,
    barGap: 0.36,
    gridDash: "2 10",
    gridWidth: 3,
    axisLine: false,
    labelSize: 26,
    lineWidth: 9,
    dots: true,
    valueLabels: true,
    panel: false,
    tickLength: 0,
  };
  if (layout === "cover") {
    return emptyPlan({
      background: c.background,
      ink: c.text,
      muted: c.muted,
      accent: c.accent,
      chart,
      logo: { x: margin, y: 90, h: 72 },
      shapes: [
        ellipse(1240, -170, 860, 860, c.primary),
        ellipse(1560, 560, 520, 520, c.accent),
        ellipse(1180, 700, 240, 240, third),
        ellipse(1090, 90, 120, 120, second),
      ],
      boxes: {
        title: box(margin, 280, 1160, 440, 124, { anchor: "bottom" }),
        subtitle: box(margin, 760, 1100, 160, 46, { anchor: "top" }),
        image: box(1330, 190, 400, 400, 0),
      },
    });
  }
  if (layout === "section" || layout === "closing") {
    const closing = layout === "closing";
    return emptyPlan({
      background: closing ? c.accent : c.primary,
      ink: c.on_primary,
      muted: c.on_primary,
      accent: c.accent,
      chart,
      logo: closing ? { x: margin, y: 90, h: 72 } : null,
      shapes: [
        ellipse(1380, 120, 700, 700, "#FFFFFF", { opacity: 0.14 }),
        ellipse(1560, 640, 420, 420, "#FFFFFF", { opacity: 0.16 }),
        ellipse(1180, 780, 200, 200, third),
      ],
      boxes: {
        title: box(margin + 40, 300, 1240, 400, 124, { anchor: "bottom" }),
        subtitle: box(margin + 40, 740, 1240, 120, 46, { anchor: "top" }),
        body: box(margin + 40, 860, 1240, 130, 34, { anchor: "top" }),
        icon: box(1530, 300, 240, 240, 0),
      },
    });
  }
  if (layout === "quote") {
    return emptyPlan({
      background: c.background,
      ink: c.text,
      muted: c.muted,
      accent: c.primary,
      chart,
      shapes: [
        ellipse(-140, 700, 520, 520, second, { opacity: 0.4 }),
        ellipse(1620, -120, 420, 420, third, { opacity: 0.5 }),
        rect(180, 170, 1560, 740, "#FFFFFF", { radius: 72 }),
        ellipse(220, 130, 130, 130, c.primary),
      ],
      boxes: {
        quote: box(280, 270, 1360, 560, 62, { anchor: "middle" }),
        icon: box(1540, 760, 130, 130, 0),
      },
      extras: [
        {
          key: "mark",
          box: box(240, 140, 90, 110, 120, { align: "center", anchor: "middle", ink: "#FFFFFF" }),
          text: "“",
        },
      ],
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
        box: box(1700, 66, 120, 120, 56, { align: "center", anchor: "middle", ink: c.on_primary }),
        text: pad(index),
      },
    ],
  });
  base.shapes.push(ellipse(1700, 66, 120, 120, c.primary), rect(margin, 214, 180, 16, c.accent, { radius: 8 }));
  base.boxes.title = box(margin, 60, 1520, 150, 72, { anchor: "bottom" });
  base.free = box(margin, 900, 1720, 80, 30);
  const card = (x: number, y: number, w: number, h: number, extra = {}) =>
    rect(x, y, w, h, "#FFFFFF", { radius: 48, ...extra });
  switch (layout) {
    case "title_text": {
      base.boxes.body = box(margin, 300, 1250, 650, 58, { anchor: "middle" });
      base.shapes.push(
        card(1440, 300, 380, 650, { fill: tint(first, 0.12) }),
        ellipse(1500, 740, 130, 130, second, { opacity: 0.8 }),
        ellipse(1650, 800, 90, 90, third),
      );
      base.boxes.icon = box(1500, 380, 260, 260, 0);
      if (!slots.has("icon")) {
        base.shapes.push(ellipse(1500, 380, 260, 260, first, { opacity: 0.25 }));
      }
      break;
    }
    case "two_columns":
      base.shapes.push(
        card(margin, 290, 830, 660),
        rect(margin + 40, 290, 220, 18, first, { radius: 9 }),
        card(990, 290, 830, 660),
        rect(1030, 290, 220, 18, second, { radius: 9 }),
      );
      base.boxes.left = box(margin + 50, 350, 730, 560, 46, { anchor: "middle", statSize: 180 });
      base.boxes.right = box(1040, 350, 730, 560, 46, { anchor: "middle", statSize: 180 });
      break;
    case "chart":
      base.shapes.push(card(margin, 280, 1720, 650));
      base.boxes.chart = box(margin + 32, 306, 1656, 600, 26);
      base.boxes.caption = box(margin, 938, 1720, 60, 30, { anchor: "middle" });
      break;
    case "stat": {
      const withBody = slots.has("body");
      base.shapes.push(card(margin, 290, withBody ? 1060 : 1720, 660, { fill: c.primary }));
      base.boxes.stat = box(margin + 40, 310, withBody ? 980 : 1640, 620, 300, {
        anchor: "middle",
        ink: c.on_primary,
        muted: c.on_primary,
      });
      if (withBody) {
        base.boxes.body = box(1240, 290, 580, 660, 46, { anchor: "middle" });
      }
      break;
    }
    case "table":
      base.shapes.push(card(margin, 280, 1720, 650));
      base.boxes.table = box(margin + 48, 320, 1624, 570, 36, { anchor: "middle" });
      base.boxes.caption = box(margin, 938, 1720, 60, 30, { anchor: "middle" });
      break;
    case "image":
      base.shapes.length = 0;
      base.shapes.push(ellipse(1700, 66, 120, 120, c.primary), rect(margin, 214, 180, 16, c.accent, { radius: 8 }));
      base.boxes.image = box(margin, 280, 1720, 650, 0);
      base.boxes.caption = box(margin, 938, 1720, 60, 30, { anchor: "middle" });
      break;
    default:
      break;
  }
  return base;
};
