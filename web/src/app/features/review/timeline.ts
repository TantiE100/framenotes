import {
  ChangeDetectionStrategy,
  Component,
  computed,
  ElementRef,
  effect,
  inject,
  input,
  type OnDestroy,
  output,
  signal,
  viewChild,
} from "@angular/core";
import type { Comment, FrameRate } from "../../core/contract/types";
import { formatTimecode, frameOfRatio, ratioOfFrame } from "./time.model";

const BAR_WIDTH = 3;
const BAR_GAP = 1;
const MIN_BAR = 2;
const WAVE_COLOR = "#b9b4a9";

@Component({
  selector: "fn-timeline",
  changeDetection: ChangeDetectionStrategy.OnPush,
  host: {
    role: "slider",
    tabindex: "0",
    "aria-label": "Línea de tiempo",
    "aria-valuemin": "0",
    "[attr.aria-valuemax]": "total() - 1",
    "[attr.aria-valuenow]": "frame()",
    "[attr.aria-valuetext]": "label()",
    "[class.dragging]": "dragging()",
    "(pointerdown)": "down($event)",
    "(pointermove)": "move($event)",
    "(pointerup)": "up($event)",
    "(pointercancel)": "up($event)",
  },
  template: `
    <div class="played" [style.width.%]="percent()"></div>
    <canvas #canvas aria-hidden="true"></canvas>
    @for (comment of comments(); track comment.id) {
      <button
        type="button"
        class="mark"
        [class.focused]="comment.id === focused()"
        [style.left.%]="markPercent(comment)"
        [attr.aria-label]="'Comentario de ' + comment.author + ' en ' + timecode(comment.frame)"
        (pointerdown)="$event.stopPropagation()"
        (click)="marked.emit(comment)"
      ></button>
    }
    <div class="playhead" [style.left.%]="percent()"></div>
  `,
  styles: `
    :host {
      position: relative;
      display: block;
      height: 64px;
      overflow: hidden;
      background: var(--surface);
      border-top: 1px solid var(--border);
      cursor: ew-resize;
      touch-action: none;
      user-select: none;
    }
    .played {
      position: absolute;
      inset: 0 auto 0 0;
      background: var(--accent-soft);
    }
    canvas {
      position: absolute;
      inset: 0;
      width: 100%;
      height: 100%;
    }
    .mark {
      position: absolute;
      bottom: 0;
      z-index: 2;
      width: 22px;
      height: 100%;
      padding: 0;
      background: none;
      border: 0;
      transform: translateX(-50%);
    }
    .mark::before {
      content: "";
      position: absolute;
      bottom: 4px;
      left: 50%;
      width: 10px;
      height: 10px;
      background: var(--accent);
      border: 2px solid var(--surface);
      border-radius: 50%;
      box-shadow: 0 0 0 1px var(--accent);
      transform: translateX(-50%);
      transition: transform var(--fast) var(--ease);
    }
    .mark::after {
      content: "";
      position: absolute;
      top: 6px;
      bottom: 16px;
      left: 50%;
      width: 2px;
      background: var(--accent-line);
      transform: translateX(-50%);
      opacity: 0.8;
    }
    .mark:hover::before,
    .mark.focused::before {
      transform: translateX(-50%) scale(1.5);
    }
    .playhead {
      position: absolute;
      top: 0;
      bottom: 0;
      z-index: 3;
      width: 2px;
      margin-left: -1px;
      background: var(--accent);
      pointer-events: none;
    }
    .playhead::before {
      content: "";
      position: absolute;
      top: -1px;
      left: 50%;
      width: 12px;
      height: 12px;
      background: var(--accent);
      border-radius: 0 0 6px 6px;
      transform: translateX(-50%);
    }
  `,
})
export class Timeline implements OnDestroy {
  readonly peaks = input.required<readonly number[]>();
  readonly frame = input.required<number>();
  readonly total = input.required<number>();
  readonly rate = input.required<FrameRate>();
  readonly comments = input.required<readonly Comment[]>();
  readonly focused = input<number | null>(null);

  readonly scrubbed = output<number>();
  readonly marked = output<Comment>();

  private readonly host = inject<ElementRef<HTMLElement>>(ElementRef);
  private readonly canvas = viewChild.required<ElementRef<HTMLCanvasElement>>("canvas");
  private readonly width = signal(0);
  private readonly height = signal(0);
  private readonly observer = new ResizeObserver(() => {
    const element = this.host.nativeElement;
    this.width.set(element.clientWidth);
    this.height.set(element.clientHeight);
  });
  protected readonly dragging = signal(false);

  protected readonly percent = computed(() => ratioOfFrame(this.frame(), this.total()) * 100);
  protected readonly label = computed(() => formatTimecode(this.frame(), this.rate()));

  constructor() {
    this.observer.observe(this.host.nativeElement);
    effect(() => this.paint(this.width(), this.height(), this.peaks()));
  }

  ngOnDestroy(): void {
    this.observer.disconnect();
  }

  protected markPercent(comment: Comment): number {
    return ratioOfFrame(comment.frame, this.total()) * 100;
  }

  protected timecode(frame: number): string {
    return formatTimecode(frame, this.rate());
  }

  protected down(event: PointerEvent): void {
    if (event.pointerType === "mouse" && event.button !== 0) {
      return;
    }
    this.host.nativeElement.setPointerCapture(event.pointerId);
    this.dragging.set(true);
    this.scrub(event);
  }

  protected move(event: PointerEvent): void {
    if (this.dragging()) {
      this.scrub(event);
    }
  }

  protected up(event: PointerEvent): void {
    if (!this.dragging()) {
      return;
    }
    this.dragging.set(false);
    const element = this.host.nativeElement;
    if (element.hasPointerCapture(event.pointerId)) {
      element.releasePointerCapture(event.pointerId);
    }
  }

  private scrub(event: PointerEvent): void {
    const box = this.host.nativeElement.getBoundingClientRect();
    if (box.width <= 0) {
      return;
    }
    this.scrubbed.emit(frameOfRatio((event.clientX - box.left) / box.width, this.total()));
  }

  private paint(width: number, height: number, peaks: readonly number[]): void {
    const element = this.canvas().nativeElement;
    const ratio = window.devicePixelRatio || 1;
    element.width = Math.max(1, Math.round(width * ratio));
    element.height = Math.max(1, Math.round(height * ratio));
    const context = element.getContext("2d");
    if (context === null || width === 0 || peaks.length === 0) {
      return;
    }
    context.scale(ratio, ratio);
    context.fillStyle = WAVE_COLOR;
    const bars = Math.max(1, Math.floor(width / (BAR_WIDTH + BAR_GAP)));
    const usable = height - 24;
    const middle = (height - 12) / 2;
    for (let bar = 0; bar < bars; bar += 1) {
      const from = Math.floor((bar / bars) * peaks.length);
      const to = Math.max(from + 1, Math.floor(((bar + 1) / bars) * peaks.length));
      let peak = 0;
      for (let index = from; index < to; index += 1) {
        peak = Math.max(peak, peaks[index] ?? 0);
      }
      const barHeight = Math.max(MIN_BAR, peak * usable);
      context.beginPath();
      context.roundRect(bar * (BAR_WIDTH + BAR_GAP), middle - barHeight / 2, BAR_WIDTH, barHeight, 1.5);
      context.fill();
    }
  }
}
