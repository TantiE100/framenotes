import {
  ChangeDetectionStrategy,
  Component,
  type ElementRef,
  effect,
  input,
  type OnDestroy,
  output,
  signal,
  viewChild,
} from "@angular/core";
import type { Stroke, Tool } from "../../core/contract/types";
import { extendStroke, lineWidth, startStroke, strokePath, toPoint } from "./drawing.model";

@Component({
  selector: "fn-drawing",
  changeDetection: ChangeDetectionStrategy.OnPush,
  host: { "[class.active]": "interactive()" },
  template: `
    <canvas
      #canvas
      aria-hidden="true"
      (pointerdown)="down($event)"
      (pointermove)="move($event)"
      (pointerup)="up($event)"
      (pointercancel)="up($event)"
    ></canvas>
  `,
  styles: `
    :host {
      position: absolute;
      inset: 0;
      pointer-events: none;
    }
    :host(.active) {
      pointer-events: auto;
      cursor: crosshair;
      touch-action: none;
    }
    canvas {
      display: block;
      width: 100%;
      height: 100%;
      touch-action: inherit;
    }
  `,
})
export class Drawing implements OnDestroy {
  readonly strokes = input.required<readonly Stroke[]>();
  readonly interactive = input(false);
  readonly tool = input<Tool>("pen");
  readonly added = output<Stroke>();

  private readonly canvas = viewChild.required<ElementRef<HTMLCanvasElement>>("canvas");
  private readonly size = signal({ width: 0, height: 0 });
  private readonly live = signal<Stroke | null>(null);
  private readonly observer = new ResizeObserver(() => this.measure());

  constructor() {
    effect(() => {
      this.observer.observe(this.canvas().nativeElement);
    });
    effect(() => {
      const { width, height } = this.size();
      this.paint(width, height, this.strokes(), this.live());
    });
  }

  ngOnDestroy(): void {
    this.observer.disconnect();
  }

  protected down(event: PointerEvent): void {
    if (!this.interactive() || (event.pointerType === "mouse" && event.button !== 0)) {
      return;
    }
    event.preventDefault();
    const element = this.canvas().nativeElement;
    element.setPointerCapture(event.pointerId);
    this.live.set(startStroke(this.tool(), this.point(event)));
  }

  protected move(event: PointerEvent): void {
    const stroke = this.live();
    if (stroke === null) {
      return;
    }
    this.live.set(extendStroke(stroke, this.point(event)));
  }

  protected up(event: PointerEvent): void {
    const stroke = this.live();
    if (stroke === null) {
      return;
    }
    const element = this.canvas().nativeElement;
    if (element.hasPointerCapture(event.pointerId)) {
      element.releasePointerCapture(event.pointerId);
    }
    this.live.set(null);
    this.added.emit(extendStroke(stroke, this.point(event)));
  }

  private point(event: PointerEvent) {
    const rect = this.canvas().nativeElement.getBoundingClientRect();
    return toPoint(event.clientX, event.clientY, rect);
  }

  private measure(): void {
    const element = this.canvas().nativeElement;
    this.size.set({ width: element.clientWidth, height: element.clientHeight });
  }

  private paint(width: number, height: number, strokes: readonly Stroke[], live: Stroke | null): void {
    const element = this.canvas().nativeElement;
    const ratio = window.devicePixelRatio || 1;
    element.width = Math.max(1, Math.round(width * ratio));
    element.height = Math.max(1, Math.round(height * ratio));
    const context = element.getContext("2d");
    if (context === null || width === 0 || height === 0) {
      return;
    }
    context.scale(ratio, ratio);
    context.lineCap = "round";
    context.lineJoin = "round";
    context.lineWidth = lineWidth(width);
    context.strokeStyle = "#e8590c";
    context.shadowColor = "rgb(0 0 0 / 55%)";
    context.shadowBlur = 3;
    const all = live === null ? strokes : [...strokes, live];
    for (const stroke of all) {
      context.stroke(new Path2D(strokePath(stroke, width, height)));
    }
  }
}
