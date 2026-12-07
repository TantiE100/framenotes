import { ChangeDetectionStrategy, Component, computed, Injector, inject } from "@angular/core";
import { LucideCheck, LucideMessageSquare } from "@lucide/angular";
import type { Decision } from "../../core/contract/types";
import { Button } from "../../shared/button";
import { Modal } from "../../shared/modal";
import { DecideDialog } from "./decide";
import { ReviewStore } from "./store";

@Component({
  selector: "fn-decisions",
  changeDetection: ChangeDetectionStrategy.OnPush,
  imports: [Button, LucideCheck, LucideMessageSquare],
  template: `
    @if (visible()) {
      <div class="group" animate.enter="fade-in">
        <button
          fnButton
          type="button"
          [disabled]="!can().request_changes"
          [attr.title]="can().request_changes ? null : reason"
          (click)="open('changes_requested')"
        >
          <svg lucideMessageSquare size="16"></svg>
          Pedir cambios
        </button>
        <button fnButton variant="primary" type="button" [disabled]="!can().approve" (click)="open('approved')">
          <svg lucideCheck size="16"></svg>
          Aprobar
        </button>
      </div>
      @if (!can().request_changes) {
        <p class="reason">{{ reason }}</p>
      }
    }
  `,
  styles: `
    :host {
      display: flex;
      flex-direction: column;
      align-items: flex-end;
      gap: 4px;
    }
    .group {
      display: flex;
      gap: 8px;
    }
    .reason {
      max-width: 34ch;
      color: var(--ink-soft);
      font-size: 12px;
      text-align: right;
    }
    @media (max-width: 959px) {
      :host {
        align-items: stretch;
      }
      .group > * {
        flex: 1;
      }
      .reason {
        max-width: none;
        text-align: center;
      }
    }
  `,
})
export class Decisions {
  private readonly store = inject(ReviewStore);
  private readonly modal = inject(Modal);
  private readonly injector = inject(Injector);

  protected readonly reason = "Aún no hay comentarios nuevos ni tareas abiertas para enviar.";
  protected readonly can = computed(() => {
    const can = this.store.versionData()?.can;
    return {
      request_changes: can?.request_changes ?? false,
      approve: can?.approve ?? false,
    };
  });
  protected readonly visible = computed(
    () => !this.store.editorActor() && (this.can().request_changes || this.can().approve),
  );

  protected open(decision: Decision): void {
    this.modal.open(DecideDialog, {
      label: decision === "changes_requested" ? "Pedir cambios" : "Aprobar versión",
      data: { decision },
      injector: this.injector,
    });
  }
}
