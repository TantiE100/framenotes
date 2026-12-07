import { ChangeDetectionStrategy, Component, input } from "@angular/core";
import type { Tone } from "./labels.model";

@Component({
  selector: "fn-tag",
  changeDetection: ChangeDetectionStrategy.OnPush,
  host: { "[class]": "tone()" },
  template: `<ng-content />`,
  styles: `
    :host {
      display: inline-flex;
      align-items: center;
      gap: 4px;
      padding: 2px 8px;
      border-radius: 999px;
      font-size: 12px;
      font-weight: 600;
      line-height: 18px;
      white-space: nowrap;
    }
    :host(.neutral) {
      background: #efede8;
      color: var(--ink-soft);
    }
    :host(.accent) {
      background: var(--accent-soft);
      color: color-mix(in srgb, var(--accent) 85%, black);
    }
    :host(.resolved) {
      background: var(--resolved-soft);
      color: color-mix(in srgb, var(--resolved) 80%, black);
    }
    :host(.unresolved) {
      background: var(--unresolved-soft);
      color: color-mix(in srgb, var(--unresolved) 85%, black);
    }
    :host(.unconfirmed) {
      background: var(--unconfirmed-soft);
      color: color-mix(in srgb, var(--unconfirmed) 60%, black);
    }
  `,
})
export class Tag {
  readonly tone = input<Tone>("neutral");
}
