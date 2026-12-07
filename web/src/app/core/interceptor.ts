import { HttpErrorResponse, type HttpInterceptorFn } from "@angular/common/http";
import { inject } from "@angular/core";
import { Router } from "@angular/router";
import { tap } from "rxjs";
import { isErrorBody } from "./errors";
import { Session } from "./session";

const LOGIN_URL = "/api/auth/login";

export const expiry: HttpInterceptorFn = (request, next) => {
  const session = inject(Session);
  const router = inject(Router);
  return next(request).pipe(
    tap({
      error: (error: unknown) => {
        if (
          error instanceof HttpErrorResponse &&
          error.status === 401 &&
          isErrorBody(error.error) &&
          error.error.code === "invalid_session" &&
          request.url !== LOGIN_URL &&
          session.editor() !== null
        ) {
          session.clear();
          void router.navigate(["/login"], { queryParams: { next: router.url } });
        }
      },
    }),
  );
};
