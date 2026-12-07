import { apiPrefix } from "@/lib/api.ts";
import { networkError, parseError } from "@/lib/errors.ts";
import type { Upload } from "@/lib/types.ts";

export async function uploadFile(file: File): Promise<Upload> {
  const body = new FormData();
  body.append("file", file);
  let response: Response;
  try {
    response = await globalThis.fetch(`${apiPrefix}/uploads`, { method: "POST", body, credentials: "include" });
  } catch {
    throw networkError();
  }
  const data: unknown = await response.json().catch(() => null);
  if (!response.ok) {
    throw parseError(response.status, data, response.headers);
  }
  return data as Upload;
}
