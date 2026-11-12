import {
  ChangeDetectionStrategy,
  Component,
  DestroyRef,
  ElementRef,
  afterNextRender,
  inject,
  input,
  signal,
  viewChild,
} from '@angular/core';
import { MESSAGES } from '../../messages';
import { Icon } from '../../shared/icon';
import { AnnotationLayer } from './annotation-layer';
import { ReviewSession } from './review-session';
import { Timeline } from './timeline';

const RATES = [0.5, 1, 1.5, 2];

@Component({
  selector: 'fn-video-player',
  changeDetection: ChangeDetectionStrategy.OnPush,
  imports: [AnnotationLayer, Timeline, Icon],
  template: `
    <div class="stage">
      <div class="frame" [style.aspect-ratio]="aspect()">
        <video
          #video
          [src]="src()"
          preload="auto"
          playsinline
          (loadedmetadata)="onMetadata()"
          (play)="session.paused.set(false)"
          (pause)="onPause()"
          (ended)="onPause()"
          (seeked)="session.syncFromVideo()"
          (volumechange)="session.muted.set(video.muted)"
          (click)="session.drawing() || session.togglePlay()"
        ></video>
        <fn-annotation-layer />
        @if (session.drawing()) {
          <div class="draw-hint">{{ t.drawHint }}</div>
        }
      </div>
    </div>

    <div class="controls">
      <fn-timeline />
      <div class="bar">
        <div class="group">
          <button type="button" class="ctl" [title]="t.previousFrame" (click)="session.step(-1)">
            <fn-icon name="frame-back" />
          </button>
          <button
            type="button"
            class="ctl play"
            [title]="session.paused() ? t.play : t.pause"
            (click)="session.togglePlay()"
          >
            <fn-icon [name]="session.paused() ? 'play' : 'pause'" [size]="20" />
          </button>
          <button type="button" class="ctl" [title]="t.nextFrame" (click)="session.step(1)">
            <fn-icon name="frame-forward" />
          </button>
          <div class="timecode">
            <span>{{ session.timecode() }}</span>
            <span class="muted">/ {{ session.durationTimecode() }}</span>
          </div>
        </div>
        <div class="group">
          <span class="fps">{{ session.fps() }} fps</span>
          <button type="button" class="ctl rate" [title]="t.speed" (click)="cycleRate()">
            {{ session.rate() }}×
          </button>
          <button
            type="button"
            class="ctl"
            [title]="session.muted() ? t.unmute : t.mute"
            (click)="session.toggleMute()"
          >
            <fn-icon [name]="session.muted() ? 'volume-off' : 'volume'" />
          </button>
        </div>
      </div>
    </div>
  `,
  styles: `
    :host {
      display: flex;
      flex-direction: column;
      min-height: 0;
      background: var(--surface-0);
    }
    .stage {
      flex: 1;
      min-height: 0;
      display: grid;
      place-items: center;
      padding: 20px;
      container-type: size;
    }
    .frame {
      position: relative;
      width: min(100cqw, calc(100cqh * var(--ar, 1.7778)));
      max-height: 100cqh;
      background: #000;
      box-shadow: 0 12px 40px rgba(0, 0, 0, 0.45);
    }
    video {
      display: block;
      width: 100%;
      height: 100%;
    }
    .draw-hint {
      position: absolute;
      top: 12px;
      left: 50%;
      transform: translateX(-50%);
      padding: 6px 12px;
      border-radius: 999px;
      background: rgba(0, 0, 0, 0.7);
      color: var(--text);
      font-size: 12px;
      pointer-events: none;
    }
    .controls {
      padding: 6px 20px 12px;
      border-top: 1px solid var(--border);
      background: var(--surface-1);
    }
    .bar {
      display: flex;
      align-items: center;
      justify-content: space-between;
      gap: 12px;
    }
    .group {
      display: flex;
      align-items: center;
      gap: 4px;
    }
    .ctl {
      display: inline-grid;
      place-items: center;
      min-width: 34px;
      height: 34px;
      padding: 0 6px;
      border: 0;
      border-radius: 8px;
      background: transparent;
      color: var(--text-muted);
      cursor: pointer;
    }
    .ctl:hover {
      background: var(--surface-2);
      color: var(--text);
    }
    .ctl.play {
      color: var(--text);
    }
    .ctl.rate {
      font: 600 12px var(--font);
    }
    .timecode {
      display: flex;
      gap: 6px;
      margin-left: 10px;
      font: 500 13px var(--font-mono);
      font-variant-numeric: tabular-nums;
    }
    .muted,
    .fps {
      color: var(--text-muted);
    }
    .fps {
      font-size: 12px;
      margin-right: 6px;
    }
  `,
  host: { '[style.--ar]': 'aspect()' },
})
export class VideoPlayer {
  protected readonly t = MESSAGES.player;
  protected readonly session = inject(ReviewSession);
  private readonly destroyRef = inject(DestroyRef);
  private readonly videoRef = viewChild.required<ElementRef<HTMLVideoElement>>('video');
  readonly src = input.required<string>();
  protected readonly aspect = signal(16 / 9);

  constructor() {
    afterNextRender(() => {
      const video = this.videoRef().nativeElement;
      this.session.attach(video);
      this.trackFrames(video);
      this.destroyRef.onDestroy(() => this.session.detach());
    });
  }

  protected onMetadata() {
    const video = this.videoRef().nativeElement;
    this.aspect.set(video.videoWidth / video.videoHeight || 16 / 9);
    this.session.totalFrames.set(Math.round(video.duration * this.session.fps()));
    video.playbackRate = this.session.rate();
    this.session.seekFrame(this.session.frame());
  }

  protected onPause() {
    this.session.paused.set(true);
    this.session.syncFromVideo();
  }

  protected cycleRate() {
    const next = RATES[(RATES.indexOf(this.session.rate()) + 1) % RATES.length];
    this.session.setRate(next);
  }

  private trackFrames(video: HTMLVideoElement) {
    let active = true;
    this.destroyRef.onDestroy(() => (active = false));

    const onFrame: VideoFrameRequestCallback = (_, meta) => {
      if (!active) return;
      if (!video.paused) this.session.syncFromVideo(meta.mediaTime);
      video.requestVideoFrameCallback(onFrame);
    };
    video.requestVideoFrameCallback(onFrame);
  }
}
