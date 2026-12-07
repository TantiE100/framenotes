import { ChangeDetectionStrategy, Component, input } from "@angular/core";

export type ButtonVariant = "primary" | "secondary" | "ghost" | "danger";

@Component({
  selector: "button[fnButton], a[fnButton]",
  changeDetection: ChangeDetectionStrategy.OnPush,
  host: {
    "[class]": "'fn-btn ' + variant() + ' ' + size()",
    "[class.loading]": "loading()",
    "[attr.aria-busy]": "loading() ? 'true' : null",
  },
  template: `
    @if (loading()) {
      <span class="spinner" aria-hidden="true"></span>
    }
    <ng-content />
  `,
  styles: `
    :host {
      display: inline-flex;
      align-items: center;
      justify-content: center;
      gap: 8px;
      min-height: 40px;
      padding: 0 16px;
      border: 1px solid transparent;
      border-radius: var(--radius);
      font-weight: 550;
      font-size: 14px;
      line-height: 1;
      text-decoration: none;
      white-space: nowrap;
      user-select: none;
      transition:
        background var(--fast) var(--ease),
        border-color var(--fast) var(--ease),
        color var(--fast) var(--ease),
        box-shadow var(--fast) var(--ease),
        opacity var(--fast) var(--ease),
        transform var(--fast) var(--ease);
    }
    :host(.sm) {
      min-height: 32px;
      padding: 0 12px;
      font-size: 13px;
    }
    :host(.icon) {
      min-width: 40px;
      padding: 0;
    }
    :host(.sm.icon) {
      min-width: 32px;
    }
    :host(.primary) {
      background: var(--accent);
      color: #fff;
      box-shadow: var(--shadow-sm);
    }
    :host(.primary:hover:not([disabled])) {
      background: color-mix(in srgb, var(--accent) 88%, black);
    }
    :host(.secondary) {
      background: var(--surface);
      border-color: var(--border);
      color: var(--ink);
      box-shadow: var(--shadow-sm);
    }
    :host(.secondary:hover:not([disabled])) {
      border-color: #cfcbc3;
      background: #fcfbfa;
    }
    :host(.ghost) {
      background: transparent;
      color: var(--ink-soft);
    }
    :host(.ghost:hover:not([disabled])) {
      background: rgb(28 27 25 / 6%);
      color: var(--ink);
    }
    :host(.danger) {
      background: var(--surface);
      border-color: color-mix(in srgb, var(--unresolved) 40%, white);
      color: var(--unresolved);
    }
    :host(.danger:hover:not([disabled])) {
      background: var(--unresolved-soft);
    }
    :host(:active:not([disabled])) {
      transform: translateY(1px);
    }
    :host([disabled]),
    :host(.loading) {
      opacity: 0.55;
      cursor: not-allowed;
    }
    .spinner {
      width: 14px;
      height: 14px;
      border: 2px solid currentColor;
      border-right-color: transparent;
      border-radius: 50%;
      animation: spin 700ms linear infinite;
    }
    @keyframes spin {
      to {
        transform: rotate(360deg);
      }
    }
  `,
})
export class Button {
  readonly variant = input<ButtonVariant>("secondary");
  readonly size = input<"sm" | "md">("md");
  readonly loading = input(false);
}
