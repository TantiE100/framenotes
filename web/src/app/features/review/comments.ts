import { ChangeDetectionStrategy, Component, computed, inject, signal } from "@angular/core";
import { LucideMessageSquare, LucidePencilLine, LucideTrash2 } from "@lucide/angular";
import type { Comment } from "../../core/contract/types";
import { toApiError } from "../../core/errors";
import { Button } from "../../shared/button";
import { Notice } from "../../shared/notice";
import { Skeleton } from "../../shared/skeleton";
import { Tag } from "../../shared/tag";
import { Composer } from "./composer";
import { ReviewStore } from "./store";
import { Thumb } from "./thumb";
import { formatTimecode } from "./time.model";

@Component({
  selector: "fn-comments",
  changeDetection: ChangeDetectionStrategy.OnPush,
  imports: [Button, Composer, Notice, Skeleton, Tag, Thumb, LucideMessageSquare, LucidePencilLine, LucideTrash2],
  template: `
    <div class="wrap">
      <fn-composer />

      @if (problem(); as message) {
        <fn-notice tone="error">{{ message }}</fn-notice>
      }

      @if (store.comments.hasValue()) {
        @if (store.commentList().length === 0) {
          <div class="empty fade-in">
            <svg lucideMessageSquare size="26" class="glyph"></svg>
            <p class="lead">Todavía no hay comentarios</p>
            <p class="hint">{{ emptyHint() }}</p>
          </div>
        } @else {
          <ul class="list">
            @for (comment of store.commentList(); track comment.id) {
              <li
                class="item"
                animate.enter="rise-in"
                [class.focused]="store.focused() === comment.id"
                [class.highlight]="store.highlighted().includes(comment.id)"
              >
                <button type="button" class="open" (click)="store.focusComment(comment)">
                  <span class="line">
                    <span class="time mono">{{ timecode(comment.frame) }}</span>
                    <span class="author">{{ comment.author }}</span>
                    @if (comment.no_change) {
                      <fn-tag tone="unconfirmed">Sin cambio pedido</fn-tag>
                    }
                  </span>
                  <span class="body">{{ comment.body }}</span>
                  <fn-thumb class="thumb" [strokes]="comment.drawing" [ratio]="ratio()" />
                </button>
                @if (canEdit()) {
                  <div class="actions">
                    @if (confirming() === comment.id) {
                      <span class="ask">¿Borrar este comentario?</span>
                      <button fnButton variant="danger" size="sm" type="button" [loading]="removing()" (click)="remove(comment)">
                        Sí, borrar
                      </button>
                      <button fnButton variant="ghost" size="sm" type="button" (click)="confirming.set(null)">No</button>
                    } @else {
                      <button fnButton variant="ghost" size="sm" type="button" (click)="store.startEdit(comment)">
                        <svg lucidePencilLine size="14"></svg>
                        Editar
                      </button>
                      <button fnButton variant="ghost" size="sm" type="button" (click)="confirming.set(comment.id)">
                        <svg lucideTrash2 size="14"></svg>
                        Borrar
                      </button>
                    }
                  </div>
                }
              </li>
            }
          </ul>
        }
      } @else if (store.comments.error()) {
        <fn-notice tone="error">
          {{ loadError() }}
          <button action fnButton size="sm" type="button" (click)="store.comments.reload()">Reintentar</button>
        </fn-notice>
      } @else {
        <div class="skeletons" aria-busy="true" aria-label="Cargando comentarios">
          @for (n of [1, 2, 3]; track n) {
            <div class="ghost">
              <fn-skeleton width="40%" />
              <fn-skeleton width="90%" />
              <fn-skeleton height="72px" />
            </div>
          }
        </div>
      }
    </div>
  `,
  styles: `
    .wrap {
      display: flex;
      flex-direction: column;
      gap: 12px;
      padding: 14px;
    }
    .list,
    .skeletons {
      display: flex;
      flex-direction: column;
      gap: 10px;
      margin: 0;
      padding: 0;
      list-style: none;
    }
    .item,
    .ghost {
      background: var(--surface);
      border: 1px solid var(--border);
      border-radius: var(--radius);
      transition:
        border-color var(--fast) var(--ease),
        box-shadow var(--fast) var(--ease),
        background var(--fast) var(--ease);
    }
    .ghost {
      display: flex;
      flex-direction: column;
      gap: 10px;
      padding: 14px;
    }
    .item:hover {
      border-color: #d6d2ca;
    }
    .item.focused {
      border-color: var(--accent);
      box-shadow: 0 0 0 3px var(--accent-soft);
    }
    .item.highlight {
      background: var(--accent-soft);
      border-color: var(--accent-line);
    }
    .open {
      display: grid;
      width: 100%;
      gap: 8px;
      padding: 12px 14px;
      background: none;
      border: 0;
      border-radius: var(--radius);
      text-align: left;
    }
    .line {
      display: flex;
      flex-wrap: wrap;
      align-items: center;
      gap: 8px;
    }
    .time {
      padding: 1px 7px;
      background: var(--accent-soft);
      border-radius: 6px;
      color: color-mix(in srgb, var(--accent) 85%, black);
      font-size: 12px;
      font-weight: 600;
    }
    .author {
      font-size: 13px;
      font-weight: 600;
    }
    .body {
      overflow-wrap: anywhere;
      white-space: pre-wrap;
    }
    .thumb {
      width: min(100%, 220px);
    }
    .actions {
      display: flex;
      flex-wrap: wrap;
      align-items: center;
      gap: 4px;
      padding: 0 8px 8px;
    }
    .ask {
      margin-right: 4px;
      color: var(--ink-soft);
      font-size: 13px;
    }
    .empty {
      display: flex;
      flex-direction: column;
      align-items: center;
      gap: 4px;
      padding: 36px 16px;
      text-align: center;
    }
    .glyph {
      color: var(--accent);
    }
    .lead {
      font-weight: 600;
    }
    .hint {
      max-width: 32ch;
      color: var(--ink-soft);
      font-size: 14px;
    }
  `,
})
export class Comments {
  protected readonly store = inject(ReviewStore);

  protected readonly confirming = signal<number | null>(null);
  protected readonly removing = signal(false);
  protected readonly problem = signal<string | null>(null);

  protected readonly ratio = computed(() => {
    const media = this.store.media();
    return media === null ? 16 / 9 : media.width / media.height;
  });
  protected readonly canEdit = computed(() => this.store.versionData()?.can.comment ?? false);
  protected readonly emptyHint = computed(() => {
    if (this.canEdit()) {
      return "Pausa el video en un cuadro y pulsa «Comentar» para dejar el primero.";
    }
    return this.store.editorActor()
      ? "Cuando el cliente comente un cuadro, aparecerá aquí."
      : "Esta versión no tiene comentarios.";
  });
  protected readonly loadError = computed(() => toApiError(this.store.comments.error()).message);

  protected timecode(frame: number): string {
    const rate = this.store.rate();
    return rate === null ? "" : formatTimecode(frame, rate);
  }

  protected async remove(comment: Comment): Promise<void> {
    this.removing.set(true);
    this.problem.set(null);
    try {
      await this.store.deleteComment(comment);
      this.confirming.set(null);
    } catch (error) {
      this.problem.set(toApiError(error).message);
    } finally {
      this.removing.set(false);
    }
  }
}
