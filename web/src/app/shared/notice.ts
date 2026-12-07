import { ChangeDetectionStrategy, Component, input } from "@angular/core";
import { LucideCircleAlert, LucideCircleCheck, LucideInfo } from "@lucide/angular";

@Component({
  selector: "fn-notice",
  changeDetection: ChangeDetectionStrategy.OnPush,
  imports: [LucideCircleAlert, LucideCircleCheck, LucideInfo],
  host: { "[class]": "tone()", "[attr.role]": "tone() === 'error' ? 'alert' : 'status'" },
  template: `
    @if (tone() === "error") {
      <svg lucideCircleAlert size="18" class="icon"></svg>
    } @else if (tone() === "success") {
      <svg lucideCircleCheck size="18" class="icon"></svg>
    } @else {
      <svg lucideInfo size="18" class="icon"></svg>
    }
    <div class="body"><ng-content /></div>
    <ng-content select="[action]" />
  `,
  styles: `
    :host {
      display: flex;
      align-items: flex-start;
      gap: 10px;
      padding: 12px 14px;
      border: 1px solid var(--border);
      border-radius: var(--radius);
      background: var(--surface);
      font-size: 14px;
    }
    :host(.error) {
      background: var(--unresolved-soft);
      border-color: color-mix(in srgb, var(--unresolved) 30%, white);
      color: color-mix(in srgb, var(--unresolved) 80%, black);
    }
    :host(.success) {
      background: var(--resolved-soft);
      border-color: color-mix(in srgb, var(--resolved) 30%, white);
      color: color-mix(in srgb, var(--resolved) 75%, black);
    }
    :host(.info) {
      background: var(--accent-soft);
      border-color: var(--accent-line);
    }
    .icon {
      flex: none;
      margin-top: 1px;
    }
    .body {
      flex: 1;
      min-width: 0;
    }
  `,
})
export class Notice {
  readonly tone = input<"info" | "error" | "success">("info");
}
