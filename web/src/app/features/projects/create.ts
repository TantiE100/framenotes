import { ChangeDetectionStrategy, Component, inject, signal, viewChild } from "@angular/core";
import { Router } from "@angular/router";
import { Api } from "../../core/api";
import { limits } from "../../core/contract/limits.gen";
import type { ProjectDetail } from "../../core/contract/types";
import { toApiError } from "../../core/errors";
import { Button } from "../../shared/button";
import { Field } from "../../shared/field";
import { ModalShell } from "../../shared/modal";
import { Notice } from "../../shared/notice";

@Component({
  selector: "fn-new-project",
  changeDetection: ChangeDetectionStrategy.OnPush,
  imports: [Button, Field, ModalShell, Notice],
  template: `
    <fn-modal title="Nuevo proyecto" [locked]="busy()">
      <form id="new-project" novalidate (submit)="submit($event)">
        <div class="stack">
          <fn-field label="Nombre del proyecto" for="project-name" [error]="errors().name ?? null">
            <input
              id="project-name"
              class="fn-input"
              type="text"
              autocomplete="off"
              [maxLength]="max.name"
              [value]="name()"
              [attr.aria-invalid]="errors().name ? 'true' : null"
              (input)="name.set($any($event.target).value)"
            />
          </fn-field>
          <fn-field label="Cliente" for="project-client" [error]="errors().client ?? null">
            <input
              id="project-client"
              class="fn-input"
              type="text"
              autocomplete="off"
              [maxLength]="max.client"
              [value]="client()"
              [attr.aria-invalid]="errors().client ? 'true' : null"
              (input)="client.set($any($event.target).value)"
            />
          </fn-field>
          @if (failure(); as message) {
            <fn-notice tone="error">{{ message }}</fn-notice>
          }
        </div>
      </form>
      <ng-container footer>
        <button fnButton variant="ghost" type="button" [disabled]="busy()" (click)="shell().dismiss()">Cancelar</button>
        <button fnButton variant="primary" type="submit" form="new-project" [loading]="busy()">Crear proyecto</button>
      </ng-container>
    </fn-modal>
  `,
  styles: `
    .stack {
      display: flex;
      flex-direction: column;
      gap: 16px;
    }
  `,
})
export class NewProject {
  private readonly api = inject(Api);
  private readonly router = inject(Router);
  protected readonly shell = viewChild.required(ModalShell);

  protected readonly max = { name: limits.ProjectInput.name.maxLength, client: limits.ProjectInput.client.maxLength };
  protected readonly name = signal("");
  protected readonly client = signal("");
  protected readonly busy = signal(false);
  protected readonly errors = signal<{ name?: string; client?: string }>({});
  protected readonly failure = signal<string | null>(null);

  protected async submit(event: Event): Promise<void> {
    event.preventDefault();
    this.errors.set({});
    this.failure.set(null);
    this.busy.set(true);
    try {
      const project = await this.api.post<ProjectDetail>("/api/projects", {
        name: this.name(),
        client: this.client(),
      });
      this.shell().dismiss();
      await this.router.navigate(["/projects", project.id]);
    } catch (error) {
      const failure = toApiError(error);
      if (failure.field === "name" || failure.field === "client") {
        this.errors.set({ [failure.field]: failure.message });
      } else {
        this.failure.set(failure.message);
      }
    } finally {
      this.busy.set(false);
    }
  }
}
