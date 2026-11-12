import {
  ChangeDetectionStrategy,
  Component,
  ElementRef,
  computed,
  inject,
  signal,
  viewChild,
} from '@angular/core';
import { ReviewComment } from '../../core/models';
import { toTimecode } from '../../core/timecode';
import { MESSAGES } from '../../messages';
import { initials } from '../../shared/format';
import { ReviewSession } from './review-session';

@Component({
  selector: 'fn-timeline',
  changeDetection: ChangeDetectionStrategy.OnPush,
  template: `
    <div
      #track
      class="track"
      (pointerdown)="scrubStart($event)"
      (pointermove)="scrubMove($event)"
      (pointerup)="scrubEnd($event)"
      (pointercancel)="scrubEnd($event)"
      (pointerleave)="hoverFrame.set(null)"
    >
      <div class="rail">
        <div class="fill" [style.width.%]="progress()"></div>
      </div>
      <div class="playhead" [style.left.%]="progress()"></div>
      @if (hoverFrame(); as frame) {
        <div class="tip" [style.left.%]="percent(frame)">{{ timecode(frame) }}</div>
      }
    </div>
    <div class="markers">
      @for (comment of session.comments(); track comment.id) {
        <button
          type="button"
          class="marker"
          [class.resolved]="comment.resolved"
          [class.editor]="comment.role === 'editor'"
          [class.selected]="session.selectedId() === comment.id"
          [style.left.%]="percent(comment.frame)"
          [attr.aria-label]="t.goToComment + ' ' + timecode(comment.frame)"
          [title]="
            comment.author +
            ' · ' +
            timecode(comment.frame) +
            '
' +
            comment.text
          "
          (click)="session.select(comment)"
        >
          {{ initials(comment) }}
        </button>
      }
    </div>
  `,
  styles: `
    :host {
      display: block;
      user-select: none;
    }
    .track {
      position: relative;
      height: 22px;
      cursor: pointer;
      touch-action: none;
    }
    .rail {
      position: absolute;
      left: 0;
      right: 0;
      top: 9px;
      height: 4px;
      border-radius: 2px;
      background: var(--surface-3);
      overflow: hidden;
      transition:
        height 0.12s,
        top 0.12s;
    }
    .track:hover .rail {
      top: 8px;
      height: 6px;
    }
    .fill {
      height: 100%;
      background: var(--accent);
    }
    .playhead {
      position: absolute;
      top: 4px;
      width: 2px;
      height: 14px;
      margin-left: -1px;
      border-radius: 1px;
      background: var(--text);
      box-shadow: 0 0 0 1px rgba(0, 0, 0, 0.4);
    }
    .tip {
      position: absolute;
      bottom: 24px;
      transform: translateX(-50%);
      padding: 3px 6px;
      border-radius: 4px;
      background: var(--surface-3);
      color: var(--text);
      font: 500 11px/1 var(--font-mono);
      white-space: nowrap;
      pointer-events: none;
    }
    .markers {
      position: relative;
      height: 24px;
      margin-top: 2px;
    }
    .marker {
      position: absolute;
      top: 0;
      width: 20px;
      height: 20px;
      margin-left: -10px;
      padding: 0;
      border: 2px solid var(--surface-1);
      border-radius: 50%;
      background: var(--warning);
      color: #1a1300;
      font: 700 9px/16px var(--font);
      text-align: center;
      cursor: pointer;
      transition: transform 0.12s;
    }
    .marker.editor {
      background: var(--info);
      color: #001233;
    }
    .marker.resolved {
      background: var(--surface-3);
      color: var(--text-muted);
    }
    .marker:hover,
    .marker.selected {
      transform: scale(1.2);
      z-index: 1;
    }
    .marker.selected {
      border-color: var(--text);
    }
  `,
})
export class Timeline {
  protected readonly t = MESSAGES.timeline;
  protected readonly session = inject(ReviewSession);
  private readonly track = viewChild.required<ElementRef<HTMLElement>>('track');
  protected readonly hoverFrame = signal<number | null>(null);
  private scrubbing = false;

  protected readonly progress = computed(() => this.percent(this.session.frame()));

  protected percent(frame: number) {
    const total = this.session.totalFrames();
    return total > 1 ? (frame / (total - 1)) * 100 : 0;
  }

  protected timecode(frame: number) {
    return toTimecode(frame, this.session.fps());
  }

  protected readonly initials = (comment: ReviewComment) => initials(comment.author);

  protected scrubStart(event: PointerEvent) {
    this.scrubbing = true;
    this.track().nativeElement.setPointerCapture(event.pointerId);
    this.session.pause();
    this.session.seekFrame(this.frameAtPointer(event));
  }

  protected scrubMove(event: PointerEvent) {
    const frame = this.frameAtPointer(event);
    this.hoverFrame.set(frame);
    if (this.scrubbing) this.session.seekFrame(frame);
  }

  protected scrubEnd(event: PointerEvent) {
    this.scrubbing = false;
    this.track().nativeElement.releasePointerCapture(event.pointerId);
  }

  private frameAtPointer(event: PointerEvent) {
    const rect = this.track().nativeElement.getBoundingClientRect();
    const ratio = Math.min(Math.max((event.clientX - rect.left) / rect.width, 0), 1);
    return Math.round(ratio * Math.max(this.session.totalFrames() - 1, 0));
  }
}
