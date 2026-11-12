import { HttpClient, HttpErrorResponse } from '@angular/common/http';
import { Injectable, inject, signal } from '@angular/core';
import { firstValueFrom } from 'rxjs';
import { CurrentUser } from '../../core/current-user';
import { MESSAGES } from '../../messages';

export interface ChatMessage {
  role: 'user' | 'assistant';
  text: string;
  failed?: boolean;
}

@Injectable({ providedIn: 'root' })
export class ChatService {
  private readonly http = inject(HttpClient);
  private readonly currentUser = inject(CurrentUser);

  readonly versionId = signal<string | null>(null);
  readonly messages = signal<ChatMessage[]>([]);
  readonly sending = signal(false);

  async send(text: string): Promise<void> {
    const message = text.trim();
    if (!message || this.sending()) return;
    const history = this.messages()
      .filter((m) => !m.failed)
      .map(({ role, text }) => ({ role, text }));
    this.messages.update((list) => [...list, { role: 'user', text: message }]);
    this.sending.set(true);
    try {
      const { reply } = await firstValueFrom(
        this.http.post<{ reply: string }>('/api/chat', {
          message,
          history,
          versionId: this.versionId(),
          role: this.currentUser.role(),
        }),
      );
      this.messages.update((list) => [...list, { role: 'assistant', text: reply }]);
    } catch (error) {
      this.messages.update((list) => [
        ...list,
        { role: 'assistant', text: describe(error), failed: true },
      ]);
    } finally {
      this.sending.set(false);
    }
  }

  clear() {
    this.messages.set([]);
  }
}

function describe(error: unknown): string {
  if (error instanceof HttpErrorResponse) {
    if (error.status === 0) return MESSAGES.errors.cannotConnect;
    return error.error?.error ?? MESSAGES.errors.serverResponded(error.status);
  }
  return MESSAGES.errors.assistantNoReply;
}
