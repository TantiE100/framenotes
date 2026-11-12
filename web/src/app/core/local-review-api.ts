import { Injectable, computed, effect, signal } from '@angular/core';
import { NewComment, ReviewApi } from './review-api';
import { ReviewComment, Version, VersionStatus } from './models';
import { DemoData, createDemoData } from './seed';

const STORAGE_KEY = 'framenotes.poc.v1';

@Injectable()
export class LocalReviewApi extends ReviewApi {
  private readonly state = signal<DemoData>(this.load());

  readonly projects = computed(() => this.state().projects);
  readonly versions = computed(() => this.state().versions);
  readonly comments = computed(() => this.state().comments);

  constructor() {
    super();
    effect(() => localStorage.setItem(STORAGE_KEY, JSON.stringify(this.state())));
  }

  addComment(input: NewComment): ReviewComment {
    const comment: ReviewComment = {
      id: crypto.randomUUID(),
      versionId: input.versionId,
      frame: input.frame,
      author: input.author.name,
      role: input.author.role,
      text: input.text,
      createdAt: new Date().toISOString(),
      resolved: false,
      strokes: input.strokes,
    };
    this.state.update((s) => ({ ...s, comments: [...s.comments, comment] }));
    return comment;
  }

  setResolved(commentId: string, resolved: boolean): void {
    this.state.update((s) => ({
      ...s,
      comments: s.comments.map((c) => (c.id === commentId ? { ...c, resolved } : c)),
    }));
  }

  deleteComment(commentId: string): void {
    this.state.update((s) => ({ ...s, comments: s.comments.filter((c) => c.id !== commentId) }));
  }

  approveVersion(versionId: string, by: string): void {
    this.decide(versionId, 'approved', by);
  }

  requestChanges(versionId: string, by: string): void {
    this.decide(versionId, 'changes_requested', by);
  }

  resetDemo(): void {
    this.state.set(createDemoData());
  }

  private decide(versionId: string, status: VersionStatus, by: string) {
    const decision = { by, at: new Date().toISOString() };
    this.state.update((s) => ({
      ...s,
      versions: s.versions.map((v): Version =>
        v.id === versionId ? { ...v, status, decision } : v,
      ),
    }));
  }

  private load(): DemoData {
    try {
      const raw = localStorage.getItem(STORAGE_KEY);
      if (raw) return JSON.parse(raw) as DemoData;
    } catch {}
    return createDemoData();
  }
}
