import { ChangeDetectionStrategy, Component, computed, effect, inject } from '@angular/core';
import { CurrentUser } from '../../core/current-user';
import { ReviewComment } from '../../core/models';
import { toTimecode } from '../../core/timecode';
import { MESSAGES } from '../../messages';
import { ShortDatePipe, initials } from '../../shared/format';
import { Icon } from '../../shared/icon';
import { CommentComposer } from './comment-composer';
import { CommentFilter, ReviewSession } from './review-session';

@Component({
  selector: 'fn-comment-panel',
  changeDetection: ChangeDetectionStrategy.OnPush,
  imports: [CommentComposer, Icon, ShortDatePipe],
  template: `
    <header>
      <h2>{{ t.title }}</h2>
      <div class="filters" role="tablist">
        @for (f of filters(); track f.id) {
          <button
            type="button"
            role="tab"
            [class.on]="session.filter() === f.id"
            [attr.aria-selected]="session.filter() === f.id"
            (click)="session.filter.set(f.id)"
          >
            {{ f.label }} <span>{{ f.count }}</span>
          </button>
        }
      </div>
    </header>

    <ol class="list">
      @for (comment of session.visibleComments(); track comment.id) {
        <li
          [id]="'comment-' + comment.id"
          class="item"
          [class.selected]="session.selectedId() === comment.id"
          [class.active]="session.activeIds().has(comment.id)"
          [class.resolved]="comment.resolved"
          (click)="session.select(comment)"
        >
          <div class="head">
            <span class="avatar" [class.editor]="comment.role === 'editor'">
              {{ initials(comment.author) }}
            </span>
            <div class="who">
              <strong>{{ comment.author }}</strong>
              <span
                >{{ comment.role === 'client' ? t.client : t.editor }} ·
                {{ comment.createdAt | shortDate }}</span
              >
            </div>
            <span class="tc">{{ timecode(comment.frame) }}</span>
          </div>

          <p>{{ comment.text }}</p>

          <div class="foot">
            @if (comment.strokes.length) {
              <span class="tag"><fn-icon name="pen" [size]="12" /> {{ t.annotation }}</span>
            }
            <span class="spacer"></span>
            @if (user.role() === 'editor') {
              <button
                type="button"
                class="resolve"
                [class.done]="comment.resolved"
                (click)="$event.stopPropagation(); session.toggleResolved(comment)"
              >
                <fn-icon [name]="comment.resolved ? 'check-circle' : 'circle'" [size]="15" />
                {{ comment.resolved ? t.resolved : t.markResolved }}
              </button>
            } @else if (comment.resolved) {
              <span class="state done"
                ><fn-icon name="check-circle" [size]="14" /> {{ t.resolved }}</span
              >
            } @else {
              <span class="state">{{ t.pending }}</span>
            }
            @if (isMine(comment) && session.version()?.status !== 'approved') {
              <button
                type="button"
                class="icon-btn"
                [title]="t.delete"
                (click)="$event.stopPropagation(); session.remove(comment)"
              >
                <fn-icon name="trash" [size]="14" />
              </button>
            }
          </div>
        </li>
      } @empty {
        <li class="empty">
          <fn-icon name="message" [size]="28" />
          @if (session.comments().length) {
            <p>{{ t.emptyFilter }}</p>
          } @else {
            <p>{{ t.emptyTitle }}<br />{{ t.emptyHint }}</p>
          }
        </li>
      }
    </ol>

    @if (session.version()?.status !== 'approved') {
      <fn-comment-composer />
    } @else {
      <div class="locked">
        <fn-icon name="check-circle" [size]="16" />
        {{ t.locked }}
      </div>
    }
  `,
  styles: `
    :host {
      display: flex;
      flex-direction: column;
      min-height: 0;
      background: var(--surface-1);
      border-left: 1px solid var(--border);
    }
    header {
      padding: 16px 16px 12px;
      border-bottom: 1px solid var(--border);
    }
    h2 {
      margin: 0 0 12px;
      font-size: 15px;
      font-weight: 600;
    }
    .filters {
      display: flex;
      gap: 2px;
      padding: 3px;
      border-radius: 9px;
      background: var(--surface-0);
    }
    .filters button {
      flex: 1;
      height: 28px;
      border: 0;
      border-radius: 7px;
      background: transparent;
      color: var(--text-muted);
      font: 500 12px var(--font);
      cursor: pointer;
    }
    .filters button span {
      margin-left: 4px;
      opacity: 0.7;
    }
    .filters button.on {
      background: var(--surface-2);
      color: var(--text);
    }
    .list {
      flex: 1;
      overflow-y: auto;
      margin: 0;
      padding: 8px;
      list-style: none;
    }
    .item {
      position: relative;
      padding: 12px;
      margin-bottom: 4px;
      border: 1px solid transparent;
      border-radius: 10px;
      cursor: pointer;
      transition:
        background 0.12s,
        border-color 0.12s;
    }
    .item:hover {
      background: var(--surface-2);
    }
    .item.active::before {
      content: '';
      position: absolute;
      left: 0;
      top: 12px;
      bottom: 12px;
      width: 3px;
      border-radius: 2px;
      background: var(--accent);
    }
    .item.selected {
      border-color: var(--accent);
      background: var(--accent-soft);
    }
    .item.resolved p,
    .item.resolved .who strong {
      color: var(--text-muted);
    }
    .head {
      display: flex;
      align-items: center;
      gap: 10px;
    }
    .avatar {
      display: grid;
      place-items: center;
      width: 30px;
      height: 30px;
      border-radius: 50%;
      background: var(--warning);
      color: #1a1300;
      font: 700 11px var(--font);
      flex-shrink: 0;
    }
    .avatar.editor {
      background: var(--info);
      color: #001233;
    }
    .who {
      display: flex;
      flex-direction: column;
      min-width: 0;
      flex: 1;
    }
    .who strong {
      font-size: 13px;
      font-weight: 600;
    }
    .who span {
      color: var(--text-muted);
      font-size: 11px;
    }
    .tc {
      padding: 3px 7px;
      border-radius: 6px;
      background: var(--surface-0);
      color: var(--accent);
      font: 600 11px var(--font-mono);
    }
    p {
      margin: 10px 0 8px;
      font-size: 13.5px;
      line-height: 1.5;
    }
    .foot {
      display: flex;
      align-items: center;
      gap: 8px;
      min-height: 26px;
    }
    .spacer {
      flex: 1;
    }
    .tag,
    .state {
      display: inline-flex;
      align-items: center;
      gap: 4px;
      color: var(--text-muted);
      font-size: 11.5px;
    }
    .state {
      color: var(--warning);
    }
    .state.done {
      color: var(--success);
    }
    .resolve {
      display: inline-flex;
      align-items: center;
      gap: 6px;
      height: 26px;
      padding: 0 10px;
      border: 1px solid var(--border);
      border-radius: 7px;
      background: var(--surface-1);
      color: var(--text);
      font: 500 12px var(--font);
      cursor: pointer;
    }
    .resolve:hover {
      border-color: var(--success);
    }
    .resolve.done {
      border-color: transparent;
      background: var(--success-soft);
      color: var(--success);
    }
    .icon-btn {
      display: grid;
      place-items: center;
      width: 26px;
      height: 26px;
      border: 0;
      border-radius: 6px;
      background: transparent;
      color: var(--text-muted);
      cursor: pointer;
    }
    .icon-btn:hover {
      background: var(--danger-soft);
      color: var(--danger);
    }
    .empty {
      display: flex;
      flex-direction: column;
      align-items: center;
      padding: 48px 24px;
      color: var(--text-muted);
      text-align: center;
    }
    .locked {
      display: flex;
      align-items: center;
      gap: 8px;
      padding: 16px;
      border-top: 1px solid var(--border);
      color: var(--success);
      font-size: 13px;
    }
  `,
})
export class CommentPanel {
  protected readonly t = MESSAGES.comments;
  protected readonly session = inject(ReviewSession);
  protected readonly user = inject(CurrentUser);
  protected readonly initials = initials;

  protected readonly filters = computed<{ id: CommentFilter; label: string; count: number }[]>(
    () => {
      const all = this.session.comments();
      const open = this.session.openCount();
      return [
        { id: 'all', label: this.t.filterAll, count: all.length },
        { id: 'open', label: this.t.filterOpen, count: open },
        { id: 'resolved', label: this.t.filterResolved, count: all.length - open },
      ];
    },
  );

  constructor() {
    effect(() => {
      const id = this.session.selectedId();
      if (id) {
        queueMicrotask(() =>
          document
            .getElementById('comment-' + id)
            ?.scrollIntoView({ block: 'nearest', behavior: 'smooth' }),
        );
      }
    });
  }

  protected timecode(frame: number) {
    return toTimecode(frame, this.session.fps());
  }

  protected isMine(comment: ReviewComment) {
    return comment.author === this.user.user().name;
  }
}
