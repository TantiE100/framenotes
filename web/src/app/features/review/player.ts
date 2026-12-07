import {
  afterRenderEffect,
  ChangeDetectionStrategy,
  Component,
  computed,
  type ElementRef,
  inject,
  type OnDestroy,
  signal,
  viewChild,
} from "@angular/core";
import {
  LucideCaptions,
  LucideMessageSquarePlus,
  LucideMoveUpRight,
  LucidePause,
  LucidePencil,
  LucidePlay,
  LucideSquare,
  LucideStepBack,
  LucideStepForward,
  LucideUndo2,
} from "@lucide/angular";
import type { Stroke, Tool } from "../../core/contract/types";
import { versionPath } from "../../core/scope";
import { Button } from "../../shared/button";
import { Notice } from "../../shared/notice";
import { Drawing } from "./drawing";
import { ReviewStore } from "./store";
import { clampFrame, formatTimecode, frameAtSeconds, secondsOfFrame } from "./time.model";
import { Timeline } from "./timeline";

interface ToolItem {
  readonly id: Tool;
  readonly label: string;
}

const TOOLS: readonly ToolItem[] = [
  { id: "pen", label: "Lápiz" },
  { id: "rect", label: "Rectángulo" },
  { id: "arrow", label: "Flecha" },
];

const TYPING = "input, textarea, select, [contenteditable], [role=dialog]";
const ACTIONABLE = "button, a, [role=tab], [role=slider]";

