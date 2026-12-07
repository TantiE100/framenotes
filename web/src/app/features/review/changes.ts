import {
  ChangeDetectionStrategy,
  Component,
  computed,
  effect,
  Injector,
  inject,
  signal,
  untracked,
} from "@angular/core";
import { LucideCheck, LucideRefreshCw, LucideZoomIn } from "@lucide/angular";
import type { Comment, Task } from "../../core/contract/types";
import { toApiError } from "../../core/errors";
import { versionPath } from "../../core/scope";
import { Button } from "../../shared/button";
import { verdictOf } from "../../shared/labels.model";
import { Modal } from "../../shared/modal";
import { Notice } from "../../shared/notice";
import { Skeleton } from "../../shared/skeleton";
import { Tag } from "../../shared/tag";
import { FrameDialog } from "./frame";
import { ReviewStore } from "./store";
import { type Confirmation, nextConfirmations } from "./tasks.model";
import { formatClock } from "./time.model";

@Component({
  selector: "fn-changes",
  changeDetection: ChangeDetectionStrategy.OnPush,
  imports: [Button, Notice, Skeleton, Tag, LucideCheck, LucideRefreshCw, LucideZoomIn],
  template: `
    <div class="wrap">
      @if (problem(); as message) {
        <fn-notice tone="error" animate.enter="fade-in" animate.leave="fade-out">{{ message }}</fn-notice>
      }

      @if (store.board.hasValue()) {
        @if (store.taskList().length > 0) {
          <ul class="list">
            @for (task of store.taskList(); track task.id) {
              <li class="task" animate.enter="rise-in" [class.highlight]="isHighlighted(task)">
                <button type="button" class="head" (click)="store.focusTask(task)">
                  <span class="line">
                    <span class="time mono">{{ clock(task.at_ms) }}</span>
                    @if (task.carried) {
                      <fn-tag tone="accent">Arrastrada</fn-tag>
                    }
                    <fn-tag [tone]="task.status === 'closed' ? 'resolved' : 'neutral'">
                      {{ task.status === "closed" ? "Cerrada" : "Abierta" }}
                    </fn-tag>
                  </span>
                  <span class="title">{{ task.title }}</span>
                </button>

                @if (origins(task); as sources) {
                  <ul class="sources" aria-label="Comentarios de origen">
                    @for (source of sources; track source.id) {
                      <li class="source" [class.hl]="store.highlighted().includes(source.id)">
                        <span class="from">{{ source.author }}</span>
                        <span class="said">{{ source.body }}</span>
                      </li>
                    }
                  </ul>
                }

                @if (task.verification; as check) {
                  <div class="check">
                    @let verdict = verdictFor(check);
                    <div class="verdict">
                      <fn-tag [tone]="verdict.tone">{{ verdict.label }}</fn-tag>
                      @if (check.status === "failed") {
                        <button fnButton size="sm" type="button" (click)="retryVerification(task)">
                          <svg lucideRefreshCw size="14"></svg>
                          Reintentar
                        </button>
                      }
                    </div>
                    @if (check.explanation) {
                      <p class="explain">{{ check.explanation }}</p>
                    }
                    @if (check.status === "done") {
                      <div class="frames">
                        @for (side of sides; track side.id) {
                          <figure class="shot" [class.missing]="missing().includes(task.id + side.id)">
                            <button
                              type="button"
                              class="zoom"
                              [attr.aria-label]="'Ampliar cuadro ' + side.label.toLowerCase()"
                              (click)="zoom(task, side.id, side.label)"
                            >
                              <img
                                [src]="frame(task, side.id)"
                                [alt]="'Cuadro ' + side.label.toLowerCase() + ' de la tarea'"
                                loading="lazy"
                                (error)="hide(task.id + side.id)"
                              />
                              <span class="magnify"><svg lucideZoomIn size="16"></svg></span>
                            </button>
                            <figcaption>{{ side.label }}</figcaption>
                          </figure>
                        }
                      </div>
                    }
                    @if (check.confirmation !== null) {
                      <p class="decided">
                        <svg lucideCheck size="14"></svg>
                        {{ check.confirmation === "closed" ? "Cerrada" : "Sigue pendiente" }} por {{ check.confirmed_by }}
                      </p>
                    }
                    @if (canConfirm()) {
                      <div class="confirm">
                        @for (choice of choices(task); track choice.value) {
                          <button
                            fnButton
                            size="sm"
                            [variant]="choice.value === 'closed' ? 'primary' : 'secondary'"
                            type="button"
                            [disabled]="busy() !== null"
                            (click)="confirm(task, choice.value)"
                          >
                            {{ choice.label }}
                          </button>
                        }
                      </div>
                    }
                  </div>
                }
              </li>
            }
          </ul>
        } @else {
          @switch (status()) {
            @case ("generating") {
              <div class="state fade-in" role="status">
                <span class="spinner" aria-hidden="true"></span>
                <p class="lead">Generando las tareas…</p>
                <p class="hint">La IA está leyendo los comentarios. Esto toma unos segundos.</p>
              </div>
            }
            @case ("failed") {
              <fn-notice tone="error">
                No se pudieron generar las tareas.
                @if (store.versionData()?.can?.retry_tasks) {
                  <button action fnButton size="sm" type="button" [loading]="retrying()" (click)="retryTasks()">
                    Reintentar
                  </button>
                }
              </fn-notice>
            }
            @default {
              <div class="state fade-in">
                <p class="lead">Todavía no hay tareas</p>
                <p class="hint">{{ idle() }}</p>
              </div>
            }
          }
        }
        @if (status() === "failed" && store.taskList().length > 0) {
          <fn-notice tone="error">
            No se pudieron generar las tareas nuevas.
            @if (store.versionData()?.can?.retry_tasks) {
              <button action fnButton size="sm" type="button" [loading]="retrying()" (click)="retryTasks()">Reintentar</button>
            }
          </fn-notice>
        }
      } @else if (store.board.error()) {
        <fn-notice tone="error">
          {{ loadError() }}
          <button action fnButton size="sm" type="button" (click)="store.board.reload()">Reintentar</button>
        </fn-notice>
      } @else {
        <div class="ghost-list" aria-busy="true" aria-label="Cargando tareas">
          @for (n of [1, 2]; track n) {
            <div class="ghost">
              <fn-skeleton width="30%" />
              <fn-skeleton width="80%" height="18px" />
              <fn-skeleton height="90px" />
            </div>
          }
        </div>
      }
    </div>
  `,
  styles: `
    .wrap {
      display: flex;
      flex-direction: column;
      gap: 12px;
      padding: 14px;
    }
    .list,
    .ghost-list,
    .sources {
      display: flex;
      flex-direction: column;
      gap: 10px;
      margin: 0;
      padding: 0;
      list-style: none;
    }
    .task,
    .ghost {
      background: var(--surface);
      border: 1px solid var(--border);
      border-radius: var(--radius);
      transition:
        background var(--fast) var(--ease),
        border-color var(--fast) var(--ease);
    }
    .ghost {
      display: flex;
      flex-direction: column;
      gap: 10px;
      padding: 14px;
    }
    .task.highlight {
      background: var(--accent-soft);
      border-color: var(--accent-line);
    }
    .head {
      display: grid;
      width: 100%;
      gap: 6px;
      padding: 12px 14px 8px;
      background: none;
      border: 0;
      text-align: left;
    }
    .line {
      display: flex;
      flex-wrap: wrap;
      align-items: center;
      gap: 6px;
    }
    .time {
      padding: 1px 7px;
      background: var(--accent-soft);
      border-radius: 6px;
      color: color-mix(in srgb, var(--accent) 85%, black);
      font-size: 12px;
      font-weight: 600;
    }
    .title {
      font-weight: 600;
    }
    .sources {
      gap: 4px;
      padding: 0 14px 10px;
    }
    .source {
      display: flex;
      flex-direction: column;
      padding: 6px 10px;
      border-left: 2px solid var(--border);
      font-size: 13px;
      transition: border-color var(--fast) var(--ease);
    }
    .source.hl {
      border-left-color: var(--accent);
    }
    .from {
      color: var(--ink-soft);
      font-size: 12px;
      font-weight: 600;
    }
    .said {
      overflow-wrap: anywhere;
      white-space: pre-wrap;
    }
    .check {
      display: flex;
      flex-direction: column;
      gap: 10px;
      padding: 12px 14px 14px;
      border-top: 1px solid var(--border);
    }
    .verdict {
      display: flex;
      align-items: center;
      justify-content: space-between;
      gap: 8px;
    }
    .explain {
      font-size: 14px;
    }
    .frames {
      display: grid;
      grid-template-columns: 1fr 1fr;
      gap: 8px;
    }
    .shot {
      margin: 0;
      transition: opacity var(--slow) var(--ease);
    }
    .shot.missing {
      display: none;
    }
    .zoom {
      position: relative;
      display: block;
      width: 100%;
      padding: 0;
      overflow: hidden;
      background: var(--stage);
      border: 1px solid var(--border);
      border-radius: 8px;
    }
    img {
      display: block;
      width: 100%;
      height: auto;
      max-height: 160px;
      object-fit: contain;
    }
    .magnify {
      position: absolute;
      right: 6px;
      bottom: 6px;
      display: grid;
      width: 26px;
      height: 26px;
      place-items: center;
      background: rgb(22 22 22 / 70%);
      border-radius: 6px;
      color: #fff;
      opacity: 0;
      transition: opacity var(--fast) var(--ease);
    }
    .zoom:hover .magnify,
    .zoom:focus-visible .magnify {
      opacity: 1;
    }
    figcaption {
      margin-top: 4px;
      color: var(--ink-soft);
      font-size: 12px;
      font-weight: 600;
      text-align: center;
    }
    .decided {
      display: flex;
      align-items: center;
      gap: 6px;
      color: var(--ink-soft);
      font-size: 13px;
    }
    .confirm {
      display: flex;
      flex-wrap: wrap;
      gap: 8px;
    }
    .state {
      display: flex;
      flex-direction: column;
      align-items: center;
      gap: 6px;
      padding: 36px 16px;
      text-align: center;
    }
    .lead {
      font-weight: 600;
    }
    .hint {
      max-width: 34ch;
      color: var(--ink-soft);
      font-size: 14px;
    }
    .spinner {
      width: 22px;
      height: 22px;
      border: 3px solid var(--accent-line);
      border-top-color: var(--accent);
      border-radius: 50%;
      animation: spin 800ms linear infinite;
    }
    @keyframes spin {
      to {
        transform: rotate(360deg);
      }
    }
  `,
})
export class Changes {
  protected readonly store = inject(ReviewStore);
  private readonly modal = inject(Modal);
  private readonly injector = inject(Injector);

