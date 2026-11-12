import { ChangeDetectionStrategy, Component, inject } from '@angular/core';
import { RouterLink, RouterOutlet } from '@angular/router';
import { CurrentUser } from './core/current-user';
import { Role } from './core/models';
import { ReviewApi } from './core/review-api';
import { ChatWidget } from './features/chat/chat-widget';
import { MESSAGES } from './messages';
import { initials } from './shared/format';

@Component({
  selector: 'app-root',
  changeDetection: ChangeDetectionStrategy.OnPush,
  imports: [RouterOutlet, RouterLink, ChatWidget],
  template: `
    <header class="topbar">
      <a routerLink="/" class="brand">
        <svg viewBox="0 0 24 24" width="22" height="22" aria-hidden="true">
          <rect
            x="2.5"
            y="4.5"
            width="19"
            height="15"
            rx="3"
            fill="none"
            stroke="currentColor"
            stroke-width="2"
          />
          <path d="M14 4.5v4.5h7.5" fill="none" stroke="currentColor" stroke-width="2" />
          <circle cx="9" cy="13" r="2.4" fill="currentColor" />
        </svg>
        Framenotes
      </a>
      <div class="session">
        <fn-chat-widget />
        <span class="label">{{ t.viewAs }}</span>
        <div class="roles" role="radiogroup" [attr.aria-label]="t.profile">
          @for (r of roles; track r.id) {
            <button
              type="button"
              role="radio"
              [class.on]="current.role() === r.id"
              [attr.aria-checked]="current.role() === r.id"
              (click)="current.role.set(r.id)"
            >
              {{ r.label }}
            </button>
          }
        </div>
        <span
          class="avatar"
          [class.editor]="current.role() === 'editor'"
          [title]="current.user().name"
        >
          {{ initials(current.user().name) }}
        </span>
      </div>
    </header>
    @if (api.error(); as error) {
      <div class="error" role="alert">
        <span>{{ error }}</span>
        <button type="button" (click)="api.load()">{{ t.retry }}</button>
      </div>
    }
    <main><router-outlet /></main>
  `,
  styles: `
    .error {
      display: flex;
      align-items: center;
      justify-content: center;
      gap: 12px;
      padding: 8px 16px;
      background: var(--danger-soft);
      color: var(--danger);
      font-size: 13px;
    }
    .error button {
      border: 1px solid currentColor;
      border-radius: 7px;
      background: transparent;
      color: inherit;
      font: 500 12px var(--font);
      padding: 3px 10px;
      cursor: pointer;
    }
    :host {
      display: flex;
      flex-direction: column;
      height: 100vh;
    }
    .topbar {
      display: flex;
      align-items: center;
      justify-content: space-between;
      height: 52px;
      padding: 0 16px 0 20px;
      border-bottom: 1px solid var(--border);
      background: var(--surface-1);
      flex-shrink: 0;
    }
    .brand {
      display: flex;
      align-items: center;
      gap: 10px;
      color: var(--text);
      font-weight: 650;
      font-size: 15px;
      letter-spacing: -0.01em;
      text-decoration: none;
    }
    .brand svg {
      color: var(--accent);
    }
    .session {
      display: flex;
      align-items: center;
      gap: 10px;
    }
    .label {
      color: var(--text-muted);
      font-size: 12px;
    }
    .roles {
      display: flex;
      gap: 2px;
      padding: 3px;
      border-radius: 9px;
      background: var(--surface-0);
    }
    .roles button {
      height: 26px;
      padding: 0 12px;
      border: 0;
      border-radius: 7px;
      background: transparent;
      color: var(--text-muted);
      font: 500 12px var(--font);
      cursor: pointer;
    }
    .roles button.on {
      background: var(--surface-2);
      color: var(--text);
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
    }
    .avatar.editor {
      background: var(--info);
      color: #001233;
    }
    main {
      flex: 1;
      min-height: 0;
    }
  `,
})
export class App {
  protected readonly t = MESSAGES.app;
  protected readonly api = inject(ReviewApi);
  protected readonly current = inject(CurrentUser);
  protected readonly initials = initials;
  protected readonly roles: { id: Role; label: string }[] = [
    { id: 'client', label: MESSAGES.app.client },
    { id: 'editor', label: MESSAGES.app.editor },
  ];
}
