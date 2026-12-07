import type { Routes } from "@angular/router";
import { editorOnly, guestOnly } from "./core/guards";
import { reviewMatcher } from "./features/review/matcher";

export const routes: Routes = [
  { path: "", pathMatch: "full", redirectTo: "projects" },
  {
    path: "login",
    canActivate: [guestOnly],
    loadComponent: () => import("./features/auth/login").then((m) => m.Login),
  },
  {
    path: "projects",
    pathMatch: "full",
    canActivate: [editorOnly],
    loadComponent: () => import("./features/projects/list").then((m) => m.Projects),
  },
  {
    matcher: reviewMatcher("projects"),
    canActivate: [editorOnly],
    loadComponent: () => import("./features/review/review").then((m) => m.Review),
  },
  {
    matcher: reviewMatcher("r"),
    loadComponent: () => import("./features/review/review").then((m) => m.Review),
  },
  { path: "**", loadComponent: () => import("./features/notfound/notfound").then((m) => m.NotFound) },
];
