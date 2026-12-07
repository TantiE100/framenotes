import { ChangeDetectionStrategy, Component, computed, inject, signal, viewChild } from "@angular/core";
import { Router } from "@angular/router";
import { LucideFileVideo, LucideUpload } from "@lucide/angular";
import { Api } from "../../core/api";
import type { Version } from "../../core/contract/types";
import { toApiError } from "../../core/errors";
import { appPath, projectPath } from "../../core/scope";
import { Button } from "../../shared/button";
import { formatBytes } from "../../shared/format";
import { ModalShell } from "../../shared/modal";
import { Notice } from "../../shared/notice";
import { ReviewStore } from "./store";
import { describeLimits, progressPercent, validateFile } from "./upload.model";

@Component({
  selector: "fn-upload",
  changeDetection: ChangeDetectionStrategy.OnPush,
  imports: [Button, ModalShell, Notice, LucideFileVideo, LucideUpload],
  template: `
    <fn-modal title="Subir versión" [locked]="busy()" #modal>
      @if (limits(); as rules) {
        <div
          class="drop"
          [class.over]="over()"
          [class.has-file]="file() !== null"
          (dragover)="dragOver($event)"
          (dragleave)="over.set(false)"
          (drop)="drop($event)"
        >
          @if (file(); as chosen) {
            <svg lucideFileVideo size="28" class="glyph"></svg>
            <p class="file">{{ chosen.name }}</p>
            <p class="size mono">{{ size() }}</p>
          } @else {
            <svg lucideUpload size="28" class="glyph"></svg>
            <p class="file">Suelta el video aquí</p>
            <p class="size">{{ rules }}</p>
          }
          <label class="pick" [class.disabled]="busy()">
            <input
              class="sr-only"
              type="file"
              [accept]="accept()"
              [disabled]="busy()"
              aria-label="Elegir archivo de video"
              (change)="pick($event)"
            />
            <span class="pick-text">{{ file() === null ? "Elegir archivo" : "Elegir otro" }}</span>
          </label>
        </div>
      } @else {
        <fn-notice tone="error">Este proyecto no permite subir versiones.</fn-notice>
      }

      @if (problem(); as message) {
        <fn-notice tone="error" class="gap" animate.enter="fade-in" animate.leave="fade-out">{{ message }}</fn-notice>
      }

      @if (busy()) {
        <div class="progress gap" animate.enter="fade-in">
          <div
            class="bar"
            role="progressbar"
            aria-label="Progreso de la subida"
            aria-valuemin="0"
            aria-valuemax="100"
            [attr.aria-valuenow]="percent()"
          >
            <div class="fill" [style.width.%]="percent()"></div>
          </div>
          <p class="status mono">{{ percent() < 100 ? percent() + " %" : "Procesando en el servidor…" }}</p>
        </div>
      }

      <ng-container footer>
        <button fnButton variant="ghost" type="button" [disabled]="busy()" (click)="modal.dismiss()">Cancelar</button>
        <button fnButton variant="primary" type="button" [loading]="busy()" [disabled]="file() === null" (click)="send()">
          Subir
        </button>
      </ng-container>
    </fn-modal>
  `,
  styles: `
    .drop {
      display: flex;
      flex-direction: column;
      align-items: center;
      gap: 6px;
      padding: 28px 16px;
      background: #fcfbfa;
      border: 1.5px dashed #cfcbc3;
      border-radius: 12px;
      text-align: center;
      transition:
        background var(--fast) var(--ease),
        border-color var(--fast) var(--ease);
    }
    .drop.over {
      background: var(--accent-soft);
      border-color: var(--accent);
    }
    .drop.has-file {
      border-style: solid;
      border-color: var(--border);
    }
    .glyph {
      color: var(--accent);
    }
    .file {
      max-width: 100%;
      overflow: hidden;
      font-weight: 600;
      text-overflow: ellipsis;
      white-space: nowrap;
    }
    .size {
      color: var(--ink-soft);
      font-size: 13px;
    }
    .pick {
      margin-top: 8px;
    }
    .pick.disabled {
      opacity: 0.5;
      pointer-events: none;
    }
    .pick-text {
      display: inline-flex;
      align-items: center;
      min-height: 36px;
      padding: 0 14px;
      background: var(--surface);
      border: 1px solid var(--border);
      border-radius: var(--radius);
      font-size: 14px;
      font-weight: 550;
      cursor: pointer;
    }
    .pick:focus-within .pick-text {
      outline: 2px solid var(--accent);
      outline-offset: 2px;
    }
    .gap {
      margin-top: 14px;
    }
    .progress {
      display: flex;
      flex-direction: column;
      gap: 6px;
    }
    .bar {
      height: 8px;
      overflow: hidden;
      background: #efede8;
      border-radius: 999px;
    }
    .fill {
      height: 100%;
      background: var(--accent);
      border-radius: 999px;
      transition: width var(--fast) linear;
    }
    .status {
      color: var(--ink-soft);
      font-size: 13px;
    }
  `,
})
export class UploadDialog {
  private readonly store = inject(ReviewStore);
  private readonly api = inject(Api);
  private readonly router = inject(Router);
  private readonly shell = viewChild.required(ModalShell);

  protected readonly file = signal<File | null>(null);
  protected readonly over = signal(false);
  protected readonly busy = signal(false);
  protected readonly problem = signal<string | null>(null);
  protected readonly percent = signal(0);

  private readonly rules = computed(() => this.store.projectData()?.upload_limits ?? null);
  protected readonly limits = computed(() => {
    const rules = this.rules();
    return rules === null ? null : describeLimits(rules);
  });
  protected readonly accept = computed(() => (this.rules()?.formats ?? []).map((format) => `.${format}`).join(","));
  protected readonly size = computed(() => formatBytes(this.file()?.size ?? 0));

  protected dragOver(event: DragEvent): void {
    event.preventDefault();
    if (!this.busy()) {
      this.over.set(true);
    }
  }

  protected drop(event: DragEvent): void {
    event.preventDefault();
    this.over.set(false);
    const dropped = event.dataTransfer?.files[0];
    if (dropped !== undefined && !this.busy()) {
      this.choose(dropped);
    }
  }

  protected pick(event: Event): void {
    const input = event.target as HTMLInputElement;
    const chosen = input.files?.[0];
    if (chosen !== undefined) {
      this.choose(chosen);
    }
    input.value = "";
  }

  protected async send(): Promise<void> {
    const chosen = this.file();
    const scope = this.store.scope();
    if (chosen === null || scope === null || this.busy()) {
      return;
    }
    this.busy.set(true);
    this.percent.set(0);
    this.problem.set(null);
    try {
      const version = await this.api.upload<Version>(`${projectPath(scope)}/versions`, chosen, (progress) =>
        this.percent.set(progressPercent(progress.loaded, progress.total)),
      );
      this.store.project.reload();
      this.shell().dismiss();
      await this.router.navigate(appPath(scope, version.number));
    } catch (error) {
      this.problem.set(toApiError(error).message);
    } finally {
      this.busy.set(false);
    }
  }

  private choose(chosen: File): void {
    const rules = this.rules();
    if (rules === null) {
      return;
    }
    const reason = validateFile(chosen, rules);
    if (reason !== null) {
      this.file.set(null);
      this.problem.set(reason);
      return;
    }
    this.problem.set(null);
    this.file.set(chosen);
  }
}
