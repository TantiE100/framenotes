import { ChangeDetectionStrategy, Component, inject, signal, viewChild } from "@angular/core";
import { limits } from "../../core/contract/limits.gen";
import { Button } from "../../shared/button";
import { Field } from "../../shared/field";
import { ModalShell } from "../../shared/modal";
import { Identity } from "./identity";

export const NAME_REQUIRED = "Escribe tu nombre para continuar.";

@Component({
  selector: "fn-name",
  changeDetection: ChangeDetectionStrategy.OnPush,
  imports: [Button, Field, ModalShell],
  template: `
    <fn-modal title="¿Cómo te llamas?" [closable]="false" [locked]="true">
      <form id="client-name" novalidate (submit)="submit($event)">
        <p class="lead">Tu nombre aparecerá junto a tus comentarios y decisiones.</p>
        <fn-field label="Tu nombre" for="client-name-input" [error]="error()">
          <input
            id="client-name-input"
            class="fn-input"
            type="text"
            autocomplete="name"
            [maxLength]="max"
            [value]="name()"
            [attr.aria-invalid]="error() ? 'true' : null"
            (input)="name.set($any($event.target).value)"
          />
        </fn-field>
      </form>
      <ng-container footer>
        <button fnButton variant="primary" type="submit" form="client-name">Continuar</button>
      </ng-container>
    </fn-modal>
  `,
  styles: `
    .lead {
      margin-bottom: 14px;
      color: var(--ink-soft);
    }
  `,
})
export class NameDialog {
  private readonly identity = inject(Identity);
  private readonly shell = viewChild.required(ModalShell);

  protected readonly max = limits.CommentInput.author.maxLength;
  protected readonly name = signal("");
  protected readonly error = signal<string | null>(null);

  protected submit(event: Event): void {
    event.preventDefault();
    if (this.name().trim() === "") {
      this.error.set(NAME_REQUIRED);
      return;
    }
    this.identity.set(this.name());
    this.shell().dismiss();
  }
}
