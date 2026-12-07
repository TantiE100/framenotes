import { max, min } from "d3-array";
import { scaleBand, scaleLinear } from "d3-scale";
import { arc, area, curveMonotoneX, line, pie } from "d3-shape";
import type { ChartData, ChartType } from "@/lib/types.ts";
import type { ChartStyle } from "@/slides/types.ts";

const compact = new Intl.NumberFormat("es-BO", { notation: "compact", maximumFractionDigits: 1 });
const plain = new Intl.NumberFormat("es-BO", { maximumFractionDigits: 2 });
const percent = new Intl.NumberFormat("es-BO", { maximumFractionDigits: 1 });

export function formatValue(value: number, unit: string | null): string {
  const text = (Math.abs(value) >= 10_000 ? compact.format(value) : plain.format(value)).replaceAll("\u00a0", " ");
  if (unit === null || unit === "") {
    return text;
  }
  return unit === "%" ? `${text} %` : `${unit} ${text}`;
}

export function truncate(label: string, maxChars: number): string {
  if (label.length <= maxChars) {
    return label;
  }
  return `${label.slice(0, Math.max(1, maxChars - 1)).trimEnd()}…`;
}

export type Tick = { position: number; label: string };

export type Legend = { name: string; index: number };

type Frame = { width: number; height: number; plot: { x: number; y: number; w: number; h: number }; legend: Legend[] };

export type BarMark = {
  x: number;
  y: number;
  w: number;
  h: number;
  series: number;
  value: number;
  label: string | null;
  tip: string;
};

export type BarModel = Frame & {
  kind: "bar" | "bar_horizontal";
  valueTicks: Tick[];
  categoryLabels: Array<Tick & { anchor: "start" | "middle" | "end" }>;
  bars: BarMark[];
  baseline: number;
};

export type LineMark = {
  name: string;
  series: number;
  path: string;
  areaPath: string;
  points: Array<{ x: number; y: number; tip: string }>;
};

export type LineModel = Frame & {
  kind: "line" | "area";
  valueTicks: Tick[];
  categoryLabels: Array<Tick & { anchor: "start" | "middle" | "end" }>;
  lines: LineMark[];
  baseline: number;
};

export type PieModel = Frame & {
  kind: "pie";
  cx: number;
  cy: number;
  radius: number;
  slices: Array<{ path: string; series: number; label: string; percent: string; tip: string }>;
};

export type ScatterModel = Frame & {
  kind: "scatter";
  xTicks: Tick[];
  yTicks: Tick[];
  points: Array<{ x: number; y: number; label: string; tip: string }>;
  xTitle: string;
  yTitle: string;
};

export type ChartModel = BarModel | LineModel | PieModel | ScatterModel;

const legendHeight = 52;

function legendOf(data: ChartData, type: ChartType): Legend[] {
  if (type === "pie" || type === "scatter" || data.series.length < 2) {
    return [];
  }
  return data.series.map((series, index) => ({ name: series.name, index }));
}

function numbers(values: Array<number | null>): number[] {
  return values.filter((value): value is number => value !== null);
}

function domainOf(data: ChartData, includeZero: boolean): [number, number] {
  const all = data.series.flatMap((series) => numbers(series.values));
  const high = max(all) ?? 1;
  const low = min(all) ?? 0;
  return [includeZero ? Math.min(0, low) : low, Math.max(high, includeZero ? 0 : high, 1e-9)];
}

function everyNth(count: number, slots: number): number {
  return Math.max(1, Math.ceil(count / Math.max(1, slots)));
}

