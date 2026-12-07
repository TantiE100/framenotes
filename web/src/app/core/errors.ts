import { HttpErrorResponse } from "@angular/common/http";
import type { ErrorBody, ErrorCode } from "./contract/types";

export const NETWORK_MESSAGE = "No se pudo conectar con el servidor. Revisa tu conexión e intenta de nuevo.";
export const UNEXPECTED_MESSAGE = "Ocurrió un error inesperado. Intenta de nuevo.";

export type FailureCode = ErrorCode | "network" | "unexpected";

export class ApiError extends Error {
  readonly status: number;
  readonly code: FailureCode;
  readonly field: string | undefined;
  readonly retryAfter: number | undefined;

  constructor(status: number, code: FailureCode, message: string, field?: string, retryAfter?: number) {
    super(message);
    this.name = "ApiError";
    this.status = status;
    this.code = code;
    this.field = field;
    this.retryAfter = retryAfter;
  }

  is(code: FailureCode): boolean {
    return this.code === code;
  }
}

export function isErrorBody(value: unknown): value is ErrorBody {
  if (typeof value !== "object" || value === null) {
    return false;
  }
  const candidate = value as Record<string, unknown>;
  return typeof candidate["error"] === "string" && typeof candidate["code"] === "string";
}

export function fromBody(status: number, body: unknown, retryAfter?: number): ApiError {
  if (isErrorBody(body)) {
    return new ApiError(status, body.code, body.error, body.field, retryAfter);
  }
  return new ApiError(status, "unexpected", UNEXPECTED_MESSAGE);
}

export function toApiError(error: unknown): ApiError {
  if (error instanceof ApiError) {
    return error;
  }
  const failure = error instanceof HttpErrorResponse ? error : unwrap(error);
  if (failure === undefined) {
    return new ApiError(0, "unexpected", UNEXPECTED_MESSAGE);
  }
  if (failure.status === 0) {
    return new ApiError(0, "network", NETWORK_MESSAGE);
  }
  const header = failure.headers?.get("Retry-After");
  return fromBody(failure.status, failure.error, header === null || header === undefined ? undefined : Number(header));
}

function unwrap(error: unknown): HttpErrorResponse | undefined {
  if (error instanceof Error && error.cause instanceof HttpErrorResponse) {
    return error.cause;
  }
  return undefined;
}
