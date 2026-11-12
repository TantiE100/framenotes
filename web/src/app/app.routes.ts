import { Routes } from '@angular/router';
import { MESSAGES } from './messages';

export const routes: Routes = [
  {
    path: '',
    title: MESSAGES.routes.projects,
    loadComponent: () => import('./features/projects/projects-page').then((m) => m.ProjectsPage),
  },
  {
    path: 'projects/:projectId',
    title: MESSAGES.routes.review,
    loadComponent: () => import('./features/review/review-page').then((m) => m.ReviewPage),
  },
  {
    path: 'projects/:projectId/v/:version',
    title: MESSAGES.routes.review,
    loadComponent: () => import('./features/review/review-page').then((m) => m.ReviewPage),
  },
  { path: '**', redirectTo: '' },
];
