import { httpResource } from "@angular/common/http";
import { computed, effect, Injectable, inject, signal, untracked } from "@angular/core";
import { Router } from "@angular/router";
import { Api } from "../../core/api";
import { limits } from "../../core/contract/limits.gen";
import type {
  Comment,
  Decision,
  FrameRate,
  ProjectDetail,
  Stroke,
  Task,
  TaskBoard,
  Tool,
  TranscriptSegment,
  VersionDetail,
} from "../../core/contract/types";
import { type ApiError, toApiError } from "../../core/errors";
import { poll } from "../../core/polling";
import { loaded } from "../../core/resource";
import { appPath, projectPath, type Scope, versionPath } from "../../core/scope";
import { finishStroke, undoStroke } from "./drawing.model";
import { Identity } from "./identity";
import { type Confirmation, hasPendingVerification } from "./tasks.model";
import { clampFrame, frameAtMs, totalFrames } from "./time.model";

export type TabId = "comments" | "changes" | "transcript" | "assistant";

export interface PlayerHandle {
  seek(frame: number): void;
  pause(): void;
  play(): void;
  toggle(): void;
  step(delta: number): void;
}

export interface Draft {
  readonly frame: number;
  readonly body: string;
  readonly strokes: Stroke[];
  readonly tool: Tool;
  readonly editing: number | null;
}

export interface Seek {
  readonly number: number;
  readonly ms: number;
}

interface Items<T> {
  items: T[];
}

@Injectable()
export class ReviewStore {
  private readonly api = inject(Api);
  private readonly router = inject(Router);
  private readonly identity = inject(Identity);
  private player: PlayerHandle | null = null;

  readonly scope = signal<Scope | null>(null);
  readonly number = signal<number | undefined>(undefined);
  readonly tab = signal<TabId>("comments");

  readonly project = httpResource<ProjectDetail>(() => {
    const scope = this.scope();
    return scope === null ? undefined : projectPath(scope);
  });

  readonly version = httpResource<VersionDetail>(() => {
    const scope = this.scope();
    const number = this.number();
    return scope === null || number === undefined ? undefined : versionPath(scope, number);
  });

  private readonly readyBase = computed(() => {
    const scope = this.scope();
    const number = this.number();
    const version = loaded(this.version);
    if (scope === null || number === undefined || version?.status !== "ready") {
      return undefined;
    }
    return versionPath(scope, number);
  });

  readonly comments = httpResource<Items<Comment>>(() => {
    const base = this.readyBase();
    return base === undefined ? undefined : `${base}/comments`;
  });

  readonly board = httpResource<TaskBoard>(() => {
    const base = this.readyBase();
    return base === undefined ? undefined : `${base}/tasks`;
  });

  readonly transcript = httpResource<Items<TranscriptSegment>>(() => {
    const base = this.readyBase();
    return base === undefined ? undefined : `${base}/transcript`;
  });

  readonly projectData = computed(() => loaded(this.project));
  readonly versionData = computed(() => loaded(this.version));
  readonly commentList = computed(() => loaded(this.comments)?.items ?? []);
  readonly boardData = computed(() => loaded(this.board));
  readonly taskList = computed<Task[]>(() => this.boardData()?.tasks ?? []);
  readonly segments = computed(() => loaded(this.transcript)?.items ?? []);

  readonly media = computed(() => this.versionData()?.media ?? null);
  readonly rate = computed<FrameRate | null>(() => this.media()?.frame_rate ?? null);
  readonly total = computed(() => {
    const media = this.media();
    return media === null ? 1 : totalFrames(media.duration_ms, media.frame_rate);
  });
  readonly editorActor = computed(() => this.scope()?.kind === "editor");

  readonly frame = signal(0);
  readonly playing = signal(false);
  readonly focused = signal<number | null>(null);
  readonly highlighted = signal<readonly number[]>([]);
  readonly draft = signal<Draft | null>(null);
  readonly saving = signal(false);
  readonly draftError = signal<ApiError | null>(null);
  readonly pendingSeek = signal<Seek | null>(null);
  readonly subtitles = signal(false);

  constructor() {
    effect(() => {
      const project = this.projectData();
      const scope = this.scope();
      if (scope !== null && project !== undefined && this.number() === undefined && project.latest_number !== null) {
        void this.router.navigate(appPath(scope, project.latest_number), { replaceUrl: true });
      }
    });

    effect(() => {
      this.number();
      untracked(() => this.reset());
    });

    poll(
      () => this.projectData()?.status === "processing" || this.versionData()?.status === "processing",
      () => {
        this.project.reload();
        this.version.reload();
      },
    );

    poll(
      () => this.versionData()?.tasks_status === "generating" || hasPendingVerification(this.taskList()),
      () => {
        this.version.reload();
        this.board.reload();
      },
    );
  }

  setRoute(scope: Scope, number: number | undefined): void {
    const current = this.scope();
    const same = current !== null && JSON.stringify(current) === JSON.stringify(scope);
    if (!same) {
      this.scope.set(scope);
    }
    this.number.set(number);
  }

  registerPlayer(handle: PlayerHandle): () => void {
    this.player = handle;
    const seek = this.pendingSeek();
    if (seek !== null && seek.number === this.number()) {
      this.pendingSeek.set(null);
      this.seekMs(seek.ms);
    }
    return () => {
      if (this.player === handle) {
        this.player = null;
      }
    };
  }

  seekFrame(frame: number): void {
    const target = clampFrame(frame, this.total());
    this.player?.pause();
    this.player?.seek(target);
  }

  seekMs(ms: number): void {
    const rate = this.rate();
    if (rate !== null) {
      this.seekFrame(frameAtMs(ms, rate));
    }
  }

