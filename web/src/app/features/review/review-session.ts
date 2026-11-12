import { Injectable, computed, inject, signal } from '@angular/core';
import { CurrentUser } from '../../core/current-user';
import { DrawTool, ReviewComment, Stroke, Version } from '../../core/models';
import { ReviewApi } from '../../core/review-api';
import { frameAt, timeOfFrame, toTimecode } from '../../core/timecode';

export type CommentFilter = 'all' | 'open' | 'resolved';

export const ANNOTATION_COLORS = ['#ff4d4f', '#ffc53d', '#52c41a', '#4096ff', '#ffffff'];

const ANNOTATION_HOLD_SECONDS = 1.5;

@Injectable()
export class ReviewSession {
  private readonly api = inject(ReviewApi);
  private readonly currentUser = inject(CurrentUser);
  private video: HTMLVideoElement | null = null;

  readonly version = signal<Version | null>(null);
  readonly fps = computed(() => this.version()?.fps ?? 24);

  readonly frame = signal(0);
  readonly totalFrames = signal(0);
  readonly paused = signal(true);
  readonly muted = signal(false);
  readonly rate = signal(1);
  readonly timecode = computed(() => toTimecode(this.frame(), this.fps()));
  readonly durationTimecode = computed(() =>
    toTimecode(Math.max(this.totalFrames() - 1, 0), this.fps()),
  );

  readonly filter = signal<CommentFilter>('all');
  readonly selectedId = signal<string | null>(null);
  readonly comments = computed(() => {
    const version = this.version();
    if (!version) return [];
    return this.api
      .comments()
      .filter((c) => c.versionId === version.id)
      .sort((a, b) => a.frame - b.frame || a.createdAt.localeCompare(b.createdAt));
  });
  readonly openCount = computed(() => this.comments().filter((c) => !c.resolved).length);
  readonly visibleComments = computed(() => {
    const filter = this.filter();
    if (filter === 'all') return this.comments();
    return this.comments().filter((c) => c.resolved === (filter === 'resolved'));
  });
  readonly activeIds = computed(() => {
    const frame = this.frame();
    const hold = Math.round(this.fps() * ANNOTATION_HOLD_SECONDS);
    return new Set(
      this.comments()
        .filter((c) => frame >= c.frame && frame < c.frame + hold)
        .map((c) => c.id),
    );
  });

  readonly tool = signal<DrawTool | null>(null);
  readonly color = signal(ANNOTATION_COLORS[0]);
  readonly draft = signal<Stroke[]>([]);
  readonly drawing = computed(() => this.tool() !== null);

  readonly overlay = computed<Stroke[]>(() => {
    if (this.drawing() || this.draft().length) return this.draft();
    const active = this.activeIds();
    return this.comments()
      .filter((c) => active.has(c.id))
      .flatMap((c) => c.strokes);
  });

  load(version: Version) {
    if (this.version()?.id === version.id) {
      this.version.set(version);
      return;
    }
    this.version.set(version);
    this.frame.set(0);
    this.totalFrames.set(0);
    this.paused.set(true);
    this.selectedId.set(null);
    this.tool.set(null);
    this.draft.set([]);
  }


  attach(video: HTMLVideoElement) {
    this.video = video;
  }

  detach() {
    this.video = null;
  }

  syncFromVideo(mediaTime = this.video?.currentTime ?? 0) {
    const last = Math.max(this.totalFrames() - 1, 0);
    this.frame.set(Math.min(frameAt(mediaTime, this.fps()), last));
  }


  play() {
    this.tool.set(null);
    void this.video?.play();
  }

  pause() {
    this.video?.pause();
  }

  togglePlay() {
    if (this.paused()) this.play();
    else this.pause();
  }

  step(frames: number) {
    this.pause();
    this.seekFrame(this.frame() + frames);
  }

  seekFrame(frame: number) {
    const last = Math.max(this.totalFrames() - 1, 0);
    const target = Math.min(Math.max(Math.round(frame), 0), last);
    this.frame.set(target);
    if (this.video) this.video.currentTime = timeOfFrame(target, this.fps());
  }

  toggleMute() {
    if (this.video) this.video.muted = !this.video.muted;
  }

  setRate(rate: number) {
    this.rate.set(rate);
    if (this.video) this.video.playbackRate = rate;
  }


  select(comment: ReviewComment) {
    this.selectedId.set(comment.id);
    this.tool.set(null);
    this.draft.set([]);
    this.pause();
    this.seekFrame(comment.frame);
  }

  async submit(text: string): Promise<boolean> {
    const version = this.version();
    if (!version || !text.trim()) return false;
    const comment = await this.api.addComment({
      versionId: version.id,
      frame: this.frame(),
      text: text.trim(),
      strokes: this.draft(),
      author: this.currentUser.user(),
    });
    if (!comment) return false;
    this.draft.set([]);
    this.tool.set(null);
    this.selectedId.set(comment.id);
    return true;
  }

  toggleResolved(comment: ReviewComment) {
    this.api.setResolved(comment.id, !comment.resolved);
  }

  remove(comment: ReviewComment) {
    if (this.selectedId() === comment.id) this.selectedId.set(null);
    this.api.deleteComment(comment.id);
  }

  approve() {
    const version = this.version();
    if (version) this.api.approveVersion(version.id, this.currentUser.user().name);
  }

  requestChanges() {
    const version = this.version();
    if (version) this.api.requestChanges(version.id, this.currentUser.user().name);
  }


  setTool(tool: DrawTool) {
    if (this.tool() === tool) {
      this.tool.set(null);
      return;
    }
    this.pause();
    this.selectedId.set(null);
    this.tool.set(tool);
  }

  addStroke(stroke: Stroke) {
    this.draft.update((strokes) => [...strokes, stroke]);
  }

  undoStroke() {
    this.draft.update((strokes) => strokes.slice(0, -1));
  }

  clearDraft() {
    this.draft.set([]);
    this.tool.set(null);
  }
}
