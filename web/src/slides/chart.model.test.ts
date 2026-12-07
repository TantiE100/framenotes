import { describe, expect, it } from "vitest";
import type { ChartData } from "@/lib/types.ts";
import { buildChart, formatValue, truncate } from "@/slides/chart.model.ts";
import { baseChart } from "@/slides/families/common.ts";

const regions: ChartData = {
  categories: ["Centro", "Norte", "Occidente", "Sur"],
  series: [
    { name: "2025", values: [1067787.73, 1082418.31, 1107583.2, 1089467.64] },
    { name: "2026", values: [1161630.8, 1225417.71, 1187952.4, 1040035.55] },
  ],
  measure_label: "Suma de Total (Bs)",
  source_label: "ventas.xlsx",
};

describe("formatValue", () => {
  it("compacts big numbers and keeps small ones", () => {
    expect(formatValue(1225417, "Bs")).toBe("Bs 1,2 M");
    expect(formatValue(4.5, null)).toBe("4,5");
    expect(formatValue(12, "%")).toBe("12 %");
  });
});

describe("truncate", () => {
  it("cuts long labels with an ellipsis and keeps short ones", () => {
    expect(truncate("Región Norte", 20)).toBe("Región Norte");
    expect(truncate("Distribuidora Norte", 8)).toHaveLength(8);
    expect(truncate("Distribuidora Norte", 8).endsWith("…")).toBe(true);
  });
});

describe("buildChart", () => {
  it("places one bar per category and series inside the plot", () => {
    const model = buildChart(regions, "bar", "Bs", 1680, 600, baseChart);
    if (model.kind !== "bar") {
      throw new Error("expected bars");
    }
    expect(model.bars).toHaveLength(8);
    expect(model.legend).toHaveLength(2);
    for (const bar of model.bars) {
      expect(bar.x).toBeGreaterThanOrEqual(model.plot.x);
      expect(bar.x + bar.w).toBeLessThanOrEqual(model.plot.x + model.plot.w + 0.5);
      expect(bar.y + bar.h).toBeLessThanOrEqual(model.baseline + 1);
    }
    const tallest = model.bars.reduce((a, b) => (b.value > a.value ? b : a));
    expect(tallest.value).toBe(1225417.71);
    expect(tallest.h).toBe(Math.max(...model.bars.map((bar) => bar.h)));
  });

  it("skips null values instead of drawing zero", () => {
    const gap: ChartData = { ...regions, series: [{ name: "2025", values: [10, null, 30, 40] }] };
    const model = buildChart(gap, "bar", null, 800, 400, baseChart);
    if (model.kind !== "bar") {
      throw new Error("expected bars");
    }
    expect(model.bars).toHaveLength(3);
  });

  it("draws lines with a path per series and no path for empty data", () => {
    const model = buildChart(regions, "line", "Bs", 1680, 600, baseChart);
    if (model.kind !== "line") {
      throw new Error("expected lines");
    }
    expect(model.lines).toHaveLength(2);
    expect(model.lines[0]?.path.startsWith("M")).toBe(true);
    const empty = buildChart(
      { ...regions, series: [{ name: "x", values: [null, null, null, null] }] },
      "line",
      null,
      800,
      400,
      baseChart,
    );
    if (empty.kind !== "line") {
      throw new Error("expected lines");
    }
    expect(empty.lines[0]?.path).toBe("");
  });

  it("splits a pie into slices that add up to one hundred percent", () => {
    const share: ChartData = {
      categories: ["A", "B", "C"],
      series: [{ name: "Votos", values: [50, 30, 20] }],
      measure_label: "Votos",
      source_label: "encuesta.csv",
    };
    const model = buildChart(share, "pie", null, 1200, 600, baseChart);
    if (model.kind !== "pie") {
      throw new Error("expected a pie");
    }
    expect(model.slices.map((slice) => slice.percent)).toEqual(["50 %", "30 %", "20 %"]);
  });

  it("puts horizontal bars from the left edge of the plot", () => {
    const model = buildChart(regions, "bar_horizontal", "Bs", 1680, 600, baseChart);
    if (model.kind !== "bar_horizontal") {
      throw new Error("expected horizontal bars");
    }
    expect(model.bars.every((bar) => bar.x >= model.plot.x - 0.5)).toBe(true);
  });

  it("plots scatter points with the first measure as x and the second as y", () => {
    const points: ChartData = {
      categories: ["a", "b"],
      series: [
        { name: "Horas", values: [1, 5] },
        { name: "Nota", values: [40, 90] },
      ],
      measure_label: "Horas y nota",
      source_label: "notas.csv",
    };
    const model = buildChart(points, "scatter", null, 1200, 600, baseChart);
    if (model.kind !== "scatter") {
      throw new Error("expected a scatter");
    }
    const [first, second] = model.points;
    expect(second && first && second.x > first.x && second.y < first.y).toBe(true);
  });
});
