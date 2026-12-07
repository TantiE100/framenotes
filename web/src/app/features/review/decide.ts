import { DIALOG_DATA } from "@angular/cdk/dialog";
import { ChangeDetectionStrategy, Component, computed, inject, signal, viewChild } from "@angular/core";
import type { Decision } from "../../core/contract/types";
import { toApiError } from "../../core/errors";
import { Button } from "../../shared/button";
import { ModalShell } from "../../shared/modal";
import { Notice } from "../../shared/notice";
import { Identity } from "./identity";
import { ReviewStore } from "./store";
import { pluralize } from "./tasks.model";

export interface DecideData {
  readonly decision: Decision;
}

@Component({
  selector: "fn-decide",
  changeDetection: ChangeDetectionStrategy.OnPush,
  imports: [Button, ModalShell, Notice],
  template: `
    <fn-modal [title]="title()" [locked]="busy()">
      <div class="body">
        @if (data.decision === "changes_requested") {
          <p>Vas a enviar al editor:</p>
          <ul>
            <li>{{ comments() }}</li>
            <li>{{ tasks() }}</li>
          </ul>
          <p class="note">La ronda se cierra y no podrás agregar más comentarios hasta la próxima versión.</p>
        } @else {
          <p>
            Vas a aprobar la versión {{ store.number() }} a nombre de <strong>{{ identity.name() }}</strong
            >.
          </p>
          <p>{{ pending() }}</p>
          <p class="note">La aprobación es final y el proyecto no admitirá versiones nuevas.</p>
        }
        @if (problem(); as message) {
          <fn-notice tone="error">{{ message }}</fn-notice>
        }
      </div>
      <ng-container footer>
        <button fnButton variant="ghost" type="button" [disabled]="busy()" (click)="shell().dismiss()">Cancelar</button>
        <button fnButton variant="primary" type="button" [loading]="busy()" (click)="confirm()">{{ action() }}</button>
      </ng-container>
    </fn-modal>
  `,
  styles: `
    .body {
      display: flex;
      flex-direction: column;
      gap: 10px;
    }
    ul {
      margin: 0;
      padding-left: 20px;
    }
    .note {
      color: var(--ink-soft);
      font-size: 14px;
    }
  `,
})
export class DecideDialog {
  protected readonly data = inject<DecideData>(DIALOG_DATA);
  protected readonly store = inject(ReviewStore);
  protected readonly identity = inject(Identity);
  protected readonly shell = viewChild.required(ModalShell);

  protected readonly busy = signal(false);
  protected readonly problem = signal<string | null>(null);

  protected readonly title = computed(() =>
    this.data.decision === "changes_requested" ? "Pedir cambios" : "Aprobar versión",
  );
  protected readonly action = computed(() =>
    this.data.decision === "changes_requested" ? "Enviar cambios" : "Aprobar",
  );
  protected readonly comments = computed(() =>
    pluralize(this.store.versionData()?.new_comments ?? 0, "comentario nuevo", "comentarios nuevos"),
  );
  protected readonly tasks = computed(() =>
    pluralize(this.store.versionData()?.open_tasks ?? 0, "tarea abierta", "tareas abiertas"),
  );
  protected readonly pending = computed(() => {
    const open = this.store.versionData()?.open_tasks ?? 0;
    return open === 0
      ? "No quedan tareas abiertas."
      : `${pluralize(open, "tarea sigue abierta", "tareas siguen abiertas")}.`;
  });

  protected async confirm(): Promise<void> {
    this.busy.set(true);
    this.problem.set(null);
    try {
      await this.store.decide(this.data.decision);
      this.shell().dismiss();
    } catch (error) {
      this.problem.set(toApiError(error).message);
    } finally {
      this.busy.set(false);
    }
  }
}
