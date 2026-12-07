import { ChangeDetectionStrategy, Component } from "@angular/core";

@Component({
  selector: "fn-brand",
  changeDetection: ChangeDetectionStrategy.OnPush,
  template: `
    <svg class="mark" viewBox="0 0 32 32" aria-hidden="true">
      <rect width="32" height="32" rx="8" fill="#e8590c" />
      <path d="M11 9h10a2 2 0 0 1 2 2v10a2 2 0 0 1-2 2H11a2 2 0 0 1-2-2V11a2 2 0 0 1 2-2z" fill="none" stroke="#fff" stroke-width="2" />
      <path d="M14 13l5 3-5 3z" fill="#fff" />
    </svg>
    <span class="name">Framenotes</span>
  `,
  styles: `
    :host {
      display: inline-flex;
      align-items: center;
      gap: 10px;
      font-weight: 700;
      font-size: 17px;
      letter-spacing: -0.01em;
    }
    .mark {
      width: 28px;
      height: 28px;
    }
  `,
})
export class Brand {}
