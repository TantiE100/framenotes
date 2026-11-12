import {
  ChangeDetectionStrategy,
  Component,
  ElementRef,
  computed,
  effect,
  inject,
  signal,
  viewChild,
} from '@angular/core';
import { Icon } from '../../shared/icon';
import { ChatService } from './chat-service';

const PROJECT_SUGGESTIONS = [
  '¿Cómo dejo un comentario en un cuadro?',
  '¿Qué proyectos tienen cambios pendientes?',
  '¿Cuál es la diferencia entre Cliente y Editor?',
];

const VERSION_SUGGESTIONS = [
  '¿Qué observaciones pendientes tiene esta versión?',
  'Resume los cambios que pidió el cliente',
  '¿Cómo dejo un comentario en un cuadro?',
];

@Component({
  selector: 'fn-chat-widget',
  changeDetection: ChangeDetectionStrategy.OnPush,
  imports: [Icon],
  template: `
    <button
      type="button"
      class="launcher"
      [class.on]="open()"
      [attr.aria-expanded]="open()"
      aria-controls="fn-chat-panel"
      (click)="toggle()"
    >
      <fn-icon name="sparkle" [size]="15" />
      Asistente
    </button>

    @if (open()) {
      <section id="fn-chat-panel" class="panel" aria-label="Asistente de Framenotes">
        <header>
          <div>
            <strong>Asistente de Framenotes</strong>
            <span>{{ chat.versionId() ? 'Conoce la versión que estás revisando' : 'Conoce tus proyectos' }}</span>
          </div>
          <button
            type="button"
            class="icon-btn"
            title="Nueva conversación"
            [disabled]="!chat.messages().length"
            (click)="chat.clear()"
          >
            <fn-icon name="reset" [size]="15" />
          </button>
          <button type="button" class="icon-btn" title="Cerrar" (click)="open.set(false)">
            <fn-icon name="close" [size]="16" />
          </button>
        </header>

        <div class="log" #log aria-live="polite">
          @if (!chat.messages().length) {
            <p class="hint">Pregúntame por las observaciones, los cambios pedidos o cómo usar la plataforma.</p>
            <div class="chips">
              @for (suggestion of suggestions(); track suggestion) {
                <button type="button" class="chip" (click)="ask(suggestion)">{{ suggestion }}</button>
              }
            </div>
          }
          @for (message of chat.messages(); track $index) {
            <div class="bubble" [class.user]="message.role === 'user'" [class.failed]="message.failed">
              {{ message.text }}
            </div>
          }
          @if (chat.sending()) {
            <div class="bubble typing" aria-label="Escribiendo">
              <span></span><span></span><span></span>
            </div>
          }
        </div>

        <form (submit)="submit($event)">
          <textarea
            rows="1"
            placeholder="Escribe tu pregunta"
            aria-label="Mensaje para el asistente"
            [value]="draft()"
            (input)="draft.set($any($event.target).value)"
            (keydown.enter)="onEnter($event)"
          ></textarea>
          <button type="submit" class="send" [disabled]="!draft().trim() || chat.sending()" title="Enviar">
            <fn-icon name="send" [size]="15" />
          </button>
        </form>
      </section>
    }
  `,
  styles: `
    :host {
      display: contents;
    }
    .launcher {
      display: inline-flex;
      align-items: center;
      gap: 6px;
      height: 32px;
      padding: 0 12px;
      border: 1px solid var(--border-strong);
      border-radius: 9px;
      background: var(--surface-2);
      color: var(--text);
      font: 500 12.5px var(--font);
      cursor: pointer;
    }
    .launcher fn-icon {
      color: var(--accent);
    }
    .launcher:hover,
    .launcher.on {
      background: var(--surface-3);
    }
    .panel {
      position: fixed;
      top: 60px;
      right: 16px;
      z-index: 50;
      display: flex;
      flex-direction: column;
      width: min(380px, calc(100vw - 32px));
      height: min(560px, calc(100vh - 80px));
      border: 1px solid var(--border-strong);
      border-radius: 14px;
      background: var(--surface-1);
      box-shadow: 0 18px 48px rgba(0, 0, 0, 0.5);
      overflow: hidden;
    }
    header {
      display: flex;
      align-items: center;
      gap: 4px;
      padding: 12px 12px 12px 16px;
      border-bottom: 1px solid var(--border);
    }
    header div {
      display: flex;
      flex: 1;
      flex-direction: column;
      min-width: 0;
    }
    header strong {
      font-size: 14px;
      font-weight: 650;
    }
    header span {
      color: var(--text-muted);
      font-size: 11.5px;
    }
    .icon-btn {
      display: grid;
      place-items: center;
      width: 30px;
      height: 30px;
      border: 0;
      border-radius: 8px;
      background: transparent;
      color: var(--text-muted);
      cursor: pointer;
    }
    .icon-btn:hover:not(:disabled) {
      background: var(--surface-2);
      color: var(--text);
    }
    .icon-btn:disabled {
      opacity: 0.4;
      cursor: default;
    }
    .log {
      display: flex;
      flex: 1;
      flex-direction: column;
      gap: 10px;
      padding: 16px;
      overflow-y: auto;
    }
    .hint {
      margin: 0;
      color: var(--text-muted);
      font-size: 13px;
    }
    .chips {
      display: flex;
      flex-direction: column;
      gap: 6px;
    }
    .chip {
      padding: 9px 12px;
      border: 1px solid var(--border);
      border-radius: 10px;
      background: var(--surface-0);
      color: var(--text);
      font: 13px var(--font);
      text-align: left;
      cursor: pointer;
    }
    .chip:hover {
      border-color: var(--accent);
      background: var(--accent-soft);
    }
    .bubble {
      max-width: 88%;
      padding: 9px 12px;
      border-radius: 12px 12px 12px 4px;
      background: var(--surface-2);
      font-size: 13.5px;
      line-height: 1.45;
      white-space: pre-wrap;
      overflow-wrap: anywhere;
    }
    .bubble.user {
      align-self: flex-end;
      border-radius: 12px 12px 4px 12px;
      background: var(--accent-soft);
      color: var(--text);
    }
    .bubble.failed {
      background: var(--danger-soft);
      color: var(--danger);
    }
    .typing {
      display: flex;
      gap: 4px;
      width: fit-content;
    }
    .typing span {
      width: 6px;
      height: 6px;
      border-radius: 50%;
      background: var(--text-muted);
      animation: blink 1.2s infinite ease-in-out;
    }
    .typing span:nth-child(2) {
      animation-delay: 0.2s;
    }
    .typing span:nth-child(3) {
      animation-delay: 0.4s;
    }
    @keyframes blink {
      0%,
      80%,
      100% {
        opacity: 0.25;
      }
      40% {
        opacity: 1;
      }
    }
    form {
      display: flex;
      align-items: flex-end;
      gap: 8px;
      padding: 12px 16px 14px;
      border-top: 1px solid var(--border);
    }
    textarea {
      flex: 1;
      max-height: 96px;
      resize: none;
      padding: 9px 12px;
      border: 1px solid var(--border);
      border-radius: 10px;
      background: var(--surface-0);
      color: var(--text);
      font: 14px/1.4 var(--font);
      field-sizing: content;
    }
    textarea:focus {
      outline: none;
      border-color: var(--accent);
      box-shadow: 0 0 0 3px var(--accent-soft);
    }
    .send {
      display: grid;
      place-items: center;
      width: 36px;
      height: 36px;
      border: 0;
      border-radius: 10px;
      background: var(--accent);
      color: #0b0f33;
      cursor: pointer;
    }
    .send:disabled {
      opacity: 0.4;
      cursor: default;
    }
  `,
})
export class ChatWidget {
  protected readonly chat = inject(ChatService);
  protected readonly open = signal(false);
  protected readonly draft = signal('');
  protected readonly suggestions = computed(() =>
    this.chat.versionId() ? VERSION_SUGGESTIONS : PROJECT_SUGGESTIONS,
  );
  private readonly log = viewChild<ElementRef<HTMLElement>>('log');

  constructor() {
    effect(() => {
      this.chat.messages();
      this.chat.sending();
      const log = this.log()?.nativeElement;
      if (log) queueMicrotask(() => (log.scrollTop = log.scrollHeight));
    });
  }

  protected toggle() {
    this.open.update((v) => !v);
  }

  protected ask(text: string) {
    void this.chat.send(text);
  }

  protected onEnter(event: Event) {
    if ((event as KeyboardEvent).shiftKey) return;
    event.preventDefault();
    this.submit(event);
  }

  protected submit(event: Event) {
    event.preventDefault();
    const text = this.draft();
    if (!text.trim() || this.chat.sending()) return;
    this.draft.set('');
    void this.chat.send(text);
  }
}