  hasVersion(number: number): boolean {
    return this.projectData()?.versions.some((version) => version.number === number) ?? false;
  }

  goTo(number: number, ms: number): void {
    const scope = this.scope();
    if (scope === null || !this.hasVersion(number)) {
      return;
    }
    if (number === this.number()) {
      this.seekMs(ms);
      return;
    }
    this.pendingSeek.set({ number, ms });
    void this.router.navigate(appPath(scope, number));
  }

  focusComment(comment: Comment): void {
    this.seekFrame(comment.frame);
    this.draft.set(null);
    this.highlighted.set([]);
    this.focused.set(comment.id);
  }

  focusTask(task: Task): void {
    this.seekMs(task.at_ms);
    this.draft.set(null);
    this.focused.set(null);
    this.highlighted.set(task.comment_ids);
  }

  clearFocus(): void {
    this.focused.set(null);
  }

  startDraft(): void {
    if (!this.versionData()?.can.comment) {
      return;
    }
    this.player?.pause();
    this.focused.set(null);
    this.highlighted.set([]);
    this.draftError.set(null);
    this.tab.set("comments");
    this.draft.set({ frame: this.frame(), body: "", strokes: [], tool: "pen", editing: null });
  }

  startEdit(comment: Comment): void {
    this.seekFrame(comment.frame);
    this.focused.set(null);
    this.highlighted.set([]);
    this.draftError.set(null);
    this.draft.set({
      frame: comment.frame,
      body: comment.body,
      strokes: comment.drawing.map((stroke) => ({ tool: stroke.tool, points: [...stroke.points] })),
      tool: "pen",
      editing: comment.id,
    });
  }

  cancelDraft(): void {
    this.draft.set(null);
    this.draftError.set(null);
  }

  setBody(body: string): void {
    this.draft.update((draft) => (draft === null ? draft : { ...draft, body }));
  }

  setTool(tool: Tool): void {
    this.draft.update((draft) => (draft === null ? draft : { ...draft, tool }));
  }

  addStroke(stroke: Stroke): void {
    this.draft.update((draft) => (draft === null ? draft : { ...draft, strokes: [...draft.strokes, stroke] }));
  }

  undo(): void {
    this.draft.update((draft) => (draft === null ? draft : { ...draft, strokes: undoStroke(draft.strokes) }));
  }

  async saveDraft(): Promise<void> {
    const draft = this.draft();
    const scope = this.scope();
    const number = this.number();
    if (draft === null || scope === null || number === undefined || this.saving()) {
      return;
    }
    this.saving.set(true);
    this.draftError.set(null);
    try {
      const base = `${versionPath(scope, number)}/comments`;
      const saved =
        draft.editing === null
          ? await this.api.post<Comment>(base, {
              frame: draft.frame,
              author: this.identity.name(),
              body: draft.body,
              drawing: draft.strokes,
            })
          : await this.api.put<Comment>(`${base}/${draft.editing}`, { body: draft.body, drawing: draft.strokes });
      this.draft.set(null);
      this.comments.reload();
      this.version.reload();
      this.focused.set(saved.id);
    } catch (error) {
      this.draftError.set(toApiError(error));
    } finally {
      this.saving.set(false);
    }
  }

  async deleteComment(comment: Comment): Promise<void> {
    const scope = this.scope();
    const number = this.number();
    if (scope === null || number === undefined) {
      return;
    }
    await this.api.delete(`${versionPath(scope, number)}/comments/${comment.id}`);
    if (this.focused() === comment.id) {
      this.focused.set(null);
    }
    this.comments.reload();
    this.version.reload();
  }

  async decide(decision: Decision): Promise<void> {
    const scope = this.scope();
    const number = this.number();
    if (scope === null || number === undefined) {
      return;
    }
    await this.api.post(`${versionPath(scope, number)}/decision`, { decision, author: this.identity.name() });
    this.tab.set(decision === "changes_requested" ? "changes" : this.tab());
    this.refresh();
  }

  async confirm(task: Task, confirmation: Confirmation): Promise<void> {
    const scope = this.scope();
    const number = this.number();
    if (scope === null || number === undefined) {
      return;
    }
    await this.api.put(`${versionPath(scope, number)}/tasks/${task.id}/confirmation`, {
      confirmation,
      author: this.identity.name(),
    });
    this.refresh();
  }

  async retryTasks(): Promise<void> {
    const scope = this.scope();
    const number = this.number();
    if (scope === null || number === undefined) {
      return;
    }
    await this.api.post(`${versionPath(scope, number)}/tasks/retry`);
    this.refresh();
  }

  async retryVerification(task: Task): Promise<void> {
    const scope = this.scope();
    const number = this.number();
    if (scope === null || number === undefined) {
      return;
    }
    await this.api.post(`${versionPath(scope, number)}/tasks/${task.id}/verification/retry`);
    this.refresh();
  }

  async commentsOf(number: number): Promise<Comment[]> {
    const scope = this.scope();
    if (scope === null) {
      return [];
    }
    return (await this.api.get<Items<Comment>>(`${versionPath(scope, number)}/comments`)).items;
  }

  refresh(): void {
    this.project.reload();
    this.version.reload();
    this.comments.reload();
    this.board.reload();
  }

  endStroke(stroke: Stroke): void {
    const finished = finishStroke(stroke, limits.Stroke.points.maxItems);
    const draft = this.draft();
    if (finished !== null && draft !== null && draft.strokes.length < limits.CommentInput.drawing.maxItems) {
      this.addStroke(finished);
    }
  }

  private reset(): void {
    this.frame.set(0);
    this.playing.set(false);
    this.focused.set(null);
    this.highlighted.set([]);
    this.draft.set(null);
    this.draftError.set(null);
  }
}
