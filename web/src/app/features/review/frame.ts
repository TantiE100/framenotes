import { DIALOG_DATA } from "@angular/cdk/dialog";
import { ChangeDetectionStrategy, Component, inject } from "@angular/core";
import { Button } from "../../shared/button";
import { ModalShell } from "../../shared/modal";

export interface FrameData {
  readonly title: string;
  readonly src: string;
}

@Component({
  selector: "fn-frame",
  changeDetection: ChangeDetectionStrategy.OnPush,
  imports: [Button, ModalShell],
  template: `
    <fn-modal #modal [title]="data.title">
      <img class="image" [src]="data.src" [alt]="data.title" />
      <ng-container footer>
        <button fnButton type="button" (click)="modal.dismiss()">Cerrar</button>
      </ng-container>
    </fn-modal>
  `,
  styles: `
    .image {
      display: block;
      width: 100%;
      max-height: 70dvh;
      object-fit: contain;
      background: var(--stage);
      border-radius: var(--radius);
    }
  `,
})
export class FrameDialog {
  protected readonly data = inject<FrameData>(DIALOG_DATA);
}
