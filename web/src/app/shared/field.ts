import { ChangeDetectionStrategy, Component, input } from "@angular/core";

@Component({
  selector: "fn-field",
  changeDetection: ChangeDetectionStrategy.OnPush,
  template: `
    <label class="label" [attr.for]="for()">{{ label() }}</label>
    <div class="control">
      <ng-content />
    </div>
    @if (error(); as message) {
      <p class="error" [id]="for() + '-error'" role="alert" animate.enter="fade-in" animate.leave="fade-out">{{ message }}</p>
    } @else if (hint(); as text) {
      <p class="hint">{{ text }}</p>
    }
  `,
  styles: `
    :host {
      display: flex;
      flex-direction: column;
      gap: 6px;
    }
    .label {
      font-size: 13px;
      font-weight: 550;
    }
    .control {
      position: relative;
      display: flex;
    }
    .error {
      color: var(--unresolved);
      font-size: 13px;
    }
    .hint {
      color: var(--ink-soft);
      font-size: 13px;
    }
  `,
})
export class Field {
  readonly label = input.required<string>();
  readonly for = input.required<string>();
  readonly error = input<string | null>(null);
  readonly hint = input<string | null>(null);
}
