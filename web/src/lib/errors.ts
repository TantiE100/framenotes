import type { components } from "@/lib/schema.gen.ts";

export type ErrorCode = components["schemas"]["Error"]["code"] | "unexpected_response" | "network";

export class ApiError extends Error {
  readonly status: number;
  readonly code: ErrorCode;
  readonly field: string | undefined;
  readonly retryAfter: number | undefined;

  constructor(status: number, code: ErrorCode, message: string, field?: string, retryAfter?: number) {
    super(message);
    this.name = "ApiError";
    this.status = status;
    this.code = code;
    this.field = field;
    this.retryAfter = retryAfter;
  }

  is(...codes: ErrorCode[]): boolean {
    return codes.includes(this.code);
  }
}

export const networkMessage = "No hay conexión con el servidor. Revisa tu red e intenta de nuevo.";
export const unexpectedMessage = "La respuesta del servidor no tiene el formato esperado.";

export function networkError(): ApiError {
  return new ApiError(0, "network", networkMessage);
}

export function parseError(status: number, body: unknown, headers?: Headers): ApiError {
  const retry = Number(headers?.get("Retry-After"));
  const retryAfter = Number.isFinite(retry) && retry > 0 ? retry : undefined;
  if (typeof body === "object" && body !== null && "error" in body && "code" in body) {
    const { error, code, field } = body as { error: unknown; code: unknown; field?: unknown };
    if (typeof error === "string" && typeof code === "string") {
      return new ApiError(status, code as ErrorCode, error, typeof field === "string" ? field : undefined, retryAfter);
    }
  }
  return new ApiError(status, "unexpected_response", unexpectedMessage, undefined, retryAfter);
}

export function messageOf(error: unknown): string {
  return error instanceof Error ? error.message : unexpectedMessage;
}

export function isNotFound(error: unknown): boolean {
  return (
    error instanceof ApiError && error.is("meeting_not_found", "not_found", "share_link_invalid", "clip_not_found")
  );
}
