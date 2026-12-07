import { UrlSegment } from "@angular/router";
import { describe, expect, it } from "vitest";
import { reviewMatcher } from "./matcher";

const segments = (...paths: string[]) => paths.map((path) => new UrlSegment(path, {}));

describe("reviewMatcher", () => {
  const editor = reviewMatcher("projects");
  const review = reviewMatcher("r");

  it("matches the project without a version", () => {
    const result = editor(segments("projects", "3"));
    expect(result?.posParams?.["id"]?.path).toBe("3");
    expect(result?.posParams?.["number"]).toBeUndefined();
  });

  it("matches a version", () => {
    const result = editor(segments("projects", "3", "v", "2"));
    expect(result?.posParams?.["number"]?.path).toBe("2");
    const client = review(segments("r", "tok", "v", "1"));
    expect(client?.posParams?.["token"]?.path).toBe("tok");
  });

  it("does not match the list, other prefixes or malformed paths", () => {
    expect(editor(segments("projects"))).toBeNull();
    expect(editor(segments("r", "3"))).toBeNull();
    expect(editor(segments("projects", "abc"))).toBeNull();
    expect(editor(segments("projects", "0"))).toBeNull();
    expect(editor(segments("projects", "3", "v", "x"))).toBeNull();
    expect(editor(segments("projects", "3", "v", "0"))).toBeNull();
    expect(editor(segments("projects", "3", "x", "2"))).toBeNull();
    expect(editor(segments("projects", "3", "v"))).toBeNull();
  });
});
