import {
  ChangeDetectionStrategy,
  Component,
  DestroyRef,
  ElementRef,
  afterNextRender,
  effect,
  inject,
  viewChild,
} from '@angular/core';
import { Point, Stroke } from '../../core/models';
import { ReviewSession } from './review-session';

const REFERENCE_HEIGHT = 540;
const LINE_WIDTH = 4;

@Component({
  selector: 'fn-annotation-layer',
  changeDetection: ChangeDetectionStrategy.OnPush,
  host: { '[class.drawing]': 'session.drawing()' },
  template: `<canvas
    #canvas
    (pointerdown)="start($event)"
    (pointermove)="move($event)"
    (pointerup)="end()"
    (pointercancel)="end()"
  ></canvas>`,
  styles: `
    :host {
      position: absolute;
      inset: 0;
      pointer-events: none;
    }
    :host(.drawing) {
      pointer-events: auto;
      cursor: crosshair;
    }
    canvas {
      width: 100%;
      height: 100%;
      display: block;
      touch-action: none;
    }
  `,
})
export class AnnotationLayer {
  protected readonly session = inject(ReviewSession);
  private readonly canvas = viewChild.required<ElementRef<HTMLCanvasElement>>('canvas');
  private readonly destroyRef = inject(DestroyRef);
  private current: Stroke | null = null;

  constructor() {
    effect(() => {
      this.session.overlay();
      this.render();
    });

    afterNextRender(() => {
      const observer = new ResizeObserver(() => this.resize());
      observer.observe(this.canvas().nativeElement);
      this.destroyRef.onDestroy(() => observer.disconnect());
    });
  }

  protected start(event: PointerEvent) {
    const tool = this.session.tool();
    if (!tool) return;
    this.canvas().nativeElement.setPointerCapture(event.pointerId);
    const point = this.toPoint(event);
    this.current = { tool, color: this.session.color(), points: [point, point] };
    this.render();
  }

  protected move(event: PointerEvent) {
    if (!this.current) return;
    const point = this.toPoint(event);
    if (this.current.tool === 'pen') this.current.points.push(point);
    else this.current.points[1] = point;
    this.render();
  }

  protected end() {
    const stroke = this.current;
    this.current = null;
    if (stroke && this.hasSize(stroke)) this.session.addStroke(stroke);
    else this.render();
  }

  private hasSize(stroke: Stroke) {
    const [a, b] = [stroke.points[0], stroke.points[stroke.points.length - 1]];
    return stroke.points.length > 2 || Math.hypot(a.x - b.x, a.y - b.y) > 0.01;
  }

  private toPoint(event: PointerEvent): Point {
    const rect = this.canvas().nativeElement.getBoundingClientRect();
    return {
      x: Math.min(Math.max((event.clientX - rect.left) / rect.width, 0), 1),
      y: Math.min(Math.max((event.clientY - rect.top) / rect.height, 0), 1),
    };
  }

  private resize() {
    const canvas = this.canvas().nativeElement;
    const ratio = window.devicePixelRatio || 1;
    canvas.width = Math.round(canvas.clientWidth * ratio);
    canvas.height = Math.round(canvas.clientHeight * ratio);
    this.render();
  }

  private render() {
    const canvas = this.canvas().nativeElement;
    const ctx = canvas.getContext('2d');
    if (!ctx) return;
    ctx.clearRect(0, 0, canvas.width, canvas.height);
    const strokes = this.current
      ? [...this.session.overlay(), this.current]
      : this.session.overlay();
    for (const stroke of strokes) this.paint(ctx, stroke, canvas.width, canvas.height);
  }

  private paint(ctx: CanvasRenderingContext2D, stroke: Stroke, w: number, h: number) {
    const width = (LINE_WIDTH * h) / REFERENCE_HEIGHT;
    const pts = stroke.points.map((p) => ({ x: p.x * w, y: p.y * h }));
    ctx.save();
    ctx.strokeStyle = stroke.color;
    ctx.fillStyle = stroke.color;
    ctx.lineWidth = width;
    ctx.lineCap = 'round';
    ctx.lineJoin = 'round';
    ctx.shadowColor = 'rgba(0, 0, 0, 0.55)';
    ctx.shadowBlur = width * 1.5;
    ctx.beginPath();

    if (stroke.tool === 'pen') {
      ctx.moveTo(pts[0].x, pts[0].y);
      for (let i = 1; i < pts.length - 1; i++) {
        const mid = { x: (pts[i].x + pts[i + 1].x) / 2, y: (pts[i].y + pts[i + 1].y) / 2 };
        ctx.quadraticCurveTo(pts[i].x, pts[i].y, mid.x, mid.y);
      }
      const last = pts[pts.length - 1];
      ctx.lineTo(last.x, last.y);
      ctx.stroke();
    } else if (stroke.tool === 'rect') {
      const [a, b] = pts;
      ctx.roundRect(Math.min(a.x, b.x), Math.min(a.y, b.y), Math.abs(b.x - a.x), Math.abs(b.y - a.y), width);
      ctx.stroke();
    } else {
      const [a, b] = pts;
      const angle = Math.atan2(b.y - a.y, b.x - a.x);
      const head = width * 4.5;
      ctx.moveTo(a.x, a.y);
      ctx.lineTo(b.x - Math.cos(angle) * head * 0.6, b.y - Math.sin(angle) * head * 0.6);
      ctx.stroke();
      ctx.beginPath();
      ctx.moveTo(b.x, b.y);
      ctx.lineTo(b.x - head * Math.cos(angle - 0.45), b.y - head * Math.sin(angle - 0.45));
      ctx.lineTo(b.x - head * Math.cos(angle + 0.45), b.y - head * Math.sin(angle + 0.45));
      ctx.closePath();
      ctx.fill();
    }
    ctx.restore();
  }
}
