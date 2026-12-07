import { describe, expect, it } from "vitest";
import { groupPreferences, validateText } from "@/features/preferences/preferences.model.ts";
import { limits } from "@/lib/limits.gen.ts";
import type { Preference } from "@/lib/types.ts";

describe("validateText", () => {
  it("applies the contract limits at both edges", () => {
    expect(validateText("a".repeat(limits.PreferenceInput.text.minLength - 1))).toMatch(/al menos/);
    expect(validateText("a".repeat(limits.PreferenceInput.text.minLength))).toBeNull();
    expect(validateText("a".repeat(limits.PreferenceInput.text.maxLength))).toBeNull();
    expect(validateText("a".repeat(limits.PreferenceInput.text.maxLength + 1))).toMatch(/hasta/);
    expect(validateText("   ")).toMatch(/al menos/);
  });
});

describe("groupPreferences", () => {
  it("returns every category, empty ones included", () => {
    const groups = groupPreferences([{ id: 1, category: "charts" } as Preference]);
    expect(groups.map((group) => group.items.length)).toEqual([0, 0, 0, 1]);
  });
});
