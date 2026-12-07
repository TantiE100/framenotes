import { ChangeDetectionStrategy, Component, computed, input } from "@angular/core";
import type { Stroke } from "../../core/contract/types";
import { lineWidth, strokePath } from "./drawing.model";

const WIDTH = 160;

@Component({
  selector: "fn-thumb",
  changeDetection: ChangeDetectionStrategy.OnPush,
  template: `
    <svg [attr.viewBox]="'0 0 ' + width + ' ' + height()" role="img" [attr.aria-label]="label()">
      @for (path of paths(); track $index) {
        <path [attr.d]="path" [attr.stroke-width]="stroke" />
      }
    </svg>
  `,
  styles: `
    :host {
      display: block;
      background: var(--stage);
      border-radius: 6px;
      overflow: hidden;
    }
    svg {
      display: block;
      width: 100%;
      height: auto;
    }
    path {
      fill: none;
      stroke: var(--accent);
      stroke-linecap: round;
      stroke-linejoin: round;
    }
  `,
})
export class Thumb {
  readonly strokes = input.required<readonly Stroke[]>();
  readonly ratio = input.required<number>();

  protected readonly width = WIDTH;
  protected readonly stroke = lineWidth(WIDTH) * 1.4;
  protected readonly height = computed(() => WIDTH / this.ratio());
  protected readonly paths = computed(() => this.strokes().map((stroke) => strokePath(stroke, WIDTH, this.height())));
  protected readonly label = computed(() =>
    this.strokes().length === 0 ? "Cuadro del comentario sin dibujo" : "Dibujo del comentario sobre el cuadro",
  );
}
