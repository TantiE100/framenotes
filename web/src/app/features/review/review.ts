import {
  ChangeDetectionStrategy,
  Component,
  computed,
  effect,
  Injector,
  inject,
  input,
  untracked,
} from "@angular/core";
import { RouterLink } from "@angular/router";
import { LucideUpload } from "@lucide/angular";
import { toApiError } from "../../core/errors";
import { appPath, type Scope } from "../../core/scope";
import { Brand } from "../../shared/brand";
import { Button } from "../../shared/button";
import { formatDateTime } from "../../shared/format";
import { Modal } from "../../shared/modal";
import { Notice } from "../../shared/notice";
import { Skeleton } from "../../shared/skeleton";
import { Chat } from "./chat";
import { Decisions } from "./decisions";
import { Header } from "./header";
import { Identity } from "./identity";
import { NameDialog } from "./name";
import { Panel } from "./panel";
import { Player } from "./player";
import { ReviewStore } from "./store";
import { UploadDialog } from "./upload";

@Component({
  selector: "fn-review",
  changeDetection: ChangeDetectionStrategy.OnPush,
  providers: [ReviewStore, Chat],
  imports: [Brand, Button, Decisions, Header, Notice, Panel, Player, RouterLink, Skeleton, LucideUpload],
  template: `
    @if (blocked(); as reason) {
      <main class="blocked">
        <fn-brand />
        @switch (reason) {
          @case ("invalid") {
            <h1>Este link de revisión no es válido</h1>
            <p>Revisa que lo hayas copiado completo o pídele al editor que te lo envíe otra vez.</p>
          }
          @case ("missing") {
            <h1>{{ failure() }}</h1>
            <a fnButton variant="primary" routerLink="/projects">Volver a proyectos</a>
          }
          @default {
            <h1>No se pudo abrir el proyecto</h1>
            <p>{{ failure() }}</p>
            <button fnButton variant="primary" type="button" (click)="store.project.reload()">Reintentar</button>
          }
        }
      </main>
    } @else if (!store.projectData() || waitingForName()) {
      <div class="shell" aria-busy="true" aria-label="Cargando proyecto">
        <div class="ghost-head">
          <fn-skeleton width="220px" height="24px" />
        </div>
        <div class="ghost-stage"></div>
      </div>
    } @else {
      <div class="shell fade-in" [class.composing]="store.draft() !== null">
        <fn-header />
        @for (strip of strips(); track strip.key) {
          <fn-notice [tone]="strip.tone" class="strip" animate.enter="fade-in" animate.leave="fade-out">
            {{ strip.text }}
            @if (strip.action === "latest") {
              <a action fnButton size="sm" [routerLink]="latestPath()">Ir a la última</a>
            }
          </fn-notice>
        }
        <div class="main">
          <section class="left" aria-label="Escenario">
            @switch (stage()) {
              @case ("ready") {
                <fn-player />
              }
              @case ("loading") {
                <div class="placeholder"><fn-skeleton height="100%" radius="0" /></div>
              }
              @case ("processing") {
                <div class="placeholder message" role="status">
                  <span class="spinner" aria-hidden="true"></span>
                  <h2>Preparando la versión</h2>
                  <p>Se está procesando el video, la forma de onda y la transcripción. Esta pantalla se actualiza sola.</p>
                </div>
              }
              @case ("failed") {
                <div class="placeholder message">
                  <h2>La versión no se pudo procesar</h2>
                  <p>{{ store.versionData()?.failure }}</p>
                  @if (store.projectData()?.can?.upload) {
                    <button fnButton variant="primary" type="button" (click)="upload()">
                      <svg lucideUpload size="16"></svg>
                      Subir otra vez
                    </button>
                  }
                </div>
              }
              @case ("empty") {
                <div class="placeholder message">
                  <h2>Todavía no hay una versión para revisar</h2>
                  <p>{{ emptyHint() }}</p>
                  @if (store.projectData()?.can?.upload) {
                    <button fnButton variant="primary" type="button" (click)="upload()">
                      <svg lucideUpload size="16"></svg>
                      Subir la primera versión
                    </button>
                  }
                </div>
              }
              @case ("error") {
                <div class="placeholder message">
                  <fn-notice tone="error">{{ versionFailure() }}</fn-notice>
                  @if (latestPath().length > 0) {
                    <a fnButton [routerLink]="latestPath()">Ir a la última versión</a>
                  }
                </div>
              }
            }
          </section>
          <aside class="side" aria-label="Panel">
            <fn-panel />
          </aside>
        </div>
        <div class="bar">
          <fn-decisions />
        </div>
      </div>
    }
  `,
  styles: `
    :host {
      display: block;
    }
    .blocked {
      display: flex;
      flex-direction: column;
      align-items: center;
      gap: 12px;
      padding: 96px 24px;
      text-align: center;
    }
    .blocked h1 {
      margin-top: 24px;
      font-size: 24px;
    }
    .blocked p {
      max-width: 44ch;
      margin-bottom: 8px;
      color: var(--ink-soft);
    }
    .shell {
      display: flex;
      flex-direction: column;
      min-height: 100dvh;
    }
    .ghost-head {
      padding: 20px 16px;
      background: var(--surface);
      border-bottom: 1px solid var(--border);
    }
    .ghost-stage {
      flex: 1;
      min-height: 50dvh;
      background: var(--stage);
    }
    .strip {
      margin: 10px 16px 0;
    }
    .main {
      display: flex;
      flex: 1;
      flex-direction: column;
      min-height: 0;
    }
    .left {
      display: flex;
      flex-direction: column;
      min-width: 0;
      min-height: 0;
    }
    .side {
      min-width: 0;
      border-top: 1px solid var(--border);
    }
    .placeholder {
      display: flex;
      flex: 1;
      flex-direction: column;
      align-items: center;
      justify-content: center;
      gap: 10px;
      min-height: 280px;
      padding: 24px;
      background: var(--stage);
      color: #e9e7e2;
      text-align: center;
    }
    .placeholder p {
      max-width: 46ch;
      color: #a9a69f;
    }
    .placeholder h2 {
      font-size: 18px;
    }
    .spinner {
      width: 28px;
      height: 28px;
      border: 3px solid rgb(255 255 255 / 20%);
      border-top-color: var(--accent);
      border-radius: 50%;
      animation: spin 800ms linear infinite;
    }
    @keyframes spin {
      to {
        transform: rotate(360deg);
      }
    }
    .bar {
      display: none;
    }
    @media (min-width: 960px) {
      .shell {
        height: 100dvh;
        min-height: 0;
      }
      .main {
        display: grid;
        grid-template-columns: minmax(0, 1fr) 420px;
        overflow: hidden;
      }
      .side {
        min-height: 0;
        border-top: 0;
        border-left: 1px solid var(--border);
      }
    }
    @media (max-width: 959px) {
      .composing .bar {
        display: none;
      }
      .composing .main {
        padding-bottom: 220px;
      }
      .bar {
        position: fixed;
        right: 0;
        bottom: 0;
        left: 0;
        z-index: 20;
        display: block;
        padding: 10px 12px calc(10px + env(safe-area-inset-bottom));
        background: var(--surface);
        border-top: 1px solid var(--border);
        box-shadow: 0 -6px 20px rgb(28 27 25 / 8%);
      }
      .bar:has(fn-decisions:empty) {
        display: none;
      }
      .main {
        padding-bottom: 76px;
      }
    }
  `,
})
export class Review {
  readonly id = input<string>();
  readonly token = input<string>();
  readonly number = input<string>();

