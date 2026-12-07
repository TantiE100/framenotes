import { describe, expect, it } from "vitest";
import { EMAIL_REQUIRED, PASSWORD_REQUIRED, safeNext, validateLogin } from "./login.model";

describe("validateLogin", () => {
  it("flags each empty field", () => {
    expect(validateLogin({ email: "", password: "" })).toEqual({
      email: EMAIL_REQUIRED,
      password: PASSWORD_REQUIRED,
    });
  });

  it("treats a blank email as empty", () => {
    expect(validateLogin({ email: "   ", password: "x" })).toEqual({ email: EMAIL_REQUIRED });
  });

  it("accepts both filled", () => {
    expect(validateLogin({ email: "a@b.c", password: "x" })).toEqual({});
  });
});

describe("safeNext", () => {
  it("keeps internal routes", () => {
    expect(safeNext("/projects/3/v/2?x=1")).toBe("/projects/3/v/2?x=1");
  });

  it("rejects external and looping targets", () => {
    expect(safeNext(undefined)).toBe("/projects");
    expect(safeNext("https://evil.test")).toBe("/projects");
    expect(safeNext("//evil.test")).toBe("/projects");
    expect(safeNext("/login")).toBe("/projects");
  });
});
