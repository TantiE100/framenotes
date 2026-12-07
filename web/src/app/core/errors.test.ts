import { HttpErrorResponse, HttpHeaders } from "@angular/common/http";
import { describe, expect, it } from "vitest";
import { ApiError, fromBody, isErrorBody, NETWORK_MESSAGE, toApiError, UNEXPECTED_MESSAGE } from "./errors";

describe("isErrorBody", () => {
  it("accepts the shape of the contract", () => {
    expect(isErrorBody({ error: "Falta el nombre.", code: "invalid_data", field: "name" })).toBe(true);
  });

  it("rejects anything else", () => {
    expect(isErrorBody(null)).toBe(false);
    expect(isErrorBody("text")).toBe(false);
    expect(isErrorBody({ error: "x" })).toBe(false);
    expect(isErrorBody({ error: 1, code: "invalid_data" })).toBe(false);
  });
});

describe("fromBody", () => {
  it("keeps the message, the code and the field", () => {
    const error = fromBody(400, { error: "Falta el nombre.", code: "invalid_data", field: "name" });
    expect(error.message).toBe("Falta el nombre.");
    expect(error.code).toBe("invalid_data");
    expect(error.field).toBe("name");
    expect(error.status).toBe(400);
  });

  it("falls back to the unexpected message when the body is not an error", () => {
    const error = fromBody(502, "<html>");
    expect(error.code).toBe("unexpected");
    expect(error.message).toBe(UNEXPECTED_MESSAGE);
  });
});

describe("toApiError", () => {
  it("reads the body of an http error", () => {
    const response = new HttpErrorResponse({
      status: 409,
      error: { error: "La ronda ya está cerrada.", code: "round_closed" },
    });
    const error = toApiError(response);
    expect(error).toBeInstanceOf(ApiError);
    expect(error.is("round_closed")).toBe(true);
  });

  it("reads Retry-After", () => {
    const response = new HttpErrorResponse({
      status: 429,
      headers: new HttpHeaders({ "Retry-After": "30" }),
      error: { error: "Demasiados intentos.", code: "rate_limited" },
    });
    expect(toApiError(response).retryAfter).toBe(30);
  });

  it("turns status 0 into a network error", () => {
    const error = toApiError(new HttpErrorResponse({ status: 0 }));
    expect(error.code).toBe("network");
    expect(error.message).toBe(NETWORK_MESSAGE);
  });

  it("unwraps a resource error", () => {
    const wrapped = new Error("resource", {
      cause: new HttpErrorResponse({ status: 404, error: { error: "No existe.", code: "not_found" } }),
    });
    expect(toApiError(wrapped).code).toBe("not_found");
  });

  it("returns an unexpected error for anything unknown", () => {
    expect(toApiError(new Error("boom")).code).toBe("unexpected");
    expect(toApiError(undefined).code).toBe("unexpected");
  });
});
