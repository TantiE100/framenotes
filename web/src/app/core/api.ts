import { HttpClient, type HttpEvent, HttpEventType } from "@angular/common/http";
import { Injectable, inject } from "@angular/core";
import { filter, firstValueFrom, map, type Observable } from "rxjs";
import { fromBody, toApiError } from "./errors";

export interface UploadProgress {
  readonly loaded: number;
  readonly total: number;
}

@Injectable({ providedIn: "root" })
export class Api {
  private readonly http = inject(HttpClient);

  get<T>(url: string): Promise<T> {
    return this.run(this.http.get<T>(url));
  }

  post<T>(url: string, body: unknown = {}): Promise<T> {
    return this.run(this.http.post<T>(url, body));
  }

  put<T>(url: string, body: unknown): Promise<T> {
    return this.run(this.http.put<T>(url, body));
  }

  delete(url: string): Promise<void> {
    return this.run(this.http.delete<void>(url));
  }

  upload<T>(url: string, file: File, onProgress: (progress: UploadProgress) => void): Promise<T> {
    const form = new FormData();
    form.append("file", file, file.name);
    const events: Observable<HttpEvent<T>> = this.http.post<T>(url, form, { observe: "events", reportProgress: true });
    return this.run(
      events.pipe(
        map((event) => {
          if (event.type === HttpEventType.UploadProgress && event.total !== undefined) {
            onProgress({ loaded: event.loaded, total: event.total });
          }
          return event;
        }),
        filter((event): event is Extract<HttpEvent<T>, { type: HttpEventType.Response }> => {
          return event.type === HttpEventType.Response;
        }),
        map((event) => event.body as T),
      ),
    );
  }

  private async run<T>(source: Observable<T>): Promise<T> {
    try {
      return await firstValueFrom(source);
    } catch (error) {
      throw toApiError(error);
    }
  }
}

export async function failureOf(response: Response): Promise<never> {
  const header = response.headers.get("Retry-After");
  let body: unknown;
  try {
    body = await response.json();
  } catch {
    body = undefined;
  }
  throw fromBody(response.status, body, header === null ? undefined : Number(header));
}
