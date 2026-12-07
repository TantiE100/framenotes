import { ChangeDetectionStrategy, Component, inject } from "@angular/core";
import { RouterLink } from "@angular/router";
import { Session } from "../../core/session";
import { Brand } from "../../shared/brand";
import { Button } from "../../shared/button";

@Component({
  selector: "fn-notfound",
  changeDetection: ChangeDetectionStrategy.OnPush,
  imports: [Brand, Button, RouterLink],
  template: `
    <main class="page">
      <fn-brand />
      <h1>Página no encontrada</h1>
      <p>La dirección que abriste no existe o cambió de lugar.</p>
      @if (session.editor() !== null) {
        <a fnButton variant="primary" routerLink="/projects">Ir a los proyectos</a>
      }
    </main>
  `,
  styles: `
    .page {
      display: flex;
      flex-direction: column;
      align-items: center;
      gap: 12px;
      padding: 96px 24px;
      text-align: center;
    }
    h1 {
      margin-top: 24px;
      font-size: 24px;
    }
    p {
      color: var(--ink-soft);
      margin-bottom: 12px;
    }
  `,
})
export class NotFound {
  protected readonly session = inject(Session);
}