  protected readonly sides = [
    { id: "before", label: "Antes" },
    { id: "after", label: "Después" },
  ] as const;

  protected readonly busy = signal<number | null>(null);
  protected readonly retrying = signal(false);
  protected readonly problem = signal<string | null>(null);
  protected readonly missing = signal<readonly string[]>([]);
  private readonly origin = signal<ReadonlyMap<number, readonly Comment[]>>(new Map());

  protected readonly status = computed(() => this.store.boardData()?.tasks_status ?? null);
  protected readonly canConfirm = computed(() => this.store.versionData()?.can.confirm ?? false);
  protected readonly loadError = computed(() => toApiError(this.store.board.error()).message);
  protected readonly idle = computed(() =>
    this.store.editorActor()
      ? "Cuando el cliente pida cambios, la IA convertirá sus comentarios en tareas y aparecerán aquí."
      : "Cuando pidas cambios, la IA convertirá tus comentarios en tareas para el editor.",
  );

  constructor() {
    effect(() => {
      const wanted = new Set(this.store.taskList().map((task) => task.origin_number));
      const current = this.store.number();
      untracked(() => {
        for (const number of wanted) {
          if (number !== current && !this.origin().has(number)) {
            void this.load(number);
          }
        }
      });
    });
  }

  protected clock(ms: number): string {
    return formatClock(ms);
  }

