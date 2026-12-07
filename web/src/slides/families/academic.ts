import { box, ellipse, emptyPlan, pad, rect } from "@/slides/families/common.ts";
import type { PlanFactory } from "@/slides/types.ts";

const margin = 120;

export const academic: PlanFactory = (layout, theme, { index, total, deckTitle, slots }) => {
  const c = theme.colors;
  const chart = {
    barRadius: 0,
    barGap: 0.34,
    gridDash: "",
    gridWidth: 1.5,
    axisLine: true,
    labelSize: 24,
    lineWidth: 5,
    dots: true,
    valueLabels: false,
    panel: false,
    tickLength: 8,
  };
  const frame = (dark: boolean) => ({
    shapes: dark
      ? []
      : [rect(0, 0, 1920, 14, c.primary), rect(0, 0, 240, 14, c.accent), rect(margin, 1000, 1680, 2, c.grid)],
    extras: dark
      ? []
      : [
          {
            key: "deck" as const,
            box: box(margin, 1018, 1200, 36, 22, { anchor: "middle" as const }),
            text: deckTitle,
          },
          {
            key: "number" as const,
            box: box(1560, 1012, 240, 48, 30, { align: "right", anchor: "middle" as const }),
            text: `${pad(index)} / ${pad(total)}`,
          },
        ],
  });
  const title = box(margin, 64, 1680, 150, 62, { anchor: "bottom" });
  const rule = rect(margin, 238, 110, 6, c.accent);

  if (layout === "cover") {
    const wide = slots.has("image") ? 1040 : 1120;
    return emptyPlan({
      background: c.background,
      ink: c.text,
      muted: c.muted,
      accent: c.accent,
      chart,
      logo: { x: margin, y: 96, h: 72 },
      shapes: [
        rect(1260, 0, 660, 1080, c.primary),
        rect(1236, 0, 24, 1080, c.accent),
        ...(slots.has("image")
          ? []
          : [
              ellipse(1360, 280, 460, 460, c.primary, { stroke: c.on_primary, strokeWidth: 3, opacity: 0.35 }),
              ellipse(1440, 360, 300, 300, c.primary, { stroke: c.on_primary, strokeWidth: 3, opacity: 0.5 }),
              ellipse(1520, 440, 140, 140, c.accent),
            ]),
        rect(margin, 292, 130, 8, c.accent),
      ],
      boxes: {
        title: box(margin, 330, wide, 360, 92, { anchor: "bottom" }),
        subtitle: box(margin, 730, wide, 160, 38, { anchor: "top" }),
        image: box(1260, 0, 660, 1080, 0),
      },
    });
  }
  if (layout === "section" || layout === "closing") {
    const closing = layout === "closing";
    return emptyPlan({
      background: c.primary,
      ink: c.on_primary,
      muted: c.on_primary,
      accent: c.accent,
      chart,
      logo: closing ? { x: margin + 40, y: 90, h: 64 } : null,
      shapes: [
        rect(160, closing ? 290 : 330, 140, 8, c.accent),
        rect(0, 0, 24, 1080, c.accent),
        ellipse(1340, 220, 620, 620, c.primary, { stroke: c.on_primary, strokeWidth: 3, opacity: 0.22 }),
        ellipse(1440, 320, 420, 420, c.primary, { stroke: c.on_primary, strokeWidth: 3, opacity: 0.3 }),
      ],
      boxes: {
        title: box(160, closing ? 330 : 370, 1180, closing ? 280 : 340, 96, { anchor: "top" }),
        subtitle: box(160, closing ? 650 : 730, 1180, 110, 38, { anchor: "top" }),
        body: box(160, 800, 1180, 160, 32, { anchor: "top" }),
        icon: box(1500, 380, 260, 260, 0),
      },
    });
  }
  const base = emptyPlan({
    background: c.background,
    ink: c.text,
    muted: c.muted,
    accent: c.accent,
    chart,
    ...frame(false),
  });
  base.shapes.push(rule);
  base.boxes.title = title;
  base.free = box(margin, 900, 1680, 80, 26);
  switch (layout) {
    case "title_text": {
      const withIcon = slots.has("icon");
      base.boxes.body = box(margin, 290, withIcon ? 1320 : 1680, 660, 48, { anchor: "middle" });
      if (withIcon) {
        base.shapes.push(ellipse(1520, 320, 280, 280, c.surface));
        base.boxes.icon = box(1560, 360, 200, 200, 0);
      }
      break;
    }
    case "two_columns":
      base.shapes.push(rect(959, 290, 2, 640, c.grid));
      base.boxes.left = box(margin, 290, 800, 650, 42, { anchor: "middle", statSize: 170 });
      base.boxes.right = box(1000, 290, 800, 650, 42, { anchor: "middle", statSize: 170 });
      break;
    case "chart":
      base.boxes.chart = box(margin, 280, 1680, 640, 24);
      base.boxes.caption = box(margin, 924, 1680, 64, 26, { anchor: "middle" });
      break;
    case "stat": {
      const withBody = slots.has("body");
      base.boxes.stat = box(margin, 290, withBody ? 960 : 1680, 650, 280, { anchor: "middle" });
      if (withBody) {
        base.shapes.push(rect(1140, 330, 2, 560, c.grid));
        base.boxes.body = box(1180, 290, 620, 650, 40, { anchor: "middle" });
      }
      break;
    }
    case "table":
      base.boxes.table = box(margin, 290, 1680, 620, 34, { anchor: "middle" });
      base.boxes.caption = box(margin, 924, 1680, 64, 26, { anchor: "middle" });
      break;
    case "quote":
      base.shapes.length = 0;
      base.shapes.push(
        rect(0, 0, 1920, 14, c.primary),
        rect(0, 0, 240, 14, c.accent),
        rect(margin, 1000, 1680, 2, c.grid),
      );
      base.shapes.push(rect(margin + 120, 250, 8, 560, c.accent));
      base.boxes.quote = box(margin + 190, 250, 1330, 560, 58, { anchor: "middle" });
      base.boxes.icon = box(1560, 800, 160, 160, 0);
      break;
    case "image":
      base.boxes.image = box(margin, 280, 1680, 630, 0);
      base.boxes.caption = box(margin, 924, 1680, 64, 26, { anchor: "middle" });
      break;
    default:
      break;
  }
  return base;
};
