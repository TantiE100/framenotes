import { useQuery } from "@tanstack/react-query";
import { apiPrefix, call, client } from "@/lib/api.ts";
import { ApiError, networkError, parseError } from "@/lib/errors.ts";
import { keys } from "@/lib/keys.ts";
import type { Meeting, Source } from "@/lib/types.ts";

export function useLimits() {
  return useQuery({
    queryKey: keys.limits,
    staleTime: Number.POSITIVE_INFINITY,
    queryFn: () => call(client.GET("/limits")),
  });
}

export type UploadHandle = { promise: Promise<Meeting>; cancel: () => void };

type UploadInput = { file: File; title: string; source: Source; onProgress: (fraction: number) => void };

export function uploadMeeting({ file, title, source, onProgress }: UploadInput): UploadHandle {
  const request = new XMLHttpRequest();
  const promise = new Promise<Meeting>((resolve, reject) => {
    request.open("POST", `${apiPrefix}/meetings`);
    request.withCredentials = true;
    request.responseType = "text";
    request.upload.onprogress = (event) => {
      if (event.lengthComputable) {
        onProgress(event.loaded / event.total);
      }
    };
    request.onload = () => {
      let body: unknown = null;
      try {
        body = JSON.parse(request.responseText);
      } catch {
        body = null;
      }
      if (request.status >= 200 && request.status < 300) {
        onProgress(1);
        resolve(body as Meeting);
        return;
      }
      reject(parseError(request.status, body));
    };
    request.onerror = () => reject(networkError());
    request.onabort = () => reject(new ApiError(0, "network", "Subida cancelada."));
    const form = new FormData();
    form.set("title", title);
    form.set("source", source);
    form.set("file", file, file.name);
    request.send(form);
  });
  return { promise, cancel: () => request.abort() };
}
