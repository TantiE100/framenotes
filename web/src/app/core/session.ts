import { Injectable, inject, signal } from "@angular/core";
import { Api } from "./api";
import type { Editor, LoginInput } from "./contract/types";
import { ApiError } from "./errors";

@Injectable({ providedIn: "root" })
export class Session {
  private readonly api = inject(Api);
  private pending: Promise<Editor | null> | undefined;

  readonly editor = signal<Editor | null>(null);
  readonly loaded = signal(false);

  async restore(): Promise<Editor | null> {
    if (this.loaded()) {
      return this.editor();
    }
    this.pending ??= this.fetch();
    return this.pending;
  }

  async login(input: LoginInput): Promise<Editor> {
    const editor = await this.api.post<Editor>("/api/auth/login", input);
    this.editor.set(editor);
    this.loaded.set(true);
    return editor;
  }

  async logout(): Promise<void> {
    await this.api.post<void>("/api/auth/logout");
    this.clear();
  }

  clear(): void {
    this.editor.set(null);
    this.loaded.set(true);
    this.pending = undefined;
  }

  private async fetch(): Promise<Editor | null> {
    try {
      const editor = await this.api.get<Editor>("/api/auth/me");
      this.editor.set(editor);
      return editor;
    } catch (error) {
      if (error instanceof ApiError && error.is("invalid_session")) {
        this.editor.set(null);
        return null;
      }
      throw error;
    } finally {
      this.loaded.set(true);
      this.pending = undefined;
    }
  }
}
