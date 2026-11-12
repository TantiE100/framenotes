import { ChangeDetectionStrategy, Component, inject, signal } from '@angular/core';
import { FormsModule } from '@angular/forms';
import { DrawTool } from '../../core/models';
import { MESSAGES } from '../../messages';
import { Icon, IconName } from '../../shared/icon';
import { ANNOTATION_COLORS, ReviewSession } from './review-session';

@Component({
  selector: 'fn-comment-composer',
  changeDetection: ChangeDetectionStrategy.OnPush,
  imports: [FormsModule, Icon],
  template: `
    <div class="anchor">
      <fn-icon name="clock" [size]="14" />
      {{ t.commentAt }} <strong>{{ session.timecode() }}</strong>
      @if (session.draft().length) {
        <span class="badge">{{ t.strokes(session.draft().length) }}</span>
      }
    </div>

    <textarea
      rows="3"
      [placeholder]="t.placeholder"
      [(ngModel)]="text"
      (focus)="session.pause()"
      (keydown.enter)="onEnter($event)"
    ></textarea>

    <div class="toolbar">
      <div class="tools">
        @for (tool of tools; track tool.id) {
          <button
            type="button"
            class="tool"
            [class.on]="session.tool() === tool.id"
            [title]="tool.label"
            (click)="session.setTool(tool.id)"
          >
            <fn-icon [name]="tool.icon" [size]="16" />
          </button>
        }
        @if (session.drawing()) {
          <span class="divider"></span>
          @for (color of colors; track color) {
            <button
              type="button"
              class="swatch"
              [class.on]="session.color() === color"
              [style.background]="color"
              [attr.aria-label]="t.color + ' ' + color"
              (click)="session.color.set(color)"
            ></button>
          }
        }
        @if (session.draft().length) {
          <span class="divider"></span>
          <button type="button" class="tool" [title]="t.undoStroke" (click)="session.undoStroke()">
            <fn-icon name="undo" [size]="16" />
          </button>
          <button
            type="button"
            class="tool"
            [title]="t.discardDrawing"
            (click)="session.clearDraft()"
          >
            <fn-icon name="trash" [size]="16" />
          </button>
        }
      </div>
      <button type="button" class="send" [disabled]="!text().trim()" (click)="submit()">
        <fn-icon name="send" [size]="15" />
        {{ t.send }}
      </button>
    </div>
  `,
  styles: `
    :host {
      display: block;
      padding: 14px 16px 16px;
      border-top: 1px solid var(--border);
      background: var(--surface-1);
    }
    .anchor {
      display: flex;
      align-items: center;
      gap: 6px;
      margin-bottom: 8px;
      color: var(--text-muted);
      font-size: 12px;
    }
    .anchor strong {
      color: var(--accent);
      font: 600 12px var(--font-mono);
    }
    .badge {
      margin-left: auto;
      padding: 2px 8px;
      border-radius: 999px;
      background: var(--accent-soft);
      color: var(--accent);
      font-size: 11px;
    }
    textarea {
      width: 100%;
      resize: none;
      padding: 10px 12px;
      border: 1px solid var(--border);
      border-radius: 10px;
      background: var(--surface-0);
      color: var(--text);
      font: 14px/1.45 var(--font);
    }
    textarea:focus {
      outline: none;
      border-color: var(--accent);
      box-shadow: 0 0 0 3px var(--accent-soft);
    }
    .toolbar {
      display: flex;
      align-items: center;
      justify-content: space-between;
      gap: 8px;
      margin-top: 10px;
    }
    .tools {
      display: flex;
      align-items: center;
      gap: 4px;
      flex-wrap: wrap;
    }
    .tool {
      display: grid;
      place-items: center;
      width: 30px;
      height: 30px;
      border: 0;
      border-radius: 8px;
      background: transparent;
      color: var(--text-muted);
      cursor: pointer;
    }
    .tool:hover {
      background: var(--surface-2);
      color: var(--text);
    }
    .tool.on {
      background: var(--accent-soft);
      color: var(--accent);
    }
    .swatch {
      width: 16px;
      height: 16px;
      margin: 0 2px;
      padding: 0;
      border: 2px solid transparent;
      border-radius: 50%;
      box-shadow: 0 0 0 1px var(--border);
      cursor: pointer;
    }
    .swatch.on {
      box-shadow: 0 0 0 2px var(--text);
    }
    .divider {
      width: 1px;
      height: 18px;
      margin: 0 4px;
      background: var(--border);
    }
    .send {
      display: inline-flex;
      align-items: center;
      gap: 6px;
      height: 32px;
      padding: 0 14px;
      border: 0;
      border-radius: 8px;
      background: var(--accent);
      color: #fff;
      font: 600 13px var(--font);
      cursor: pointer;
    }
    .send:disabled {
      opacity: 0.4;
      cursor: not-allowed;
    }
  `,
})
export class CommentComposer {
  protected readonly t = MESSAGES.composer;
  protected readonly session = inject(ReviewSession);
  protected readonly text = signal('');
  protected readonly colors = ANNOTATION_COLORS;
  protected readonly tools: { id: DrawTool; icon: IconName; label: string }[] = [
    { id: 'pen', icon: 'pen', label: MESSAGES.composer.pen },
    { id: 'arrow', icon: 'arrow', label: MESSAGES.composer.arrow },
    { id: 'rect', icon: 'rect', label: MESSAGES.composer.rect },
  ];

  protected onEnter(event: Event) {
    if ((event as KeyboardEvent).shiftKey) return;
    event.preventDefault();
    this.submit();
  }

  private sending = false;

  protected async submit() {
    if (!this.text().trim() || this.sending) return;
    this.sending = true;
    try {
      if (await this.session.submit(this.text())) this.text.set('');
    } finally {
      this.sending = false;
    }
  }
}
