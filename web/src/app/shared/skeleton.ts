import { ChangeDetectionStrategy, Component, input } from "@angular/core";

@Component({
  selector: "fn-skeleton",
  changeDetection: ChangeDetectionStrategy.OnPush,
  host: {
    "[style.width]": "width()",
    "[style.height]": "height()",
    "[style.border-radius]": "radius()",
    "aria-hidden": "true",
  },
  template: "",
  styles: `
    :host {
      display: block;
      background: linear-gradient(90deg, #ece9e3 25%, #f5f3ef 50%, #ece9e3 75%);
      background-size: 200% 100%;
      animation: shimmer 1.4s linear infinite;
    }
    @keyframes shimmer {
      to {
        background-position: -200% 0;
      }
    }
  `,
})
export class Skeleton {
  readonly width = input("100%");
  readonly height = input("16px");
  readonly radius = input("6px");
}
