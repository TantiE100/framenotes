import { computed, DestroyRef, Injectable, inject, signal } from "@angular/core";
import { Router } from "@angular/router";
import { failureOf } from "../../core/api";
import { ApiError, NETWORK_MESSAGE, toApiError, UNEXPECTED_MESSAGE } from "../../core/errors";
import { projectPath } from "../../core/scope";
import { Session } from "../../core/session";
import { type AssistantMessage, lastFailed, payloadOf } from "./chat.model";
import { ReviewStore } from "./store";
import { feed, flush, type SseEvent } from "./stream.model";

const INTERRUPTED = "La respuesta se interrumpió antes de terminar.";

@Injectable()
export class Chat {
  private readonly store = inject(ReviewStore);
  private readonly session = inject(Session);
  private readonly router = inject(Router);
  private controller: AbortController | undefined;
  private sequence = 0;

  readonly messages = signal<AssistantMessage[]>([]);
  readonly busy = computed(() => this.messages().some((message) => message.status === "streaming"));
  readonly failed = computed(() => lastFailed(this.messages()));

  constructor() {
    inject(DestroyRef).onDestroy(() => this.controller?.abort());
  }

  async ask(question: string): Promise<void> {
    const text = question.trim();
    if (text === "" || this.busy()) {
      return;
    }
    this.messages.update((all) => [...all, { id: this.next(), role: "user", content: text, status: "done" }]);
    await this.answer();
  }

  async retry(): Promise<void> {
    if (this.failed() === undefined || this.busy()) {
      return;
    }
    this.messages.update((all) => all.slice(0, -1));
    await this.answer();
  }

  private async answer(): Promise<void> {
    const scope = this.store.scope();
    if (scope === null) {
      return;
    }
    const payload = payloadOf(this.messages());
    const id = this.next();
    this.messages.update((all) => [...all, { id, role: "assistant", content: "", status: "streaming" }]);
    this.controller = new AbortController();
    try {
      const response = await fetch(`${projectPath(scope)}/assistant`, {
        method: "POST",
        headers: { "Content-Type": "application/json", Accept: "text/event-stream" },
        body: JSON.stringify({ messages: payload }),
        signal: this.controller.signal,
      });
      if (!response.ok) {
        await failureOf(response);
      }
      await this.read(response, id);
    } catch (error) {
      if (error instanceof DOMException && error.name === "AbortError") {
        return;
      }
      this.fail(id, this.describe(error));
      await this.expireIfNeeded(error);
    }
  }

  private async read(response: Response, id: number): Promise<void> {
    const reader = response.body?.getReader();
    if (reader === undefined) {
      this.fail(id, UNEXPECTED_MESSAGE);
      return;
    }
    const decoder = new TextDecoder();
    let buffer = "";
    let finished = false;
    const apply = (events: SseEvent[]) => {
      for (const event of events) {
        if (event.kind === "delta") {
          this.patch(id, (message) => ({ ...message, content: message.content + event.text }));
        } else if (event.kind === "done") {
          finished = true;
          this.patch(id, (message) => ({ ...message, status: "done" }));
        } else {
          finished = true;
          this.fail(id, event.message);
        }
      }
    };
    for (;;) {
      const { done, value } = await reader.read();
      if (done) {
        break;
      }
      const result = feed(buffer, decoder.decode(value, { stream: true }));
      buffer = result.buffer;
      apply(result.events);
    }
    apply(flush(buffer + decoder.decode()));
    if (!finished) {
      this.fail(id, INTERRUPTED);
    }
  }

  private describe(error: unknown): string {
    if (error instanceof TypeError) {
      return NETWORK_MESSAGE;
    }
    return toApiError(error).message;
  }

  private async expireIfNeeded(error: unknown): Promise<void> {
    if (error instanceof ApiError && error.is("invalid_session") && this.session.editor() !== null) {
      this.session.clear();
      await this.router.navigate(["/login"], { queryParams: { next: this.router.url } });
    }
  }

  private fail(id: number, message: string): void {
    this.patch(id, (current) => ({ ...current, status: "error", error: message }));
  }

  private patch(id: number, change: (message: AssistantMessage) => AssistantMessage): void {
    this.messages.update((all) => all.map((message) => (message.id === id ? change(message) : message)));
  }

  private next(): number {
    this.sequence += 1;
    return this.sequence;
  }
}