export function buildChart(
  data: ChartData,
  type: ChartType,
  unit: string | null,
  width: number,
  height: number,
  style: ChartStyle,
): ChartModel {
  const legend = legendOf(data, type);
  const top = legend.length > 0 ? legendHeight : 12;
  const labelSize = style.labelSize;
  if (type === "pie") {
    return pieModel(data, unit, width, height, legend);
  }
  if (type === "scatter") {
    return scatterModel(data, unit, width, height, legend, style, top);
  }
  if (type === "bar_horizontal") {
    return horizontalModel(data, unit, width, height, legend, style, top);
  }
  const [low, high] = domainOf(data, type !== "line");
  const tickLabels = (value: number) => formatValue(value, unit);
  const probe = scaleLinear().domain([low, high]).nice(5);
  const widest = Math.max(...probe.ticks(5).map((value) => tickLabels(value).length), 3);
  const left = Math.round(widest * labelSize * 0.58 + 28);
  const bottom = labelSize + 28;
  const plot = { x: left, y: top + 10, w: width - left - 16, h: height - top - bottom - 10 };
  const y = scaleLinear()
    .domain(probe.domain())
    .range([plot.y + plot.h, plot.y]);
  const valueTicks = y.ticks(5).map((value) => ({ position: y(value), label: tickLabels(value) }));
  const x = scaleBand<number>()
    .domain(data.categories.map((_, index) => index))
    .range([plot.x, plot.x + plot.w])
    .paddingInner(style.barGap)
    .paddingOuter(style.barGap / 2);
  const slotChars = Math.floor(x.step() / (labelSize * 0.55));
  const stride = everyNth(data.categories.length, Math.floor(plot.w / (labelSize * 3.2)));
  const categoryLabels = data.categories
    .map((label, index) => ({
      position: (x(index) ?? 0) + x.bandwidth() / 2,
      label: truncate(label, Math.max(4, slotChars * stride)),
      anchor: "middle" as const,
      index,
    }))
    .filter((entry) => entry.index % stride === 0)
    .map(({ position, label, anchor }) => ({ position, label, anchor }));
  const baseline = y(Math.max(low, Math.min(0, high)));
  if (type === "bar") {
    const count = data.series.length;
    const inner = scaleBand<number>()
      .domain(data.series.map((_, index) => index))
      .range([0, x.bandwidth()])
      .paddingInner(count > 1 ? 0.08 : 0);
    const bars: BarMark[] = [];
    data.categories.forEach((category, categoryIndex) => {
      data.series.forEach((series, seriesIndex) => {
        const value = series.values[categoryIndex];
        if (value === null || value === undefined) {
          return;
        }
        const top0 = y(Math.max(value, 0));
        const bottom0 = y(Math.min(value, 0));
        bars.push({
          x: (x(categoryIndex) ?? 0) + (inner(seriesIndex) ?? 0),
          y: top0,
          w: inner.bandwidth(),
          h: Math.max(1, bottom0 - top0),
          series: seriesIndex,
          value,
          label: formatValue(value, unit),
          tip: `${category} · ${series.name}: ${formatValue(value, unit)}`,
        });
      });
    });
    return { kind: "bar", width, height, plot, legend, valueTicks, categoryLabels, bars, baseline };
  }
  const xs = (index: number) => (x(index) ?? 0) + x.bandwidth() / 2;
  const lineGenerator = line<[number, number | null]>()
    .defined((point) => point[1] !== null)
    .x((point) => xs(point[0]))
    .y((point) => y(point[1] ?? 0))
    .curve(curveMonotoneX);
  const areaGenerator = area<[number, number | null]>()
    .defined((point) => point[1] !== null)
    .x((point) => xs(point[0]))
    .y0(baseline)
    .y1((point) => y(point[1] ?? 0))
    .curve(curveMonotoneX);
  const lines: LineMark[] = data.series.map((series, seriesIndex) => {
    const pairs = series.values.map((value, index) => [index, value] as [number, number | null]);
    return {
      name: series.name,
      series: seriesIndex,
      path: lineGenerator(pairs) ?? "",
      areaPath: areaGenerator(pairs) ?? "",
      points: pairs
        .filter((pair): pair is [number, number] => pair[1] !== null)
        .map(([index, value]) => ({
          x: xs(index),
          y: y(value),
          tip: `${data.categories[index] ?? ""} · ${series.name}: ${formatValue(value, unit)}`,
        })),
    };
  });
  return { kind: type, width, height, plot, legend, valueTicks, categoryLabels, lines, baseline };
}

