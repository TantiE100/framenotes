import { describe, expect, it } from "vitest";
import { appPath, projectPath, type Scope, versionPath } from "./scope";

const editor: Scope = { kind: "editor", id: 7 };
const review: Scope = { kind: "review", token: "a/b c" };

describe("scope paths", () => {
  it("builds the editor root", () => {
    expect(projectPath(editor)).toBe("/api/projects/7");
    expect(versionPath(editor, 2)).toBe("/api/projects/7/versions/2");
  });

  it("builds the review root with the token escaped", () => {
    expect(projectPath(review)).toBe("/api/reviews/a%2Fb%20c");
  });

  it("builds the route of the app", () => {
    expect(appPath(editor)).toEqual(["/projects", "7"]);
    expect(appPath(editor, 3)).toEqual(["/projects", "7", "v", "3"]);
    expect(appPath(review, 1)).toEqual(["/r", "a/b c", "v", "1"]);
  });
});
