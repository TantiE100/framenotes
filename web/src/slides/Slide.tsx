import {
  type CSSProperties,
  Fragment,
  type MouseEvent,
  useCallback,
  useContext,
  useEffect,
  useLayoutEffect,
  useMemo,
  useRef,
} from "react";
import { Tip } from "@/components/Tip.tsx";
import type { Element, Figure, Layout, Slide, SlideEdit, Slot, Theme } from "@/lib/types.ts";
import { Chart } from "@/slides/Chart.tsx";
import { Editable } from "@/slides/Editable.tsx";
import { SlideEnvContext } from "@/slides/env.ts";
import { planFor } from "@/slides/families/index.ts";
import { resolveText, splitFigures } from "@/slides/figures.model.ts";
import { fitSize, statSizeFor } from "@/slides/fit.ts";
import { fontStack, loadFont } from "@/slides/fonts.ts";
import { useIcon } from "@/slides/icons.ts";
import { type Box, type Plan, slideHeight, slideWidth } from "@/slides/types.ts";

export type FitReport = { overflow: string[]; shrunk: string[] };

export type SlideViewProps = {
  slide: Slide;
  theme: Theme;
  index: number;
  total: number;
  deckTitle: string;
  animate?: boolean;
  interactive?: boolean;
  selectedId?: string | null | undefined;
  editingId?: string | null | undefined;
  flash?: ReadonlySet<string> | undefined;
  onSelect?: ((elementId: string | null) => void) | undefined;
  onEdit?: ((elementId: string) => void) | undefined;
  onCommit?: ((edits: SlideEdit[]) => void) | undefined;
  onCancel?: (() => void) | undefined;
  onFit?: ((report: FitReport) => void) | undefined;
};

const dataLayouts: ReadonlySet<Layout> = new Set(["cover", "section", "closing"]);

function boxStyle(box: Box, extra?: CSSProperties): CSSProperties {
  return {
    left: box.x,
    top: box.y,
    width: box.w,
    height: box.h,
    fontSize: box.size > 0 ? box.size : undefined,
    textAlign: box.align,
    ...(box.ink === undefined ? {} : { "--ink": box.ink, "--icon": box.ink }),
    ...(box.muted === undefined ? {} : { "--muted": box.muted }),
    ...extra,
  } as CSSProperties;
}

function FigureText({
  text,
  figures,
  interactive,
}: {
  text: string;
  figures: Record<string, Figure>;
  interactive: boolean;
}) {
  const pieces = splitFigures(text);
  return (
    <>
      {pieces.map((piece, position) => {
        if (piece.type === "text") {
          return <Fragment key={position}>{piece.text}</Fragment>;
        }
        const figure = figures[piece.key];
        const shown = figure?.text ?? "—";
        const review = figure?.status === "needs_review";
        const span = (
          <span
            className="figure"
            data-review={review || undefined}
            tabIndex={interactive && figure !== undefined ? 0 : undefined}
          >
            {shown}
          </span>
        );
        const explanation = figure?.explanation ?? null;
        if (!interactive || explanation === null) {
          return <Fragment key={position}>{span}</Fragment>;
        }
        return (
          <Tip key={position} label={review ? `${explanation} Revisa este dato: su tabla cambió.` : explanation}>
            {span}
          </Tip>
        );
      })}
    </>
  );
}

function IconView({ name, size }: { name: string; size: number }) {
  const Icon = useIcon(name);
  if (Icon === null) {
    return <span className="icon-gap" style={{ width: size, height: size }} />;
  }
  return <Icon size={size} strokeWidth={1.5} />;
}

type ElementProps = {
  element: Element;
  box: Box;
  plan: Plan;
  theme: Theme;
  figures: Record<string, Figure>;
  interactive: boolean;
  animate: boolean;
  editing: boolean;
  onCommit: (edits: SlideEdit[]) => void;
  onCancel: () => void;
  imageUrl: (assetId: number) => string | null;
  slot: Slot;
};

function statNumberSize(
  element: Element & { type: "stat" },
  box: Box,
  slot: Slot,
  figures: Record<string, Figure>,
): number {
  const design = slot === "left" || slot === "right" ? (box.statSize ?? box.size) : box.size;
  return statSizeFor(figures[element.figure]?.text ?? "—", box.w, design);
}

