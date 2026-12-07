import {
  afterRenderEffect,
  ChangeDetectionStrategy,
  Component,
  computed,
  type ElementRef,
  inject,
  viewChild,
} from "@angular/core";
import { limits } from "../../core/contract/limits.gen";
import { Button } from "../../shared/button";
import { Field } from "../../shared/field";
import { Notice } from "../../shared/notice";
import { ReviewStore } from "./store";
import { formatTimecode } from "./time.model";

@Component({
  selector: "fn-composer",
  changeDetection: ChangeDetectionStrategy.OnPush,
  imports: [Button, Field, Notice],
  template: `
    @if (store.draft(); as draft) {
      <form class="composer" novalidate (submit)="submit($event)" aria-label="Comentario">
        <div class="top">
          <h3>{{ draft.editing === null ? "Nuevo comentario" : "Editar comentario" }}</h3>
          <span class="time mono">{{ timecode() }}</span>
        </div>
        <fn-field label="Comentario" for="comment-body" [error]="bodyError()" [hint]="hint()">
          <textarea
            #body
            id="comment-body"
            class="fn-input"
            rows="2"
            [maxLength]="max"
            [value]="draft.body"
            [attr.aria-invalid]="bodyError() ? 'true' : null"
            [attr.aria-describedby]="bodyError() ? 'comment-body-error' : null"
            (input)="store.setBody($any($event.target).value)"
          ></textarea>
        </fn-field>
        @if (otherError(); as message) {
          <fn-notice tone="error">{{ message }}</fn-notice>
        }
        <div class="buttons">
          <button fnButton variant="ghost" type="button" [disabled]="store.saving()" (click)="store.cancelDraft()">
            Cancelar
          </button>
          <button fnButton variant="primary" type="submit" [loading]="store.saving()">Guardar</button>
        </div>
      </form>
    }
  `,
  styles: `
    .composer {
      display: flex;
      flex-direction: column;
      gap: 12px;
      padding: 14px;
      background: var(--accent-soft);
      border: 1px solid var(--accent-line);
      border-radius: var(--radius);
    }
    .top {
      display: flex;
      align-items: center;
      justify-content: space-between;
    }
    h3 {
      font-size: 14px;
    }
    .time {
      padding: 2px 8px;
      background: var(--surface);
      border-radius: 6px;
      font-size: 13px;
    }
    .buttons {
      display: flex;
      justify-content: flex-end;
      gap: 8px;
    }
    @media (max-width: 959px) {
      .composer {
        position: fixed;
        right: 0;
        bottom: 0;
        left: 0;
        z-index: 30;
        gap: 8px;
        padding: 12px 14px calc(12px + env(safe-area-inset-bottom));
        background: var(--surface);
        border-width: 1px 0 0;
        border-color: var(--accent-line);
        border-radius: 16px 16px 0 0;
        box-shadow: 0 -10px 30px rgb(28 27 25 / 14%);
        animation: sheet var(--slow) var(--ease);
      }
      @keyframes sheet {
        from {
          opacity: 0;
          transform: translateY(24px);
        }
      }
    }
  `,
})
export class Composer {
  protected readonly store = inject(ReviewStore);
  private readonly body = viewChild<ElementRef<HTMLTextAreaElement>>("body");

  protected readonly max = limits.CommentInput.body.maxLength;
  protected readonly timecode = computed(() => {
    const draft = this.store.draft();
    const rate = this.store.rate();
    return draft === null || rate === null ? "" : formatTimecode(draft.frame, rate);
  });
  protected readonly hint = computed(() => {
    const draft = this.store.draft();
    return draft !== null && draft.strokes.length === 0
      ? "Puedes dibujar sobre el video para señalar el cuadro."
      : null;
  });
  protected readonly bodyError = computed(() => {
    const error = this.store.draftError();
    return error !== null && error.field === "body" ? error.message : null;
  });
  protected readonly otherError = computed(() => {
    const error = this.store.draftError();
    return error !== null && error.field !== "body" ? error.message : null;
  });

  constructor() {
    afterRenderEffect(() => {
      const element = this.body()?.nativeElement;
      if (element !== undefined && window.matchMedia("(pointer: fine)").matches) {
        element.focus();
      }
    });
  }

  protected submit(event: Event): void {
    event.preventDefault();
    void this.store.saveDraft();
  }
}
