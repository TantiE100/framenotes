import { Clipboard } from "@angular/cdk/clipboard";
import { ChangeDetectionStrategy, Component, computed, Injector, inject, signal } from "@angular/core";
import { RouterLink } from "@angular/router";
import { LucideArrowLeft, LucideCheck, LucideCopy, LucideUpload } from "@lucide/angular";
import { appPath } from "../../core/scope";
import { Button } from "../../shared/button";
import { projectStatusOf } from "../../shared/labels.model";
import { Modal } from "../../shared/modal";
import { Tag } from "../../shared/tag";
import { Decisions } from "./decisions";
import { Identity } from "./identity";
import { ReviewStore } from "./store";
import { UploadDialog } from "./upload";

const COPIED_MS = 2000;

@Component({
  selector: "fn-header",
  changeDetection: ChangeDetectionStrategy.OnPush,
  imports: [Button, Decisions, RouterLink, Tag, LucideArrowLeft, LucideCheck, LucideCopy, LucideUpload],
  template: `
    <header class="head">
      <div class="identity">
        @if (store.editorActor()) {
          <a fnButton variant="ghost" size="sm" class="icon" routerLink="/projects" aria-label="Volver a proyectos">
            <svg lucideArrowLeft size="18"></svg>
          </a>
        }
        @if (store.projectData(); as project) {
          <div class="titles">
            <h1 class="name">{{ project.name }}</h1>
            <p class="client">{{ project.client }}</p>
          </div>
          <fn-tag [tone]="status().tone">{{ status().label }}</fn-tag>
        }
      </div>

      @if (store.projectData(); as project) {
        <nav class="versions" aria-label="Versiones">
          @for (version of project.versions; track version.number) {
            <a
              class="pill mono"
              [routerLink]="path(version.number)"
              [class.current]="version.number === store.number()"
              [attr.aria-current]="version.number === store.number() ? 'page' : null"
              [attr.title]="version.status === 'failed' ? 'Esta versión falló al procesarse' : null"
            >
              v{{ version.number }}
              @if (version.status !== "ready") {
                <span class="dot" [class.failed]="version.status === 'failed'" aria-hidden="true"></span>
              }
            </a>
          }
        </nav>
      }

      <div class="actions">
        @if (store.editorActor()) {
          @if (store.projectData(); as project) {
            @if (project.review_token) {
              <button fnButton type="button" (click)="copy(project.review_token)">
                @if (copied()) {
                  <svg lucideCheck size="16"></svg>
                  Copiado
                } @else {
                  <svg lucideCopy size="16"></svg>
                  Copiar link
                }
              </button>
            }
            <button
              fnButton
              variant="primary"
              type="button"
              [disabled]="!project.can.upload"
              (click)="upload()"
            >
              <svg lucideUpload size="16"></svg>
              Subir versión
            </button>
          }
        } @else {
          <div class="who">
            <span class="hello">{{ identity.name() }}</span>
            <button type="button" class="switch" (click)="identity.clear()">No soy {{ identity.name() }}</button>
          </div>
          <div class="desktop">
            <fn-decisions />
          </div>
        }
      </div>
    </header>
  `,
  styles: `
    .head {
      display: flex;
      flex-wrap: wrap;
      align-items: center;
      gap: 10px 20px;
      padding: 10px 16px;
      background: var(--surface);
      border-bottom: 1px solid var(--border);
    }
    .identity {
      display: flex;
      align-items: center;
      gap: 10px;
      min-width: 0;
    }
    .titles {
      min-width: 0;
    }
    .name {
      overflow: hidden;
      font-size: 16px;
      line-height: 1.2;
      text-overflow: ellipsis;
      white-space: nowrap;
    }
    .client {
      overflow: hidden;
      color: var(--ink-soft);
      font-size: 13px;
      text-overflow: ellipsis;
      white-space: nowrap;
    }
    .versions {
      display: flex;
      gap: 6px;
      max-width: 100%;
      overflow-x: auto;
    }
    .pill {
      position: relative;
      display: inline-flex;
      align-items: center;
      gap: 6px;
      min-height: 32px;
      padding: 0 12px;
      background: var(--surface);
      border: 1px solid var(--border);
      border-radius: 999px;
      color: var(--ink-soft);
      font-size: 13px;
      font-weight: 600;
      text-decoration: none;
      transition:
        background var(--fast) var(--ease),
        border-color var(--fast) var(--ease),
        color var(--fast) var(--ease);
    }
    .pill:hover {
      border-color: #cfcbc3;
      color: var(--ink);
    }
    .pill.current {
      background: var(--ink);
      border-color: var(--ink);
      color: #fff;
    }
    .dot {
      width: 7px;
      height: 7px;
      background: var(--accent);
      border-radius: 50%;
      animation: pulse 1.2s ease-in-out infinite;
    }
    .dot.failed {
      background: var(--unresolved);
      animation: none;
    }
    @keyframes pulse {
      50% {
        opacity: 0.35;
      }
    }
    .actions {
      display: flex;
      flex-wrap: wrap;
      align-items: center;
      gap: 8px;
      margin-left: auto;
    }
    .who {
      display: flex;
      flex-direction: column;
      align-items: flex-end;
      font-size: 13px;
      line-height: 1.3;
    }
    .hello {
      font-weight: 600;
    }
    .switch {
      padding: 0;
      background: none;
      border: 0;
      color: var(--ink-soft);
      font-size: 13px;
      text-decoration: underline;
      text-underline-offset: 2px;
    }
    .switch:hover {
      color: var(--ink);
    }
    @media (max-width: 959px) {
      .desktop {
        display: none;
      }
      .head {
        gap: 8px 12px;
        padding: 10px 12px;
      }
      .actions {
        margin-left: 0;
      }
      .who {
        flex-direction: row;
        align-items: baseline;
        gap: 8px;
      }
    }
  `,
})
export class Header {
  protected readonly store = inject(ReviewStore);
  protected readonly identity = inject(Identity);
  private readonly clipboard = inject(Clipboard);
  private readonly modal = inject(Modal);
  private readonly injector = inject(Injector);

  protected readonly copied = signal(false);
  protected readonly status = computed(() => projectStatusOf(this.store.projectData()?.status ?? "no_versions"));

  protected path(number: number): string[] {
    const scope = this.store.scope();
    return scope === null ? [] : appPath(scope, number);
  }

  protected copy(token: string): void {
    const link = `${window.location.origin}/r/${token}`;
    if (this.clipboard.copy(link)) {
      this.copied.set(true);
      setTimeout(() => this.copied.set(false), COPIED_MS);
    }
  }

  protected upload(): void {
    this.modal.open(UploadDialog, { label: "Subir versión", data: null, injector: this.injector });
  }
}