function horizontalModel(
  data: ChartData,
  unit: string | null,
  width: number,
  height: number,
  legend: Legend[],
  style: ChartStyle,
  top: number,
): BarModel {
  const labelSize = style.labelSize;
  const longest = Math.max(...data.categories.map((label) => label.length), 3);
  const leftChars = Math.min(longest, 22);
  const left = Math.round(leftChars * labelSize * 0.55 + 28);
  const bottom = labelSize + 28;
  const plot = { x: left, y: top + 6, w: width - left - 90, h: height - top - bottom - 6 };
  const [low, high] = domainOf(data, true);
  const x = scaleLinear()
    .domain([low, high])
    .nice(5)
    .range([plot.x, plot.x + plot.w]);
  const y = scaleBand<number>()
    .domain(data.categories.map((_, index) => index))
    .range([plot.y, plot.y + plot.h])
    .paddingInner(style.barGap)
    .paddingOuter(style.barGap / 2);
  const inner = scaleBand<number>()
    .domain(data.series.map((_, index) => index))
    .range([0, y.bandwidth()])
    .paddingInner(data.series.length > 1 ? 0.08 : 0);
  const bars: BarMark[] = [];
  data.categories.forEach((category, categoryIndex) => {
    data.series.forEach((series, seriesIndex) => {
      const value = series.values[categoryIndex];
      if (value === null || value === undefined) {
        return;
      }
      const left0 = x(Math.min(value, 0));
      const right0 = x(Math.max(value, 0));
      bars.push({
        x: left0,
        y: (y(categoryIndex) ?? 0) + (inner(seriesIndex) ?? 0),
        w: Math.max(1, right0 - left0),
        h: inner.bandwidth(),
        series: seriesIndex,
        value,
        label: formatValue(value, unit),
        tip: `${category} · ${series.name}: ${formatValue(value, unit)}`,
      });
    });
  });
  return {
    kind: "bar_horizontal",
    width,
    height,
    plot,
    legend,
    valueTicks: x.ticks(5).map((value) => ({ position: x(value), label: formatValue(value, unit) })),
    categoryLabels: data.categories.map((label, index) => ({
      position: (y(index) ?? 0) + y.bandwidth() / 2,
      label: truncate(label, leftChars),
      anchor: "end" as const,
    })),
    bars,
    baseline: x(Math.max(low, 0)),
  };
}

function pieModel(data: ChartData, unit: string | null, width: number, height: number, _legend: Legend[]): PieModel {
  const series = data.series[0];
  const values = data.categories.map((_, index) => Math.max(0, series?.values[index] ?? 0));
  const total = values.reduce((sum, value) => sum + value, 0) || 1;
  const radius = Math.min(height - 40, width * 0.46) / 2;
  const cx = radius + 24;
  const cy = height / 2;
  const slices = pie<number>()
    .sort(null)
    .value((value) => value)(values);
  const shape = arc<(typeof slices)[number]>().innerRadius(0).outerRadius(radius).padAngle(0.01);
  return {
    kind: "pie",
    width,
    height,
    plot: { x: 0, y: 0, w: width, h: height },
    legend: [],
    cx,
    cy,
    radius,
    slices: slices.map((slice, index) => ({
      path: shape(slice) ?? "",
      series: index,
      label: data.categories[index] ?? "",
      percent: `${percent.format(((values[index] ?? 0) / total) * 100)} %`,
      tip: `${data.categories[index] ?? ""}: ${formatValue(values[index] ?? 0, unit)}`,
    })),
  };
}

function scatterModel(
  data: ChartData,
  unit: string | null,
  width: number,
  height: number,
  legend: Legend[],
  style: ChartStyle,
  top: number,
): ScatterModel {
  const first = data.series[0];
  const second = data.series[1] ?? data.series[0];
  const xs = first?.values ?? [];
  const ys = second?.values ?? [];
  const left = 130;
  const bottom = style.labelSize * 2 + 40;
  const plot = { x: left, y: top + 10, w: width - left - 40, h: height - top - bottom - 10 };
  const xScale = scaleLinear()
    .domain([min(numbers(xs)) ?? 0, max(numbers(xs)) ?? 1])
    .nice(5)
    .range([plot.x, plot.x + plot.w]);
  const yScale = scaleLinear()
    .domain([min(numbers(ys)) ?? 0, max(numbers(ys)) ?? 1])
    .nice(5)
    .range([plot.y + plot.h, plot.y]);
  const points = data.categories.flatMap((label, index) => {
    const xv = xs[index];
    const yv = ys[index];
    if (xv === null || xv === undefined || yv === null || yv === undefined) {
      return [];
    }
    return [
      { x: xScale(xv), y: yScale(yv), label, tip: `${label}: ${formatValue(xv, null)} · ${formatValue(yv, unit)}` },
    ];
  });
  return {
    kind: "scatter",
    width,
    height,
    plot,
    legend,
    xTicks: xScale.ticks(5).map((value) => ({ position: xScale(value), label: formatValue(value, null) })),
    yTicks: yScale.ticks(5).map((value) => ({ position: yScale(value), label: formatValue(value, unit) })),
    points,
    xTitle: first?.name ?? "",
    yTitle: second?.name ?? "",
  };
}
