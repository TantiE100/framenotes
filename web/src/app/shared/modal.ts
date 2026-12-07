import { Dialog, DialogRef } from "@angular/cdk/dialog";
import type { ComponentType } from "@angular/cdk/overlay";
import { ChangeDetectionStrategy, Component, Injectable, type Injector, inject, input, signal } from "@angular/core";
import { takeUntilDestroyed } from "@angular/core/rxjs-interop";
import { LucideX } from "@lucide/angular";
import { filter, merge } from "rxjs";
import { Button } from "./button";

export const LEAVE_MS = 150;

export interface ModalOptions<D> {
  readonly label: string;
  readonly data: D;
  readonly width?: string;
  readonly injector?: Injector;
}

@Injectable({ providedIn: "root" })
export class Modal {
  private readonly dialog = inject(Dialog);

  open<C, D, R>(component: ComponentType<C>, options: ModalOptions<D>): DialogRef<R, C> {
    return this.dialog.open<R, D, C>(component, {
      data: options.data,
      width: options.width ?? "min(480px, calc(100vw - 24px))",
      maxHeight: "calc(100dvh - 24px)",
      backdropClass: "fn-backdrop",
      panelClass: "fn-panel",
      injector: options.injector,
      autoFocus: "first-tabbable",
      disableClose: true,
      ariaModal: true,
      ariaLabel: options.label,
      closeOnNavigation: true,
    });
  }
}

@Component({
  selector: "fn-modal",
  changeDetection: ChangeDetectionStrategy.OnPush,
  imports: [LucideX, Button],
  host: { "[class.leaving]": "leaving()" },
  template: `
    <header class="head">
      <h2 class="title">{{ title() }}</h2>
      @if (closable()) {
        <button fnButton variant="ghost" size="sm" class="icon" type="button" aria-label="Cerrar" (click)="dismiss()" [disabled]="locked()">
          <svg lucideX size="18"></svg>
        </button>
      }
    </header>
    <div class="body">
      <ng-content />
    </div>
    <footer class="foot">
      <ng-content select="[footer]" />
    </footer>
  `,
  styles: `
    :host {
      display: flex;
      flex-direction: column;
      width: 100%;
      max-height: calc(100dvh - 24px);
      background: var(--surface);
      border: 1px solid var(--border);
      border-radius: 14px;
      box-shadow: var(--shadow-lg);
      animation: pop var(--slow) var(--ease);
    }
    :host(.leaving) {
      animation: out var(--fast) var(--ease) forwards;
    }
    .head {
      display: flex;
      align-items: center;
      justify-content: space-between;
      gap: 12px;
      padding: 16px 16px 0 20px;
    }
    .title {
      font-size: 17px;
      font-weight: 650;
    }
    .body {
      flex: 1;
      padding: 14px 20px 6px;
      overflow-y: auto;
    }
    .foot {
      display: flex;
      flex-wrap: wrap;
      justify-content: flex-end;
      gap: 8px;
      padding: 14px 20px 18px;
    }
    @keyframes pop {
      from {
        opacity: 0;
        transform: translateY(8px) scale(0.98);
      }
    }
    @keyframes out {
      to {
        opacity: 0;
        transform: translateY(4px) scale(0.99);
      }
    }
  `,
})
export class ModalShell {
  private readonly ref = inject(DialogRef);
  readonly title = input.required<string>();
  readonly locked = input(false);
  readonly closable = input(true);
  protected readonly leaving = signal(false);

  constructor() {
    merge(this.ref.backdropClick, this.ref.keydownEvents.pipe(filter((event) => event.key === "Escape")))
      .pipe(takeUntilDestroyed())
      .subscribe(() => {
        if (!this.locked() && this.closable()) {
          this.dismiss();
        }
      });
  }

  dismiss(result?: unknown): void {
    if (this.leaving()) {
      return;
    }
    this.leaving.set(true);
    this.ref.overlayRef.backdropElement?.classList.add("closing");
    setTimeout(() => this.ref.close(result), LEAVE_MS);
  }
}
