import type { CSSProperties } from "react";
import type { ChartElement, Theme } from "@/lib/types.ts";
import { buildChart, type ChartModel } from "@/slides/chart.model.ts";
import type { ChartStyle } from "@/slides/types.ts";

const sourceHeight = 48;

type Props = {
  element: ChartElement;
  theme: Theme;
  style: ChartStyle;
  width: number;
  height: number;
  ink: string;
  muted: string;
  animate: boolean;
};

function colorOf(theme: Theme, index: number): string {
  return theme.palette[index % theme.palette.length] ?? theme.colors.primary;
}

export function Chart({ element, theme, style, width, height, ink, muted, animate }: Props) {
  const svgHeight = height - sourceHeight;
  const model = buildChart(element.data, element.chart_type, element.unit, width, svgHeight, style);
  return (
    <div className="chart" data-review={element.status === "needs_review" || undefined}>
      <svg
        width={width}
        height={svgHeight}
        viewBox={`0 0 ${width} ${svgHeight}`}
        role="img"
        aria-label={element.data.measure_label}
        data-animate={animate || undefined}
        fontSize={style.labelSize}
      >
        <Marks model={model} theme={theme} style={style} ink={ink} muted={muted} />
      </svg>
      <p className="chart-source" data-part="source">
        {element.data.source_label}
      </p>
    </div>
  );
}

type MarksProps = { model: ChartModel; theme: Theme; style: ChartStyle; ink: string; muted: string };

function Legend({ model, theme, ink, size }: { model: ChartModel; theme: Theme; ink: string; size: number }) {
  let cursor = model.plot.x;
  return (
    <g>
      {model.legend.map((entry) => {
        const x = cursor;
        cursor += entry.name.length * size * 0.55 + size * 2.6;
        return (
          <g key={entry.index} transform={`translate(${x} ${22})`}>
            <rect
              y={-size * 0.4}
              width={size * 0.8}
              height={size * 0.8}
              rx={size * 0.2}
              fill={colorOf(theme, entry.index)}
            />
            <text x={size * 1.2} y={size * 0.34} fill={ink} fontSize={size}>
              {entry.name}
            </text>
          </g>
        );
      })}
    </g>
  );
}

