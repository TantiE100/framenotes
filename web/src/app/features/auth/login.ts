import { ChangeDetectionStrategy, Component, inject, input, signal } from "@angular/core";
import { Router } from "@angular/router";
import { LucideEye, LucideEyeOff } from "@lucide/angular";
import { type ApiError, toApiError } from "../../core/errors";
import { Session } from "../../core/session";
import { Brand } from "../../shared/brand";
import { Button } from "../../shared/button";
import { Field } from "../../shared/field";
import { Notice } from "../../shared/notice";
import { safeNext, validateLogin } from "./login.model";

@Component({
  selector: "fn-login",
  changeDetection: ChangeDetectionStrategy.OnPush,
  imports: [Brand, Button, Field, Notice, LucideEye, LucideEyeOff],
  template: `
    <main class="page">
      <form class="card rise-in" novalidate (submit)="submit($event)">
        <fn-brand />
        <h1>Entra a tu cuenta</h1>
        <fn-field label="Correo" for="email" [error]="errors().email ?? null">
          <input
            id="email"
            class="fn-input"
            type="email"
            autocomplete="username"
            [value]="email()"
            [attr.aria-invalid]="errors().email ? 'true' : null"
            [attr.aria-describedby]="errors().email ? 'email-error' : null"
            (input)="email.set($any($event.target).value)"
          />
        </fn-field>
        <fn-field label="Contraseña" for="password" [error]="errors().password ?? null">
          <input
            id="password"
            class="fn-input password"
            [type]="visible() ? 'text' : 'password'"
            autocomplete="current-password"
            [value]="password()"
            [attr.aria-invalid]="errors().password ? 'true' : null"
            [attr.aria-describedby]="errors().password ? 'password-error' : null"
            (input)="password.set($any($event.target).value)"
          />
          <button
            type="button"
            class="eye"
            [attr.aria-label]="visible() ? 'Ocultar contraseña' : 'Mostrar contraseña'"
            [attr.aria-pressed]="visible()"
            (click)="visible.set(!visible())"
          >
            @if (visible()) {
              <svg lucideEyeOff size="18"></svg>
            } @else {
              <svg lucideEye size="18"></svg>
            }
          </button>
        </fn-field>
        @if (failure(); as message) {
          <fn-notice tone="error" animate.enter="fade-in" animate.leave="fade-out">{{ message }}</fn-notice>
        }
        <button fnButton variant="primary" type="submit" [loading]="busy()">Entrar</button>
      </form>
    </main>
  `,
  styles: `
    .page {
      display: grid;
      min-height: 100dvh;
      place-items: center;
      padding: 24px 16px;
    }
    .card {
      display: flex;
      flex-direction: column;
      gap: 16px;
      width: min(400px, 100%);
      padding: 28px;
      background: var(--surface);
      border: 1px solid var(--border);
      border-radius: 16px;
      box-shadow: var(--shadow-md);
    }
    h1 {
      margin-top: 8px;
      font-size: 22px;
      letter-spacing: -0.015em;
    }
    .password {
      padding-right: 44px;
    }
    .eye {
      position: absolute;
      top: 50%;
      right: 4px;
      display: grid;
      width: 36px;
      height: 36px;
      place-items: center;
      background: none;
      border: 0;
      border-radius: 8px;
      color: var(--ink-soft);
      transform: translateY(-50%);
      transition: color var(--fast) var(--ease);
    }
    .eye:hover {
      color: var(--ink);
    }
  `,
})
export class Login {
  private readonly session = inject(Session);
  private readonly router = inject(Router);

  readonly next = input<string | undefined>();

  protected readonly email = signal("");
  protected readonly password = signal("");
  protected readonly visible = signal(false);
  protected readonly busy = signal(false);
  protected readonly errors = signal<{ email?: string; password?: string }>({});
  protected readonly failure = signal<string | null>(null);

  protected async submit(event: Event): Promise<void> {
    event.preventDefault();
    this.failure.set(null);
    const errors = validateLogin({ email: this.email(), password: this.password() });
    this.errors.set(errors);
    if (errors.email !== undefined || errors.password !== undefined) {
      return;
    }
    this.busy.set(true);
    try {
      await this.session.login({ email: this.email().trim(), password: this.password() });
      await this.router.navigateByUrl(safeNext(this.next()));
    } catch (error) {
      this.show(toApiError(error));
    } finally {
      this.busy.set(false);
    }
  }

  private show(error: ApiError): void {
    if (error.field === "email" || error.field === "password") {
      this.errors.set({ [error.field]: error.message });
      return;
    }
    this.failure.set(error.message);
  }
}
