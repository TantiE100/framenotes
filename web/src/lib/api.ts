import createClient, { type Middleware } from "openapi-fetch";
import { ApiError, networkError, parseError } from "@/lib/errors.ts";
import type { paths } from "@/lib/schema.gen.ts";

export const apiPrefix = "/api";

type Handler = () => void;

let sessionLost: Handler | undefined;

export function onSessionLost(handler: Handler | undefined): void {
  sessionLost = handler;
}

const sessionGuard: Middleware = {
  async onResponse({ response, request }) {
    if (response.status !== 401 || new URL(request.url).pathname.startsWith(`${apiPrefix}/auth/`)) {
      return undefined;
    }
    const body: unknown = await response
      .clone()
      .json()
      .catch(() => null);
    if (parseError(401, body).is("invalid_session")) {
      sessionLost?.();
    }
    return undefined;
  },
};

export const client = createClient<paths>({
  baseUrl: apiPrefix,
  credentials: "include",
  fetch: async (request) => {
    try {
      return await globalThis.fetch(request);
    } catch {
      throw networkError();
    }
  },
});

client.use(sessionGuard);

type Reply<T> = { data?: T; error?: unknown; response: Response };

export async function call<T>(request: Promise<Reply<T>>): Promise<T> {
  const { data, error, response } = await request;
  if (!response.ok) {
    throw parseError(response.status, error, response.headers);
  }
  return data as T;
}

export function isApiError(error: unknown): error is ApiError {
  return error instanceof ApiError;
}