function Marks({ model, theme, style, ink, muted }: MarksProps) {
  const grid = theme.colors.grid;
  const size = style.labelSize;
  const dash = style.gridDash === "" ? undefined : style.gridDash;
  if (model.kind === "pie") {
    const total = model.slices.length;
    const longest = Math.max(...model.slices.map((slice) => slice.label.length));
    const percentX = Math.min(model.width - model.cx * 2 - 80, size * 1.6 + longest * size * 0.6 + size * 3);
    return (
      <g>
        <g transform={`translate(${model.cx} ${model.cy})`}>
          {model.slices.map((slice, index) => (
            <path
              key={slice.label + index}
              d={slice.path}
              fill={colorOf(theme, slice.series)}
              className="mark-slice"
              style={{ "--i": index } as CSSProperties}
            >
              <title>{slice.tip}</title>
            </path>
          ))}
        </g>
        <g transform={`translate(${model.cx * 2 + 40} ${Math.max(20, model.cy - (total * (size * 1.9)) / 2)})`}>
          {model.slices.map((slice, index) => (
            <g key={slice.label + index} transform={`translate(0 ${index * size * 1.9})`}>
              <rect y={-size * 0.5} width={size} height={size} rx={size * 0.2} fill={colorOf(theme, slice.series)} />
              <text x={size * 1.6} y={size * 0.34} fill={ink} fontSize={size}>
                {slice.label}
              </text>
              <text x={percentX} y={size * 0.34} fill={muted} fontSize={size} textAnchor="end">
                {slice.percent}
              </text>
            </g>
          ))}
        </g>
      </g>
    );
  }
  if (model.kind === "scatter") {
    return (
      <g>
        <Legend model={model} theme={theme} ink={ink} size={size} />
        {model.yTicks.map((tick) => (
          <g key={`y${tick.position}`}>
            <line
              x1={model.plot.x}
              x2={model.plot.x + model.plot.w}
              y1={tick.position}
              y2={tick.position}
              stroke={grid}
              strokeWidth={style.gridWidth}
              strokeDasharray={dash}
            />
            <text x={model.plot.x - 14} y={tick.position + size * 0.34} textAnchor="end" fill={muted} fontSize={size}>
              {tick.label}
            </text>
          </g>
        ))}
        {model.xTicks.map((tick) => (
          <text
            key={`x${tick.position}`}
            x={tick.position}
            y={model.plot.y + model.plot.h + size * 1.4}
            textAnchor="middle"
            fill={muted}
            fontSize={size}
          >
            {tick.label}
          </text>
        ))}
        <line
          x1={model.plot.x}
          x2={model.plot.x + model.plot.w}
          y1={model.plot.y + model.plot.h}
          y2={model.plot.y + model.plot.h}
          stroke={ink}
          strokeWidth={style.gridWidth + 0.5}
        />
        <text x={model.plot.x + model.plot.w / 2} y={model.height - 4} textAnchor="middle" fill={ink} fontSize={size}>
          {model.xTitle}
        </text>
        <text
          x={26}
          y={model.plot.y + model.plot.h / 2}
          textAnchor="middle"
          fill={ink}
          fontSize={size}
          transform={`rotate(-90 26 ${model.plot.y + model.plot.h / 2})`}
        >
          {model.yTitle}
        </text>
        {model.points.map((point, index) => (
          <g key={point.label + index} className="mark-point" style={{ "--i": index } as CSSProperties}>
            <circle
              cx={point.x}
              cy={point.y}
              r={size * 0.46}
              fill={colorOf(theme, 0)}
              fillOpacity={0.85}
              stroke={theme.colors.background}
              strokeWidth={2}
            >
              <title>{point.tip}</title>
            </circle>
            {model.points.length <= 12 ? (
              <text x={point.x + size * 0.8} y={point.y + size * 0.3} fill={ink} fontSize={size * 0.85}>
                {point.label}
              </text>
            ) : null}
          </g>
        ))}
      </g>
    );
  }
  const horizontal = model.kind === "bar_horizontal";
  return (
    <g>
      <Legend model={model} theme={theme} ink={ink} size={size} />
      {style.panel ? (
        <rect
          x={model.plot.x}
          y={model.plot.y}
          width={model.plot.w}
          height={model.plot.h}
          fill="none"
          stroke={grid}
          strokeWidth={style.gridWidth}
        />
      ) : null}
      {model.valueTicks.map((tick) =>
        horizontal ? (
          <g key={tick.label + tick.position}>
            <line
              x1={tick.position}
              x2={tick.position}
              y1={model.plot.y}
              y2={model.plot.y + model.plot.h}
              stroke={grid}
              strokeWidth={style.gridWidth}
              strokeDasharray={dash}
            />
            <text
              x={tick.position}
              y={model.plot.y + model.plot.h + size * 1.5}
              textAnchor="middle"
              fill={muted}
              fontSize={size}
            >
              {tick.label}
            </text>
          </g>
        ) : (
          <g key={tick.label + tick.position}>
            <line
              x1={model.plot.x - style.tickLength}
              x2={model.plot.x + model.plot.w}
              y1={tick.position}
              y2={tick.position}
              stroke={grid}
              strokeWidth={style.gridWidth}
              strokeDasharray={dash}
            />
            <text
              x={model.plot.x - style.tickLength - 12}
              y={tick.position + size * 0.34}
              textAnchor="end"
              fill={muted}
              fontSize={size}
            >
              {tick.label}
            </text>
          </g>
        ),
      )}
      {model.categoryLabels.map((tick) =>
        horizontal ? (
          <text
            key={tick.label + tick.position}
            x={model.plot.x - 16}
            y={tick.position + size * 0.34}
            textAnchor="end"
            fill={ink}
            fontSize={size}
          >
            {tick.label}
          </text>
        ) : (
          <text
            key={tick.label + tick.position}
            x={tick.position}
            y={model.plot.y + model.plot.h + size * 1.5}
            textAnchor="middle"
            fill={ink}
            fontSize={size}
          >
            {tick.label}
          </text>
        ),
      )}
      {style.axisLine ? (
        horizontal ? (
          <line
            x1={model.baseline}
            x2={model.baseline}
            y1={model.plot.y}
            y2={model.plot.y + model.plot.h}
            stroke={ink}
            strokeWidth={style.gridWidth + 0.5}
          />
        ) : (
          <line
            x1={model.plot.x}
            x2={model.plot.x + model.plot.w}
            y1={model.baseline}
            y2={model.baseline}
            stroke={ink}
            strokeWidth={style.gridWidth + 0.5}
          />
        )
      ) : null}
      {model.kind === "bar" || model.kind === "bar_horizontal"
        ? model.bars.map((bar, index) => (
            <g key={`${bar.series}-${index}`}>
              <rect
                x={bar.x}
                y={bar.y}
                width={bar.w}
                height={bar.h}
                rx={Math.min(style.barRadius, bar.w / 2, bar.h / 2)}
                fill={colorOf(theme, bar.series)}
                className={horizontal ? "mark-bar-x" : "mark-bar"}
                style={{ "--i": index } as CSSProperties}
              >
                <title>{bar.tip}</title>
              </rect>
              {style.valueLabels &&
              model.legend.length <= 2 &&
              bar.label !== null &&
              (horizontal ? bar.w > 0 : bar.w > size * 2.6) ? (
                horizontal ? (
                  <text
                    x={bar.x + bar.w + 10}
                    y={bar.y + bar.h / 2 + size * 0.34}
                    fill={ink}
                    fontSize={size * 0.92}
                    className="mark-label"
                  >
                    {bar.label}
                  </text>
                ) : (
                  <text
                    x={bar.x + bar.w / 2}
                    y={bar.y - 10}
                    textAnchor="middle"
                    fill={ink}
                    fontSize={size * 0.86}
                    className="mark-label"
                  >
                    {bar.label}
                  </text>
                )
              ) : null}
            </g>
          ))
        : (model as Extract<ChartModel, { kind: "line" | "area" }>).lines.map((entry) => (
            <g key={entry.name + entry.series} className="mark-series">
              {model.kind === "area" ? (
                <path d={entry.areaPath} fill={colorOf(theme, entry.series)} fillOpacity={0.2} className="mark-area" />
              ) : null}
              <path
                d={entry.path}
                fill="none"
                stroke={colorOf(theme, entry.series)}
                strokeWidth={style.lineWidth}
                strokeLinecap="round"
                strokeLinejoin="round"
                pathLength={1}
                className="mark-line"
              />
              {style.dots || model.kind === "area"
                ? entry.points.map((point, index) => (
                    <circle
                      key={index}
                      cx={point.x}
                      cy={point.y}
                      r={style.lineWidth * 1.1}
                      fill={theme.colors.background}
                      stroke={colorOf(theme, entry.series)}
                      strokeWidth={style.lineWidth * 0.6}
                      className="mark-dot"
                    >
                      <title>{point.tip}</title>
                    </circle>
                  ))
                : null}
            </g>
          ))}
    </g>
  );
}