  protected isHighlighted(task: Task): boolean {
    const ids = this.store.highlighted();
    return task.comment_ids.length > 0 && task.comment_ids.every((id) => ids.includes(id));
  }

  protected origins(task: Task): readonly Comment[] | null {
    const pool =
      task.origin_number === this.store.number() ? this.store.commentList() : this.origin().get(task.origin_number);
    if (pool === undefined) {
      return null;
    }
    const found = pool.filter((comment) => task.comment_ids.includes(comment.id));
    return found.length === 0 ? null : found;
  }

  protected verdictFor(check: NonNullable<Task["verification"]>) {
    return verdictOf(check);
  }

  protected choices(task: Task) {
    return nextConfirmations(task);
  }

  protected frame(task: Task, side: "before" | "after"): string {
    const scope = this.store.scope();
    const number = this.store.number();
    return scope === null || number === undefined
      ? ""
      : `${versionPath(scope, number)}/tasks/${task.id}/frames/${side}`;
  }

  protected hide(key: string): void {
    this.missing.update((all) => [...all, key]);
  }

  protected zoom(task: Task, side: "before" | "after", label: string): void {
    this.modal.open(FrameDialog, {
      label: `${label} · ${task.title}`,
      data: { title: `${label} · ${task.title}`, src: this.frame(task, side) },
      width: "min(960px, calc(100vw - 24px))",
      injector: this.injector,
    });
  }

  protected async confirm(task: Task, confirmation: Confirmation): Promise<void> {
    await this.act(task.id, () => this.store.confirm(task, confirmation));
  }

  protected async retryVerification(task: Task): Promise<void> {
    await this.act(task.id, () => this.store.retryVerification(task));
  }

  protected async retryTasks(): Promise<void> {
    this.retrying.set(true);
    this.problem.set(null);
    try {
      await this.store.retryTasks();
    } catch (error) {
      this.problem.set(toApiError(error).message);
    } finally {
      this.retrying.set(false);
    }
  }

  private async act(id: number, action: () => Promise<void>): Promise<void> {
    this.busy.set(id);
    this.problem.set(null);
    try {
      await action();
    } catch (error) {
      this.problem.set(toApiError(error).message);
    } finally {
      this.busy.set(null);
    }
  }

  private async load(number: number): Promise<void> {
    this.origin.update((all) => new Map(all).set(number, []));
    try {
      const comments = await this.store.commentsOf(number);
      this.origin.update((all) => new Map(all).set(number, comments));
    } catch {
      this.origin.update((all) => new Map(all).set(number, []));
    }
  }
}