@Component({
  selector: "fn-player",
  changeDetection: ChangeDetectionStrategy.OnPush,
  imports: [
    Button,
    Drawing,
    Notice,
    Timeline,
    LucideCaptions,
    LucideMessageSquarePlus,
    LucideMoveUpRight,
    LucidePause,
    LucidePencil,
    LucidePlay,
    LucideSquare,
    LucideStepBack,
    LucideStepForward,
    LucideUndo2,
  ],
  host: { "(document:keydown)": "keydown($event)" },
  template: `
    <div class="stage" [style.--ratio]="ratio()">
      <div class="frame" [class.drawing]="draft() !== null">
        <video
          #video
          preload="metadata"
          playsinline
          [attr.src]="source()"
          [attr.aria-label]="'Video de la versión ' + store.number()"
          (loadedmetadata)="ready()"
          (play)="started()"
          (pause)="paused()"
          (ended)="paused()"
          (seeked)="sync()"
          (error)="failed.set(true)"
          (click)="toggle()"
        >
          @if (store.segments().length > 0) {
            <track kind="subtitles" srclang="es" label="Subtítulos" [attr.src]="subtitlesSource()" />
          }
        </video>
        <fn-drawing
          [strokes]="strokes()"
          [interactive]="draft() !== null"
          [tool]="draft()?.tool ?? 'pen'"
          (added)="store.endStroke($event)"
        />
        @if (failed()) {
          <div class="problem">
            <fn-notice tone="error">No se pudo cargar el video. Recarga la página para intentarlo de nuevo.</fn-notice>
          </div>
        }
      </div>
    </div>

    @if (draft(); as current) {
      <div class="tools" animate.enter="rise-in" animate.leave="fade-out" role="toolbar" aria-label="Herramientas de dibujo">
        @for (item of tools; track item.id) {
          <button
            fnButton
            size="sm"
            type="button"
            [variant]="current.tool === item.id ? 'primary' : 'secondary'"
            [attr.aria-pressed]="current.tool === item.id"
            (click)="store.setTool(item.id)"
          >
            @switch (item.id) {
              @case ("pen") {
                <svg lucidePencil size="16"></svg>
              }
              @case ("rect") {
                <svg lucideSquare size="16"></svg>
              }
              @case ("arrow") {
                <svg lucideMoveUpRight size="16"></svg>
              }
            }
            {{ item.label }}
          </button>
        }
        <button
          fnButton
          size="sm"
          type="button"
          [disabled]="current.strokes.length === 0"
          (click)="store.undo()"
        >
          <svg lucideUndo2 size="16"></svg>
          Deshacer
        </button>
      </div>
    }

    <div class="controls">
      <div class="transport">
        <button
          fnButton
          variant="primary"
          class="icon"
          type="button"
          [attr.aria-label]="store.playing() ? 'Pausar' : 'Reproducir'"
          (click)="toggle()"
        >
          @if (store.playing()) {
            <svg lucidePause size="18"></svg>
          } @else {
            <svg lucidePlay size="18"></svg>
          }
        </button>
        <button fnButton class="icon" type="button" aria-label="Cuadro anterior" (click)="step(-1)">
          <svg lucideStepBack size="18"></svg>
        </button>
        <button fnButton class="icon" type="button" aria-label="Cuadro siguiente" (click)="step(1)">
          <svg lucideStepForward size="18"></svg>
        </button>
      </div>
      <p class="time mono" aria-live="off">
        <span class="now">{{ timecode() }}</span>
        <span class="sep">/</span>
        <span>{{ totalCode() }}</span>
      </p>
      <div class="extras">
        @if (store.segments().length > 0) {
          <button
            fnButton
            type="button"
            [variant]="store.subtitles() ? 'primary' : 'secondary'"
            [attr.aria-pressed]="store.subtitles()"
            aria-label="Subtítulos"
            (click)="store.subtitles.set(!store.subtitles())"
          >
            <svg lucideCaptions size="18"></svg>
            CC
          </button>
        }
        @if (store.versionData()?.can?.comment && draft() === null) {
          <button fnButton variant="primary" type="button" (click)="store.startDraft()">
            <svg lucideMessageSquarePlus size="18"></svg>
            Comentar
          </button>
        }
      </div>
    </div>

    <fn-timeline
      [peaks]="peaks()"
      [frame]="store.frame()"
      [total]="store.total()"
      [rate]="rate()"
      [comments]="store.commentList()"
      [focused]="store.focused()"
      (scrubbed)="scrub($event)"
      (marked)="store.focusComment($event)"
    />
  `,
  styles: `
    :host {
      display: flex;
      flex: 1;
      flex-direction: column;
      min-width: 0;
      min-height: 0;
    }
    .stage {
      flex: 1;
      min-height: 0;
      display: grid;
      place-items: center;
      container-type: size;
      aspect-ratio: var(--ratio);
      max-height: 62dvh;
      background: var(--stage);
    }
    .frame {
      position: relative;
      width: min(100cqw, calc(100cqh * var(--ratio)));
      aspect-ratio: var(--ratio);
      background: #000;
    }
    video {
      display: block;
      width: 100%;
      height: 100%;
      cursor: pointer;
    }
    .frame.drawing video {
      cursor: crosshair;
    }
    .problem {
      position: absolute;
      inset: 0;
      display: grid;
      padding: 16px;
      place-items: center;
      background: rgb(22 22 22 / 80%);
    }
    .tools {
      display: flex;
      flex-wrap: wrap;
      gap: 8px;
      padding: 10px 14px;
      background: var(--surface);
      border-top: 1px solid var(--border);
    }
    .controls {
      display: flex;
      flex-wrap: wrap;
      align-items: center;
      gap: 10px 16px;
      padding: 10px 14px;
      background: var(--surface);
      border-top: 1px solid var(--border);
    }
    .transport,
    .extras {
      display: flex;
      align-items: center;
      gap: 8px;
    }
    .extras {
      margin-left: auto;
    }
    .time {
      display: flex;
      gap: 8px;
      margin: 0;
      color: var(--ink-soft);
      font-size: 15px;
    }
    .now {
      color: var(--ink);
      font-weight: 600;
    }
    @media (min-width: 960px) {
      .stage {
        aspect-ratio: auto;
        max-height: none;
      }
    }
    @media (max-width: 959px) {
      .stage {
        flex: none;
        height: auto;
      }
    }
    @media (max-width: 480px) {
      .extras {
        width: 100%;
        margin-left: 0;
      }
      .extras > * {
        flex: 1;
      }
    }
  `,
})
export class Player implements OnDestroy {
  protected readonly store = inject(ReviewStore);
  private readonly video = viewChild.required<ElementRef<HTMLVideoElement>>("video");
  private frameRequest = 0;
  private release: (() => void) | undefined;

  protected readonly tools = TOOLS;
  protected readonly failed = signal(false);
  protected readonly draft = this.store.draft;

