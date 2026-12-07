import { httpResource } from "@angular/common/http";
import { ChangeDetectionStrategy, Component, computed, inject, signal } from "@angular/core";
import { Router } from "@angular/router";
import { LucideFilm, LucideLogOut, LucidePlus } from "@lucide/angular";
import type { ProjectSummary } from "../../core/contract/types";
import { toApiError } from "../../core/errors";
import { poll } from "../../core/polling";
import { Session } from "../../core/session";
import { Brand } from "../../shared/brand";
import { Button } from "../../shared/button";
import { Modal } from "../../shared/modal";
import { Notice } from "../../shared/notice";
import { Skeleton } from "../../shared/skeleton";
import { Card } from "./card";
import { NewProject } from "./create";

interface ProjectList {
  items: ProjectSummary[];
}

const SKELETONS = [1, 2, 3, 4, 5, 6];

@Component({
  selector: "fn-projects",
  changeDetection: ChangeDetectionStrategy.OnPush,
  imports: [Brand, Button, Card, Notice, Skeleton, LucideFilm, LucideLogOut, LucidePlus],
  template: `
    <header class="top">
      <fn-brand />
      <div class="who">
        <span class="name">{{ session.editor()?.name }}</span>
        <button fnButton variant="ghost" size="sm" type="button" [loading]="leaving()" (click)="logout()">
          <svg lucideLogOut size="16"></svg>
          Cerrar sesión
        </button>
      </div>
    </header>
    <main class="page">
      <div class="title">
        <h1>Proyectos</h1>
        <button fnButton variant="primary" type="button" (click)="create()">
          <svg lucidePlus size="16"></svg>
          Nuevo proyecto
        </button>
      </div>

      @if (items(); as projects) {
        @if (projects.length === 0) {
          <section class="empty fade-in">
            <svg lucideFilm size="32" class="glyph"></svg>
            <h2>Todavía no hay proyectos</h2>
            <p>Crea el primero para subir un video y compartir el link de revisión con tu cliente.</p>
            <button fnButton variant="primary" type="button" (click)="create()">Crear el primer proyecto</button>
          </section>
        } @else {
          <ul class="grid fade-in">
            @for (project of projects; track project.id) {
              <li><fn-card [project]="project" /></li>
            }
          </ul>
        }
      } @else if (resource.error()) {
        <fn-notice tone="error">
          {{ failure() }}
          <button action fnButton size="sm" type="button" (click)="resource.reload()">Reintentar</button>
        </fn-notice>
      } @else {
        <ul class="grid" aria-busy="true" aria-label="Cargando proyectos">
          @for (n of skeletons; track n) {
            <li class="ghost-card">
              <fn-skeleton height="auto" radius="0" class="ghost-cover" />
              <div class="ghost-body">
                <fn-skeleton width="70%" height="18px" />
                <fn-skeleton width="45%" />
                <fn-skeleton width="30%" height="22px" radius="999px" />
              </div>
            </li>
          }
        </ul>
      }
    </main>
  `,
  styles: `
    .top {
      display: flex;
      align-items: center;
      justify-content: space-between;
      padding: 14px 24px;
      background: var(--surface);
      border-bottom: 1px solid var(--border);
    }
    .who {
      display: flex;
      align-items: center;
      gap: 8px;
      color: var(--ink-soft);
      font-size: 14px;
    }
    .page {
      max-width: 1200px;
      margin: 0 auto;
      padding: 32px 24px 64px;
    }
    .title {
      display: flex;
      flex-wrap: wrap;
      align-items: center;
      justify-content: space-between;
      gap: 12px;
      margin-bottom: 24px;
    }
    h1 {
      font-size: 26px;
      letter-spacing: -0.02em;
    }
    .grid {
      display: grid;
      grid-template-columns: repeat(auto-fill, minmax(280px, 1fr));
      gap: 20px;
      margin: 0;
      padding: 0;
      list-style: none;
    }
    .ghost-card {
      overflow: hidden;
      background: var(--surface);
      border: 1px solid var(--border);
      border-radius: var(--radius);
    }
    .ghost-cover {
      aspect-ratio: 16 / 9;
    }
    .ghost-body {
      display: flex;
      flex-direction: column;
      gap: 10px;
      padding: 16px;
    }
    .empty {
      display: flex;
      flex-direction: column;
      align-items: center;
      gap: 10px;
      padding: 64px 24px;
      background: var(--surface);
      border: 1px dashed #d6d2ca;
      border-radius: 14px;
      text-align: center;
    }
    .empty p {
      max-width: 42ch;
      margin-bottom: 8px;
      color: var(--ink-soft);
    }
    .glyph {
      color: var(--accent);
    }
    @media (max-width: 600px) {
      .top {
        padding: 12px 16px;
      }
      .name {
        display: none;
      }
      .page {
        padding: 24px 16px 48px;
      }
    }
  `,
})
export class Projects {
  protected readonly session = inject(Session);
  private readonly router = inject(Router);
  private readonly modal = inject(Modal);

  protected readonly resource = httpResource<ProjectList>(() => "/api/projects");
  protected readonly skeletons = SKELETONS;
  protected readonly leaving = signal(false);

  protected readonly items = computed(() => (this.resource.hasValue() ? this.resource.value().items : null));
  protected readonly failure = computed(() => toApiError(this.resource.error()).message);

  constructor() {
    poll(
      () => this.items()?.some((project) => project.status === "processing") ?? false,
      () => this.resource.reload(),
    );
  }

  protected create(): void {
    this.modal.open(NewProject, { label: "Nuevo proyecto", data: null });
  }

  protected async logout(): Promise<void> {
    this.leaving.set(true);
    try {
      await this.session.logout();
      await this.router.navigate(["/login"]);
    } finally {
      this.leaving.set(false);
    }
  }
}