  protected readonly store = inject(ReviewStore);
  private readonly identity = inject(Identity);
  private readonly modal = inject(Modal);
  private readonly injector = inject(Injector);
  private nameOpen = false;

  protected readonly scope = computed<Scope | null>(() => {
    const id = this.id();
    const token = this.token();
    if (id !== undefined) {
      return { kind: "editor", id: Number(id) };
    }
    return token === undefined ? null : { kind: "review", token };
  });

  protected readonly failure = computed(() => toApiError(this.store.project.error()).message);
  protected readonly versionFailure = computed(() => toApiError(this.store.version.error()).message);

  protected readonly blocked = computed<"invalid" | "missing" | "failed" | null>(() => {
    if (!this.store.project.error()) {
      return null;
    }
    const error = toApiError(this.store.project.error());
    if (error.is("review_link_invalid")) {
      return "invalid";
    }
    return error.is("project_not_found") ? "missing" : "failed";
  });

  protected readonly waitingForName = computed(() => this.scope()?.kind === "review" && this.identity.name() === "");

  protected readonly stage = computed<"ready" | "loading" | "processing" | "failed" | "empty" | "error">(() => {
    const project = this.store.projectData();
    const number = this.store.number();
    if (project !== undefined && number === undefined && project.latest_number === null) {
      return "empty";
    }
    if (this.store.version.error()) {
      return "error";
    }
    const version = this.store.versionData();
    if (version === undefined) {
      return "loading";
    }
    if (version.status === "ready") {
      return "ready";
    }
    return version.status === "processing" ? "processing" : "failed";
  });

