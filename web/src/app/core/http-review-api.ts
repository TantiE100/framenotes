import { HttpClient, HttpErrorResponse } from '@angular/common/http';
import { Injectable, inject, signal } from '@angular/core';
import { firstValueFrom } from 'rxjs';
import { MESSAGES } from '../messages';
import { Project, ReviewComment, Version } from './models';
import { NewComment, ReviewApi } from './review-api';

const API = '/api';

@Injectable()
export class HttpReviewApi extends ReviewApi {
  private readonly http = inject(HttpClient);

  readonly projects = signal<Project[]>([]);
  readonly versions = signal<Version[]>([]);
  readonly comments = signal<ReviewComment[]>([]);
  readonly error = signal<string | null>(null);

  async load(): Promise<void> {
    await this.run(async () => {
      const [projects, versions, comments] = await Promise.all([
        firstValueFrom(this.http.get<Project[]>(`${API}/projects`)),
        firstValueFrom(this.http.get<Version[]>(`${API}/versions`)),
        firstValueFrom(this.http.get<ReviewComment[]>(`${API}/comments`)),
      ]);
      this.projects.set(projects);
      this.versions.set(versions);
      this.comments.set(comments);
    });
  }

  addComment(input: NewComment): Promise<ReviewComment | null> {
    return this.run(async () => {
      const comment = await firstValueFrom(
        this.http.post<ReviewComment>(`${API}/versions/${input.versionId}/comments`, {
          frame: input.frame,
          text: input.text,
          strokes: input.strokes,
          author: input.author.name,
          role: input.author.role,
        }),
      );
      this.comments.update((list) => [...list, comment]);
      return comment;
    }, null);
  }

  setResolved(commentId: string, resolved: boolean): Promise<void> {
    return this.run(async () => {
      const updated = await firstValueFrom(
        this.http.patch<ReviewComment>(`${API}/comments/${commentId}`, { resolved }),
      );
      this.comments.update((list) => list.map((c) => (c.id === commentId ? updated : c)));
    });
  }

  deleteComment(commentId: string): Promise<void> {
    return this.run(async () => {
      await firstValueFrom(this.http.delete<void>(`${API}/comments/${commentId}`));
      this.comments.update((list) => list.filter((c) => c.id !== commentId));
    });
  }

  approveVersion(versionId: string, by: string): Promise<void> {
    return this.decide(versionId, 'approve', by);
  }

  requestChanges(versionId: string, by: string): Promise<void> {
    return this.decide(versionId, 'request-changes', by);
  }

  resetDemo(): Promise<void> {
    return this.run(async () => {
      await firstValueFrom(this.http.post(`${API}/reset`, {}));
      await this.load();
    });
  }

  private decide(versionId: string, action: 'approve' | 'request-changes', by: string) {
    return this.run(async () => {
      const updated = await firstValueFrom(
        this.http.post<Version>(`${API}/versions/${versionId}/${action}`, { by }),
      );
      this.versions.update((list) => list.map((v) => (v.id === versionId ? updated : v)));
    });
  }

  private async run<T>(action: () => Promise<T>, fallback?: T): Promise<T> {
    try {
      const result = await action();
      this.error.set(null);
      return result;
    } catch (error) {
      this.error.set(describe(error));
      return fallback as T;
    }
  }
}

function describe(error: unknown): string {
  if (error instanceof HttpErrorResponse) {
    if (error.status === 0) return MESSAGES.errors.cannotConnectApi;
    return error.error?.error ?? MESSAGES.errors.serverResponded(error.status);
  }
  return MESSAGES.errors.unexpected;
}
