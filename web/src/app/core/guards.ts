import { inject } from "@angular/core";
import { type CanActivateFn, Router } from "@angular/router";
import { Session } from "./session";

export const editorOnly: CanActivateFn = async (_route, state) => {
  const session = inject(Session);
  const router = inject(Router);
  const editor = await session.restore();
  if (editor !== null) {
    return true;
  }
  return router.createUrlTree(["/login"], { queryParams: { next: state.url } });
};

export const guestOnly: CanActivateFn = async () => {
  const session = inject(Session);
  const router = inject(Router);
  const editor = await session.restore();
  return editor === null ? true : router.createUrlTree(["/projects"]);
};
