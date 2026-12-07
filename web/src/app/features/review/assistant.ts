import { NgTemplateOutlet } from "@angular/common";
import {
  afterRenderEffect,
  ChangeDetectionStrategy,
  Component,
  computed,
  type ElementRef,
  inject,
  signal,
  viewChild,
} from "@angular/core";
import { LucideRefreshCw, LucideSend, LucideSparkles } from "@lucide/angular";
import { limits } from "../../core/contract/limits.gen";
import { Button } from "../../shared/button";
import { Chat } from "./chat";
import { parseMarkdown } from "./markdown.model";
import { ReviewStore } from "./store";

export const EXAMPLES: readonly string[] = [
  "¿Qué falta para poder aprobar?",
  "¿Qué cambios se pidieron en la última ronda?",
  "¿Qué se dice en el video?",
];

@Component({
  selector: "fn-assistant",
  changeDetection: ChangeDetectionStrategy.OnPush,
  imports: [Button, NgTemplateOutlet, LucideRefreshCw, LucideSend, LucideSparkles],
  template: `
    <div #scroller class="scroller">
      @if (chat.messages().length === 0) {
        <div class="intro fade-in">
          <svg lucideSparkles size="26" class="glyph"></svg>
          <p class="lead">Pregunta sobre este proyecto</p>
          <p class="hint">Conoce las versiones, los comentarios, las tareas y lo que se dice en cada video.</p>
          <div class="examples">
            @for (example of examples; track example) {
              <button type="button" class="example" (click)="ask(example)">{{ example }}</button>
            }
          </div>
        </div>
      } @else {
        <ol class="thread" aria-live="polite">
          @for (message of chat.messages(); track message.id) {
            <li class="message" [class.user]="message.role === 'user'" animate.enter="rise-in">
              @if (message.role === "user") {
                <p class="bubble">{{ message.content }}</p>
              } @else {
                <div class="answer" [class.streaming]="message.status === 'streaming'">
                  @if (message.content === "" && message.status === "streaming") {
                    <span class="typing" aria-label="El asistente está escribiendo"><i></i><i></i><i></i></span>
                  }
                  @for (block of blocks(message.content); track $index) {
                    @if (block.kind === "paragraph") {
                      <p><ng-container [ngTemplateOutlet]="rich" [ngTemplateOutletContext]="{ $implicit: block.inlines }" /></p>
                    } @else if (block.kind === "quote") {
                      <blockquote><ng-container [ngTemplateOutlet]="rich" [ngTemplateOutletContext]="{ $implicit: block.inlines }" /></blockquote>
                    } @else if (block.ordered) {
                      <ol class="items">
                        @for (item of block.items; track $index) {
                          <li><ng-container [ngTemplateOutlet]="rich" [ngTemplateOutletContext]="{ $implicit: item }" /></li>
                        }
                      </ol>
                    } @else {
                      <ul class="items">
                        @for (item of block.items; track $index) {
                          <li><ng-container [ngTemplateOutlet]="rich" [ngTemplateOutletContext]="{ $implicit: item }" /></li>
                        }
                      </ul>
                    }
                  }
                  @if (message.status === "error") {
                    <div class="failure" role="alert">
                      <p>{{ message.error }}</p>
                      @if (chat.failed()?.id === message.id) {
                        <button fnButton size="sm" type="button" (click)="chat.retry()">
                          <svg lucideRefreshCw size="14"></svg>
                          Reenviar
                        </button>
                      }
                    </div>
                  }
                </div>
              }
            </li>
          }
        </ol>
      }
    </div>

    <ng-template #rich let-parts>
      @for (inline of parts; track $index) {
        @switch (inline.kind) {
          @case ("bold") {
            <strong>{{ inline.text }}</strong>
          }
          @case ("italic") {
            <em>{{ inline.text }}</em>
          }
          @case ("cite") {
            <button
              type="button"
              class="cite mono"
              [disabled]="!store.hasVersion(inline.version)"
              (click)="store.goTo(inline.version, inline.ms)"
            >
              {{ inline.label }}
            </button>
          }
          @default {
            <span>{{ inline.text }}</span>
          }
        }
      }
    </ng-template>

    <form class="input" (submit)="submit($event)">
      <textarea
        class="fn-input"
        rows="1"
        placeholder="Escribe tu pregunta"
        aria-label="Pregunta para el asistente"
        [maxLength]="max"
        [value]="text()"
        (input)="text.set($any($event.target).value)"
        (keydown)="keydown($event)"
      ></textarea>
      <button fnButton variant="primary" class="icon" type="submit" aria-label="Enviar" [disabled]="!canSend()">
        <svg lucideSend size="18"></svg>
      </button>
    </form>
  `,
  styles: `
    :host {
      display: flex;
      flex-direction: column;
      min-height: 0;
      height: 100%;
    }
    .scroller {
      flex: 1;
      min-height: 0;
      padding: 14px;
      overflow-y: auto;
    }
    .intro {
      display: flex;
      flex-direction: column;
      align-items: center;
      gap: 6px;
      padding: 20px 4px;
      text-align: center;
    }
    .glyph {
      color: var(--accent);
    }
    .lead {
      font-weight: 600;
    }
    .hint {
      max-width: 34ch;
      margin-bottom: 8px;
      color: var(--ink-soft);
      font-size: 14px;
    }
    .examples {
      display: flex;
      flex-direction: column;
      gap: 8px;
      width: 100%;
    }
    .example {
      padding: 10px 14px;
      background: var(--surface);
      border: 1px solid var(--border);
      border-radius: var(--radius);
      text-align: left;
      transition:
        border-color var(--fast) var(--ease),
        background var(--fast) var(--ease);
    }
    .example:hover {
      background: var(--accent-soft);
      border-color: var(--accent-line);
    }
    .thread {
      display: flex;
      flex-direction: column;
      gap: 14px;
      margin: 0;
      padding: 0;
      list-style: none;
    }
    .message {
      display: flex;
    }
    .message.user {
      justify-content: flex-end;
    }
    .bubble {
      max-width: 88%;
      padding: 8px 12px;
      background: var(--ink);
      border-radius: 14px 14px 4px 14px;
      color: #fff;
      overflow-wrap: anywhere;
      white-space: pre-wrap;
    }
    .answer {
      display: flex;
      flex-direction: column;
      gap: 8px;
      max-width: 100%;
      padding: 10px 14px;
      background: var(--surface);
      border: 1px solid var(--border);
      border-radius: 14px 14px 14px 4px;
      overflow-wrap: anywhere;
    }
    .answer p {
      margin: 0;
    }
    .answer blockquote {
      margin: 0;
      padding-left: 10px;
      border-left: 2px solid var(--border);
      color: var(--ink-soft);
    }
    .items {
      display: flex;
      flex-direction: column;
      gap: 4px;
      margin: 0;
      padding-left: 20px;
    }
    .cite {
      padding: 0 7px;
      background: var(--accent-soft);
      border: 1px solid var(--accent-line);
      border-radius: 6px;
      color: color-mix(in srgb, var(--accent) 80%, black);
      font-size: 12px;
      font-weight: 600;
      transition: background var(--fast) var(--ease);
    }
    .cite:hover:not(:disabled) {
      background: color-mix(in srgb, var(--accent) 22%, white);
    }
    .cite:disabled {
      opacity: 0.55;
      cursor: not-allowed;
    }
    .failure {
      display: flex;
      flex-direction: column;
      align-items: flex-start;
      gap: 8px;
      color: color-mix(in srgb, var(--unresolved) 80%, black);
    }
    .typing {
      display: inline-flex;
      gap: 4px;
      padding: 4px 0;
    }
    .typing i {
      width: 6px;
      height: 6px;
      background: var(--ink-soft);
      border-radius: 50%;
      animation: bounce 1s ease-in-out infinite;
    }
    .typing i:nth-child(2) {
      animation-delay: 0.15s;
    }
    .typing i:nth-child(3) {
      animation-delay: 0.3s;
    }
    @keyframes bounce {
      50% {
        opacity: 0.3;
        transform: translateY(-3px);
      }
    }
    .input {
      display: flex;
      align-items: flex-end;
      gap: 8px;
      padding: 10px 14px 14px;
      background: var(--surface);
      border-top: 1px solid var(--border);
    }
    .input textarea {
      min-height: 40px;
      max-height: 120px;
      resize: none;
      field-sizing: content;
    }
  `,
})
export class Assistant {
  protected readonly chat = inject(Chat);
  protected readonly store = inject(ReviewStore);
  private readonly scroller = viewChild.required<ElementRef<HTMLElement>>("scroller");

  protected readonly examples = EXAMPLES;
  protected readonly max = limits.ChatMessage.content.maxLength;
  protected readonly text = signal("");
  protected readonly canSend = computed(() => this.text().trim() !== "" && !this.chat.busy());

  constructor() {
    afterRenderEffect(() => {
      const messages = this.chat.messages();
      const element = this.scroller().nativeElement;
      if (messages.length > 0) {
        element.scrollTop = element.scrollHeight;
      }
    });
  }

  protected blocks(content: string) {
    return parseMarkdown(content);
  }

  protected submit(event: Event): void {
    event.preventDefault();
    this.ask(this.text());
  }

  protected ask(question: string): void {
    if (question.trim() === "" || this.chat.busy()) {
      return;
    }
    this.text.set("");
    void this.chat.ask(question);
  }

  protected keydown(event: KeyboardEvent): void {
    if (event.key === "Enter" && !event.shiftKey && !event.isComposing) {
      event.preventDefault();
      this.ask(this.text());
    }
  }
}