  protected readonly rate = computed(() => this.store.rate() ?? { num: 30, den: 1 });
  protected readonly ratio = computed(() => {
    const media = this.store.media();
    return media === null ? 16 / 9 : media.width / media.height;
  });
  protected readonly peaks = computed(() => this.store.versionData()?.waveform ?? []);
  protected readonly timecode = computed(() => formatTimecode(this.store.frame(), this.rate()));
  protected readonly totalCode = computed(() => formatTimecode(this.store.total(), this.rate()));
  protected readonly source = computed(() => {
    const scope = this.store.scope();
    const number = this.store.number();
    return scope === null || number === undefined ? null : `${versionPath(scope, number)}/video`;
  });
  protected readonly subtitlesSource = computed(() => {
    const source = this.source();
    return source === null ? null : source.replace(/\/video$/, "/subtitles");
  });
  protected readonly strokes = computed<readonly Stroke[]>(() => {
    const draft = this.store.draft();
    if (draft !== null) {
      return draft.strokes;
    }
    const focused = this.store.focused();
    return this.store.commentList().find((comment) => comment.id === focused)?.drawing ?? [];
  });

  constructor() {
    afterRenderEffect(() => {
      const on = this.store.subtitles();
      this.store.segments();
      for (const track of Array.from(this.video().nativeElement.textTracks)) {
        track.mode = on ? "showing" : "disabled";
      }
    });
  }

  ngOnDestroy(): void {
    cancelAnimationFrame(this.frameRequest);
    this.release?.();
  }

  protected ready(): void {
    this.release?.();
    this.release = this.store.registerPlayer({
      seek: (frame) => this.seek(frame),
      pause: () => this.video().nativeElement.pause(),
      play: () => this.play(),
      toggle: () => this.toggle(),
      step: (delta) => this.step(delta),
    });
  }

  protected toggle(): void {
    if (this.store.draft() !== null) {
      return;
    }
    const video = this.video().nativeElement;
    if (video.paused) {
      this.play();
    } else {
      video.pause();
    }
  }

  protected step(delta: number): void {
    this.store.clearFocus();
    this.store.seekFrame(this.store.frame() + delta);
  }

  protected scrub(frame: number): void {
    this.store.clearFocus();
    this.store.seekFrame(frame);
  }

  protected started(): void {
    this.store.playing.set(true);
    this.store.clearFocus();
    this.frameRequest = requestAnimationFrame(() => this.tick());
  }

  protected paused(): void {
    this.store.playing.set(false);
    cancelAnimationFrame(this.frameRequest);
    this.sync();
  }

  protected sync(): void {
    const video = this.video().nativeElement;
    const frame = clampFrame(frameAtSeconds(video.currentTime, this.rate()), this.store.total());
    if (frame !== this.store.frame()) {
      this.store.frame.set(frame);
    }
  }

  protected keydown(event: KeyboardEvent): void {
    const target = event.target;
    if (!(target instanceof HTMLElement) || event.metaKey || event.ctrlKey || event.altKey) {
      return;
    }
    if (target.closest(TYPING) !== null || document.querySelector(".fn-panel") !== null) {
      return;
    }
    if (event.key === " " && target.closest(ACTIONABLE) === null) {
      event.preventDefault();
      this.toggle();
    } else if (event.key === "ArrowLeft") {
      event.preventDefault();
      this.step(-1);
    } else if (event.key === "ArrowRight") {
      event.preventDefault();
      this.step(1);
    } else if (event.key.toLowerCase() === "c" && this.store.versionData()?.can.comment) {
      event.preventDefault();
      this.store.startDraft();
    }
  }

  private seek(frame: number): void {
    const video = this.video().nativeElement;
    video.currentTime = secondsOfFrame(frame, this.rate());
    this.store.frame.set(frame);
  }

  private play(): void {
    const video = this.video().nativeElement;
    if (video.ended || this.store.frame() >= this.store.total() - 1) {
      this.seek(0);
    }
    this.store.clearFocus();
    void video.play().catch(() => undefined);
  }

  private tick(): void {
    this.sync();
    if (!this.video().nativeElement.paused) {
      this.frameRequest = requestAnimationFrame(() => this.tick());
    }
  }
}
