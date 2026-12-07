import { ChangeDetectionStrategy, Component, computed, input, signal } from "@angular/core";
import { RouterLink } from "@angular/router";
import { LucideFilm } from "@lucide/angular";
import type { ProjectSummary } from "../../core/contract/types";
import { projectStatusOf } from "../../shared/labels.model";
import { Tag } from "../../shared/tag";

@Component({
  selector: "fn-card",
  changeDetection: ChangeDetectionStrategy.OnPush,
  imports: [RouterLink, Tag, LucideFilm],
  template: `
    <a class="card" [routerLink]="['/projects', project().id]">
      <div class="cover">
        @if (poster(); as src) {
          <img [src]="src" [alt]="'Portada de ' + project().name" loading="lazy" (error)="broken.set(true)" />
        } @else {
          <svg lucideFilm size="28" class="placeholder"></svg>
        }
      </div>
      <div class="body">
        <h2 class="name">{{ project().name }}</h2>
        <p class="client">{{ project().client }}</p>
        <div class="meta">
          <fn-tag [tone]="status().tone">{{ status().label }}</fn-tag>
          @if (project().latest; as latest) {
            <span class="version mono">v{{ latest.number }}</span>
          }
        </div>
      </div>
    </a>
  `,
  styles: `
    .card {
      display: block;
      overflow: hidden;
      background: var(--surface);
      border: 1px solid var(--border);
      border-radius: var(--radius);
      box-shadow: var(--shadow-sm);
      color: inherit;
      text-decoration: none;
      transition:
        box-shadow var(--slow) var(--ease),
        transform var(--slow) var(--ease),
        border-color var(--slow) var(--ease);
    }
    .card:hover {
      border-color: #d6d2ca;
      box-shadow: var(--shadow-md);
      transform: translateY(-2px);
    }
    .cover {
      display: grid;
      aspect-ratio: 16 / 9;
      overflow: hidden;
      place-items: center;
      background: var(--stage);
    }
    img {
      width: 100%;
      height: 100%;
      object-fit: contain;
    }
    .placeholder {
      color: #6b6b6b;
    }
    .body {
      display: flex;
      flex-direction: column;
      gap: 4px;
      padding: 14px 16px 16px;
    }
    .name {
      overflow: hidden;
      font-size: 16px;
      text-overflow: ellipsis;
      white-space: nowrap;
    }
    .client {
      overflow: hidden;
      color: var(--ink-soft);
      font-size: 14px;
      text-overflow: ellipsis;
      white-space: nowrap;
    }
    .meta {
      display: flex;
      align-items: center;
      justify-content: space-between;
      margin-top: 10px;
    }
    .version {
      color: var(--ink-soft);
      font-size: 13px;
    }
  `,
})
export class Card {
  readonly project = input.required<ProjectSummary>();
  protected readonly broken = signal(false);

  protected readonly status = computed(() => projectStatusOf(this.project().status));
  protected readonly poster = computed(() => {
    const latest = this.project().latest;
    if (latest === null || latest.status !== "ready" || this.broken()) {
      return null;
    }
    return `/api/projects/${this.project().id}/versions/${latest.number}/poster`;
  });
}
