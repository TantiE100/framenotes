import { describe, expect, it } from "vitest";
import { loginSchema, nextPath, signupSchema } from "@/features/auth/auth.model.ts";
import { limits } from "@/lib/limits.gen.ts";

describe("signupSchema", () => {
  const valid = { name: "Ana Prueba", email: "ana@example.com", password: "diapositivas-2026" };

  it("accepts the edges of the contract limits", () => {
    expect(
      signupSchema.safeParse({ ...valid, password: "a".repeat(limits.SignupInput.password.minLength) }).success,
    ).toBe(true);
    expect(
      signupSchema.safeParse({ ...valid, password: "a".repeat(limits.SignupInput.password.maxLength) }).success,
    ).toBe(true);
  });

  it("rejects one below the minimum and one above the maximum", () => {
    expect(
      signupSchema.safeParse({ ...valid, password: "a".repeat(limits.SignupInput.password.minLength - 1) }).success,
    ).toBe(false);
    expect(
      signupSchema.safeParse({ ...valid, password: "a".repeat(limits.SignupInput.password.maxLength + 1) }).success,
    ).toBe(false);
    expect(signupSchema.safeParse({ ...valid, name: "x".repeat(limits.SignupInput.name.maxLength + 1) }).success).toBe(
      false,
    );
    expect(signupSchema.safeParse({ ...valid, name: "  " }).success).toBe(false);
  });

  it("counts the password in bytes", () => {
    const accents = "é".repeat(limits.SignupInput.password.maxLength / 2 + 1);
    expect(signupSchema.safeParse({ ...valid, password: accents }).success).toBe(false);
  });
});

describe("loginSchema", () => {
  it("requires both fields", () => {
    expect(loginSchema.safeParse({ email: "", password: "x" }).success).toBe(false);
    expect(loginSchema.safeParse({ email: "a@b.c", password: "" }).success).toBe(false);
    expect(loginSchema.safeParse({ email: "a@b.c", password: "x" }).success).toBe(true);
  });
});

describe("nextPath", () => {
  it("only follows local paths", () => {
    expect(nextPath("?next=%2Fp%2F3")).toBe("/p/3");
    expect(nextPath("?next=https%3A%2F%2Fevil.example")).toBe("/");
    expect(nextPath("?next=%2F%2Fevil.example")).toBe("/");
    expect(nextPath("")).toBe("/");
  });
});