  protected readonly latestPath = computed(() => {
    const scope = this.store.scope();
    const latest = this.store.projectData()?.latest_number;
    return scope === null || latest === null || latest === undefined ? [] : appPath(scope, latest);
  });

  protected readonly emptyHint = computed(() =>
    this.store.editorActor()
      ? "Sube el video para que el cliente pueda revisarlo con el link."
      : "El editor todavía no subió el video. Vuelve a abrir este link más tarde.",
  );

  protected readonly strips = computed(() => {
    const strips: { key: string; tone: "info" | "error" | "success"; text: string; action?: "latest" }[] = [];
    const version = this.store.versionData();
    const project = this.store.projectData();
    if (version === undefined || project === undefined) {
      return strips;
    }
    if (!version.is_latest) {
      strips.push({
        key: "old",
        tone: "info",
        text: `Estás viendo la v${version.number}, una versión anterior. Es de solo lectura.`,
        action: "latest",
      });
    }
    if (version.decision === "approved" && version.decided_by !== null && version.decided_at !== null) {
      strips.push({
        key: "approved",
        tone: "success",
        text: `Aprobada por ${version.decided_by} el ${formatDateTime(version.decided_at)}.`,
      });
    }
    if (
      version.decision === "changes_requested" &&
      version.is_latest &&
      version.decided_by !== null &&
      version.decided_at !== null
    ) {
      strips.push({
        key: "changes",
        tone: "info",
        text: `${version.decided_by} pidió cambios el ${formatDateTime(version.decided_at)}. ${
          this.store.editorActor()
            ? "Cuando las tareas estén listas, sube la versión nueva."
            : "Cuando el editor suba la versión nueva podrás revisarla."
        }`,
      });
    }
    if (this.store.editorActor() && !project.can.upload && version.is_latest && version.decision === null) {
      strips.push({
        key: "upload",
        tone: "info",
        text: this.uploadReason(version.status),
      });
    }
    return strips;
  });

  constructor() {
    effect(() => {
      const scope = this.scope();
      const raw = this.number();
      if (scope !== null) {
        untracked(() => this.store.setRoute(scope, raw === undefined ? undefined : Number(raw)));
      }
    });

    effect(() => {
      const ready = this.store.projectData() !== undefined && this.blocked() === null;
      if (ready && this.waitingForName() && !this.nameOpen) {
        this.nameOpen = true;
        const ref = this.modal.open(NameDialog, { label: "¿Cómo te llamas?", data: null, injector: this.injector });
        ref.closed.subscribe(() => {
          this.nameOpen = false;
        });
      }
    });
  }

  protected upload(): void {
    this.modal.open(UploadDialog, { label: "Subir versión", data: null, injector: this.injector });
  }

  private uploadReason(status: "processing" | "ready" | "failed"): string {
    if (status === "processing") {
      return "No se puede subir otra versión mientras la actual se procesa.";
    }
    return "No se puede subir otra versión hasta que el cliente pida cambios sobre esta.";
  }
}
