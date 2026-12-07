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
import { LucideSearch, LucideX } from "@lucide/angular";
import { toApiError } from "../../core/errors";
import { Button } from "../../shared/button";
import { Notice } from "../../shared/notice";
import { Skeleton } from "../../shared/skeleton";
import { activeIndex, highlight, type Part, searchSegments } from "./search.model";
import { ReviewStore } from "./store";
import { formatClock, secondsOfFrame } from "./time.model";

interface Row {
  readonly index: number;
  readonly start: number;
  readonly parts: Part[];
}

@Component({
  selector: "fn-transcript",
  changeDetection: ChangeDetectionStrategy.OnPush,
  imports: [Button, Notice, Skeleton, LucideSearch, LucideX],
  template: `
    @if (store.transcript.hasValue()) {
      @if (store.segments().length === 0) {
        <div class="empty fade-in">
          <p class="lead">Esta versión no tiene voz</p>
          <p class="hint">No se detectó ninguna voz en el audio, así que no hay transcripción.</p>
        </div>
      } @else {
        <div class="search">
          <svg lucideSearch size="16" class="glass"></svg>
          <input
            class="fn-input field"
            type="search"
            placeholder="Buscar en la transcripción"
            aria-label="Buscar en la transcripción"
            [value]="query()"
            (input)="query.set($any($event.target).value)"
          />
          @if (query() !== "") {
            <button type="button" class="clear" aria-label="Borrar búsqueda" (click)="query.set('')">
              <svg lucideX size="16"></svg>
            </button>
          }
        </div>
        @if (searching()) {
          <p class="count" role="status">{{ countLabel() }}</p>
        }
        @if (rows().length === 0) {
          <div class="empty fade-in">
            <p class="lead">Sin coincidencias</p>
            <p class="hint">No hay coincidencias para «{{ query().trim() }}».</p>
          </div>
        } @else {
          <ul #list class="list">
            @for (row of rows(); track row.index) {
              <li>
                <button
                  type="button"
                  class="row"
                  [attr.data-index]="row.index"
                  [class.active]="row.index === active()"
                  [attr.aria-current]="row.index === active() ? 'true' : null"
                  (click)="jump(row.index)"
                >
                  <span class="time mono">{{ clock(row.start) }}</span>
                  <span class="text">
                    @for (part of row.parts; track $index) {
                      @if (part.match) {
                        <mark>{{ part.text }}</mark>
                      } @else {
                        {{ part.text }}
                      }
                    }
                  </span>
                </button>
              </li>
            }
          </ul>
        }
      }
    } @else if (store.transcript.error()) {
      <div class="pad">
        <fn-notice tone="error">
          {{ loadError() }}
          <button action fnButton size="sm" type="button" (click)="store.transcript.reload()">Reintentar</button>
        </fn-notice>
      </div>
    } @else {
      <div class="pad" aria-busy="true" aria-label="Cargando transcripción">
        @for (n of [1, 2, 3, 4]; track n) {
          <fn-skeleton height="38px" />
        }
      </div>
    }
  `,
  styles: `
    :host {
      display: flex;
      flex-direction: column;
      min-height: 0;
      height: 100%;
    }
    .pad {
      display: flex;
      flex-direction: column;
      gap: 10px;
      padding: 14px;
    }
    .search {
      position: relative;
      padding: 12px 14px 4px;
    }
    .glass {
      position: absolute;
      top: 50%;
      left: 26px;
      color: var(--ink-soft);
      transform: translateY(-30%);
      pointer-events: none;
    }
    .field {
      padding-left: 36px;
      padding-right: 36px;
    }
    .clear {
      position: absolute;
      top: 50%;
      right: 18px;
      display: grid;
      width: 28px;
      height: 28px;
      place-items: center;
      background: none;
      border: 0;
      border-radius: 6px;
      color: var(--ink-soft);
      transform: translateY(-30%);
    }
    .count {
      padding: 4px 16px 0;
      color: var(--ink-soft);
      font-size: 13px;
    }
    .list {
      position: relative;
      flex: 1;
      min-height: 0;
      margin: 0;
      padding: 8px 8px 14px;
      overflow-y: auto;
      list-style: none;
    }
    .row {
      display: grid;
      grid-template-columns: 44px 1fr;
      gap: 10px;
      width: 100%;
      padding: 8px 10px;
      background: none;
      border: 0;
      border-radius: 8px;
      text-align: left;
      transition: background var(--fast) var(--ease);
    }
    .row:hover {
      background: #f4f2ee;
    }
    .row.active {
      background: var(--accent-soft);
    }
    .time {
      padding-top: 2px;
      color: var(--ink-soft);
      font-size: 12px;
    }
    .row.active .time {
      color: var(--accent);
      font-weight: 600;
    }
    .text {
      overflow-wrap: anywhere;
    }
    mark {
      padding: 0 2px;
      background: color-mix(in srgb, var(--accent) 25%, white);
      border-radius: 3px;
      color: inherit;
    }
    .empty {
      display: flex;
      flex-direction: column;
      align-items: center;
      gap: 4px;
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
  `,
})
export class Transcript {
  protected readonly store = inject(ReviewStore);
  private readonly list = viewChild<ElementRef<HTMLElement>>("list");

  protected readonly query = signal("");
  protected readonly searching = computed(() => this.query().trim() !== "");
  protected readonly loadError = computed(() => toApiError(this.store.transcript.error()).message);

  protected readonly rows = computed<Row[]>(() => {
    const segments = this.store.segments();
    if (!this.searching()) {
      return segments.map((segment, index) => ({
        index,
        start: segment.start_ms,
        parts: highlight(segment.text, ""),
      }));
    }
    return searchSegments(segments, this.query()).map((hit) => ({
      index: hit.index,
      start: hit.segment.start_ms,
      parts: hit.parts,
    }));
  });

  protected readonly countLabel = computed(() => {
    const total = this.rows().length;
    return total === 1 ? "1 resultado" : `${total} resultados`;
  });

  protected readonly active = computed(() => {
    const rate = this.store.rate();
    if (rate === null) {
      return -1;
    }
    return activeIndex(this.store.segments(), secondsOfFrame(this.store.frame(), rate) * 1000);
  });

  constructor() {
    afterRenderEffect(() => {
      const index = this.active();
      const list = this.list()?.nativeElement;
      const row = list?.querySelector<HTMLElement>(`[data-index="${index}"]`);
      if (list === undefined || row === null || row === undefined) {
        return;
      }
      const top = row.offsetTop;
      const bottom = top + row.offsetHeight;
      if (top < list.scrollTop || bottom > list.scrollTop + list.clientHeight) {
        list.scrollTo({ top: top - list.clientHeight / 2 + row.offsetHeight / 2, behavior: "smooth" });
      }
    });
  }

  protected clock(ms: number): string {
    return formatClock(ms);
  }

  protected jump(index: number): void {
    const segment = this.store.segments()[index];
    if (segment !== undefined) {
      this.store.clearFocus();
      this.store.seekMs(segment.start_ms);
    }
  }
}
