import { Routes } from '@angular/router';

export const routes: Routes = [
  {
    path: '',
    title: 'Proyectos · Framenotes',
    loadComponent: () =>
      import('./features/projects/projects-page').then((m) => m.ProjectsPage),
  },
  {
    path: 'projects/:projectId',
    title: 'Revisión · Framenotes',
    loadComponent: () => import('./features/review/review-page').then((m) => m.ReviewPage),
  },
  {
    path: 'projects/:projectId/v/:version',
    title: 'Revisión · Framenotes',
    loadComponent: () => import('./features/review/review-page').then((m) => m.ReviewPage),
  },
  { path: '**', redirectTo: '' },
];