function Content({
  element,
  box,
  plan,
  theme,
  figures,
  interactive,
  animate,
  editing,
  onCommit,
  onCancel,
  imageUrl,
  slot,
}: ElementProps) {
  if (
    editing &&
    (element.type === "title" ||
      element.type === "text" ||
      element.type === "bullets" ||
      element.type === "quote" ||
      element.type === "table")
  ) {
    return <Editable element={element} figures={figures} onCommit={onCommit} onCancel={onCancel} />;
  }
  switch (element.type) {
    case "title":
      return (
        <div className="in" data-part="title">
          <FigureText text={element.text} figures={figures} interactive={interactive} />
        </div>
      );
    case "text":
      return (
        <div className="in" data-part={slot === "caption" ? "caption" : slot === "subtitle" ? "subtitle" : "text"}>
          <FigureText text={element.text} figures={figures} interactive={interactive} />
        </div>
      );
    case "bullets":
      return (
        <div className="in">
          {element.heading === null ? null : (
            <p className="bullets-heading" data-part="heading">
              {element.heading}
            </p>
          )}
          <ul>
            {element.items.map((item, position) => (
              <li key={position} data-part="item">
                <FigureText text={item} figures={figures} interactive={interactive} />
              </li>
            ))}
          </ul>
        </div>
      );
    case "stat": {
      const figure = figures[element.figure];
      return (
        <div className="in" data-review={figure?.status === "needs_review" || undefined}>
          <div className="stat-number" data-part="stat">
            {interactive && figure?.explanation ? (
              <Tip label={figure.explanation}>
                <span className="figure">{figure.text}</span>
              </Tip>
            ) : (
              (figure?.text ?? "—")
            )}
          </div>
          <div className="stat-label" data-part="label">
            {element.label}
          </div>
          {element.comparison === null ? null : (
            <div className="stat-comparison" data-part="comparison">
              <FigureText text={element.comparison} figures={figures} interactive={interactive} />
            </div>
          )}
        </div>
      );
    }
    case "table": {
      const numeric = numericColumns(element.header.length, element.rows);
      return (
        <div
          className="in"
          data-review={element.status === "needs_review" || undefined}
          style={
            {
              "--row-pad": element.rows.length <= 5 ? "0.9em" : element.rows.length <= 8 ? "0.6em" : "0.34em",
            } as CSSProperties
          }
        >
          <table>
            <thead>
              <tr>
                {element.header.map((cell, position) => (
                  <th key={position} data-part="th" data-numeric={numeric[position] || undefined}>
                    {cell}
                  </th>
                ))}
              </tr>
            </thead>
            <tbody>
              {element.rows.map((row, rowIndex) => (
                <tr key={rowIndex}>
                  {row.map((cell, position) => (
                    <td key={position} data-part="td" data-numeric={numeric[position] || undefined}>
                      {cell}
                    </td>
                  ))}
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      );
    }
    case "quote":
      return (
        <div className="in">
          <blockquote data-part="quote">
            <FigureText text={element.text} figures={figures} interactive={interactive} />
          </blockquote>
          {element.author === null ? null : (
            <p className="quote-author" data-part="author">
              {element.author}
            </p>
          )}
        </div>
      );
    case "chart":
      return (
        <Chart
          element={element}
          theme={theme}
          style={plan.chart}
          width={box.w}
          height={box.h}
          ink={plan.ink}
          muted={plan.muted}
          animate={animate}
        />
      );
    case "image": {
      const url = imageUrl(element.asset_id);
      return url === null ? (
        <div className="image-missing">{element.alt}</div>
      ) : (
        <img src={url} alt={element.alt} draggable={false} />
      );
    }
    case "icon":
      return <IconView name={element.name} size={Math.min(box.w, box.h)} />;
    default:
      return null;
  }
}

const numberPattern = /^[-+]?[\d\s.,]+\s?%?$/;

function numericColumns(count: number, rows: string[][]): boolean[] {
  return Array.from({ length: count }, (_, column) => rows.every((row) => numberPattern.test(row[column] ?? "")));
}

const fitKinds: ReadonlySet<string> = new Set(["title", "text", "bullets", "stat", "table", "quote"]);

function runFit(root: HTMLElement): FitReport {
  const report: FitReport = { overflow: [], shrunk: [] };
  for (const element of root.querySelectorAll<HTMLElement>(".el[data-fit]")) {
    const inner = element.firstElementChild as HTMLElement | null;
    if (inner === null) {
      continue;
    }
    const base = Number(element.dataset["size"]);
    const overflows = (size: number) => {
      element.style.fontSize = `${size}px`;
      return inner.offsetHeight > element.clientHeight + 1 || inner.scrollWidth > element.clientWidth + 1;
    };
    const result = fitSize(base, overflows);
    element.style.fontSize = `${result.size}px`;
    const id = element.dataset["id"] ?? "";
    element.toggleAttribute("data-overflow", result.overflow);
    if (result.overflow) {
      report.overflow.push(id);
    } else if (result.size < base) {
      report.shrunk.push(id);
    }
  }
  return report;
}

function useScale(host: React.RefObject<HTMLDivElement | null>) {
  useLayoutEffect(() => {
    const node = host.current;
    if (node === null) {
      return;
    }
    const apply = () => node.style.setProperty("--k", String(node.clientWidth / slideWidth));
    apply();
    if (typeof ResizeObserver === "undefined") {
      return;
    }
    const observer = new ResizeObserver(apply);
    observer.observe(node);
    return () => observer.disconnect();
  }, [host]);
}

export function SlideView(props: SlideViewProps) {
  const { slide, theme, index, total, deckTitle, animate = false, interactive = false } = props;
  const env = useContext(SlideEnvContext);
  const host = useRef<HTMLDivElement | null>(null);
  const surface = useRef<HTMLDivElement | null>(null);
  useScale(host);
  const headingFont = theme.fonts.heading.web;
  const bodyFont = theme.fonts.body.web;
  useEffect(() => {
    void loadFont(headingFont);
    void loadFont(bodyFont);
  }, [headingFont, bodyFont]);
  const slots = useMemo(() => new Set<Slot>(slide.elements.map((element) => element.slot)), [slide.elements]);
  const plan = useMemo(
    () => planFor(theme, slide.layout, { index, total, deckTitle, slots }),
    [theme, slide.layout, index, total, deckTitle, slots],
  );
  const placed: Array<{ element: Element; box: Box; slot: Slot }> = [];
  const orphans: Element[] = [];
  const used = new Set<Slot>();
  for (const element of slide.elements) {
    const target = plan.boxes[element.slot];
    if (target === undefined || used.has(element.slot)) {
      orphans.push(element);
      continue;
    }
    used.add(element.slot);
    placed.push({ element, box: target, slot: element.slot });
  }
  const { onFit } = props;
  const refit = useCallback(() => {
    if (surface.current !== null && onFit !== undefined) {
      onFit(runFit(surface.current));
    } else if (surface.current !== null) {
      runFit(surface.current);
    }
  }, [onFit]);
  useLayoutEffect(() => {
    refit();
    const fonts = typeof document !== "undefined" && "fonts" in document ? document.fonts : null;
    fonts?.addEventListener("loadingdone", refit);
    return () => fonts?.removeEventListener("loadingdone", refit);
  });
  const select = (event: MouseEvent<HTMLElement>) => {
    if (!interactive || props.onSelect === undefined) {
      return;
    }
    const target = (event.target as HTMLElement).closest<HTMLElement>(".el[data-id]");
    props.onSelect(target?.dataset["id"] ?? null);
    event.stopPropagation();
  };
  const edit = (event: MouseEvent<HTMLElement>) => {
    if (!interactive || props.onEdit === undefined) {
      return;
    }
    const target = (event.target as HTMLElement).closest<HTMLElement>(".el[data-id]");
    const id = target?.dataset["id"];
    if (id !== undefined && target?.dataset["editable"] !== undefined) {
      props.onEdit(id);
    }
  };
  const rootStyle = {
    "--bg": plan.background,
    "--ink": plan.ink,
    "--muted": plan.muted,
    "--accent": plan.accent,
    "--primary": theme.colors.primary,
    "--on-primary": theme.colors.on_primary,
    "--surface": theme.colors.surface,
    "--grid": theme.colors.grid,
    "--heading": fontStack(theme.fonts.heading.web),
    "--body": fontStack(theme.fonts.body.web),
    width: slideWidth,
    height: slideHeight,
  } as CSSProperties;
  const logoId = theme.logo_asset_id;
  const logoUrl = logoId === null ? null : env.imageUrl(logoId);
  const renderBox = (element: Element, box: Box, slot: Slot, orphan: boolean) => {
    const fit = fitKinds.has(element.type);
    const editable =
      ["title", "text", "bullets", "quote"].includes(element.type) ||
      (element.type === "table" && element.query === null);
    const size = element.type === "stat" ? statNumberSize(element, box, slot, slide.figures) : box.size;
    const kind = element.type;
    return (
      <div
        key={element.id}
        className="el"
        data-kind={kind}
        data-slot={slot}
        data-id={element.id}
        data-anchor={box.anchor ?? "top"}
        data-fit={fit || undefined}
        data-size={fit ? size : undefined}
        data-editable={editable || undefined}
        data-orphan={orphan || undefined}
        data-selected={props.selectedId === element.id || undefined}
        data-editing={props.editingId === element.id || undefined}
        data-flash={props.flash?.has(element.id) || undefined}
        data-layout={slide.layout}
        style={boxStyle(
          { ...box, size },
          element.type === "stat"
            ? ({
                "--stat-label": `${Math.round(Math.min(48, Math.max(26, (slot === "left" || slot === "right" ? (box.statSize ?? box.size) : box.size) * 0.17)))}px`,
              } as CSSProperties)
            : undefined,
        )}
      >
        <Content
          element={element}
          box={box}
          plan={plan}
          theme={theme}
          figures={slide.figures}
          interactive={interactive}
          animate={animate}
          editing={props.editingId === element.id}
          onCommit={(edits) => props.onCommit?.(edits)}
          onCancel={() => props.onCancel?.()}
          imageUrl={env.imageUrl}
          slot={slot}
        />
      </div>
    );
  };
  return (
    <div className="slide-host" ref={host} data-interactive={interactive || undefined}>
      <div
        ref={surface}
        className="slide"
        data-family={theme.family}
        data-layout={slide.layout}
        data-backdrop={plan.backdrop}
        data-bleed={dataLayouts.has(slide.layout) || undefined}
        style={rootStyle}
        onClick={select}
        onDoubleClick={edit}
      >
        {plan.backdrop === undefined ? null : (
          <div
            className="el decor-backdrop"
            data-kind="decor"
            data-slot="backdrop"
            style={{ left: 0, top: 0, width: slideWidth, height: slideHeight }}
          />
        )}
        {plan.shapes.map((shape, position) => (
          <div
            key={position}
            className="el shape"
            data-kind="shape"
            data-shape={shape.kind}
            style={{
              left: shape.x,
              top: shape.y,
              width: shape.w,
              height: shape.h,
              background: shape.fill,
              opacity: shape.opacity,
              borderRadius: shape.kind === "ellipse" ? "50%" : shape.radius,
              ...(shape.stroke === undefined
                ? {}
                : {
                    border: `${shape.strokeWidth ?? 2}px solid ${shape.stroke}`,
                    background: shape.opacity === undefined ? shape.fill : "transparent",
                  }),
            }}
          />
        ))}
        {logoUrl === null || plan.logo === null ? null : (
          <div
            className="el"
            data-kind="image"
            data-slot="logo"
            style={{ left: plan.logo.x, top: plan.logo.y, height: plan.logo.h, width: plan.logo.h * 4 }}
          >
            <img src={logoUrl} alt="Logo" draggable={false} className="logo" />
          </div>
        )}
        {plan.extras.map((extra) => (
          <div
            key={extra.key}
            className="el"
            data-kind="text"
            data-slot={extra.key}
            data-anchor={extra.box.anchor ?? "top"}
            style={boxStyle(extra.box)}
          >
            <div className="in" data-part="extra">
              {extra.text}
            </div>
          </div>
        ))}
        {placed.map(({ element, box, slot }) => renderBox(element, box, slot, false))}
        {orphans.map((element) => renderBox(element, plan.free, element.slot, true))}
      </div>
    </div>
  );
}

export function textOf(element: Element, figures: Record<string, Figure>): string {
  switch (element.type) {
    case "title":
    case "text":
      return resolveText(element.text, figures);
    case "bullets":
      return element.items.map((item) => resolveText(item, figures)).join(" ");
    case "quote":
      return resolveText(element.text, figures);
    case "stat":
      return `${figures[element.figure]?.text ?? ""} ${element.label}`;
    default:
      return "";
  }
}
