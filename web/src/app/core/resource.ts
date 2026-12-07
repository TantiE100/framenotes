import type { HttpResourceRef } from "@angular/common/http";

export function loaded<T>(resource: HttpResourceRef<T | undefined>): T | undefined {
  return resource.hasValue() ? resource.value() : undefined;
}
