import type { UrlMatchResult, UrlSegment } from "@angular/router";

const POSITIVE_INTEGER = /^[1-9]\d*$/;

export function reviewMatcher(prefix: string): (segments: UrlSegment[]) => UrlMatchResult | null {
  const key = prefix === "projects" ? "id" : "token";
  return (segments) => {
    const [root, identity, marker, number] = segments;
    if (root?.path !== prefix || identity === undefined) {
      return null;
    }
    if (key === "id" && !POSITIVE_INTEGER.test(identity.path)) {
      return null;
    }
    if (segments.length === 2) {
      return { consumed: segments, posParams: { [key]: identity } };
    }
    if (segments.length === 4 && marker?.path === "v" && number !== undefined && POSITIVE_INTEGER.test(number.path)) {
      return { consumed: segments, posParams: { [key]: identity, number } };
    }
    return null;
  };
}
