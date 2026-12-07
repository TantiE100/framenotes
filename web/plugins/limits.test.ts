import { describe, expect, it } from "vitest";
import { limitsModule, limitsOf } from "./limits.ts";

const contract = {
  paths: { "/presentations": { get: { parameters: [{ $ref: "#/components/parameters/Search" }] } } },
  components: {
    parameters: { Search: { name: "q", schema: { minLength: 1, maxLength: 100 } } },
    schemas: {
      PresentationPatch: { properties: { title: { type: "string", minLength: 1, maxLength: 120 } } },
      Bullets: {
        properties: { items: { type: "array", minItems: 1, maxItems: 6, items: { type: "string", maxLength: 120 } } },
      },
      Plain: { properties: { name: { type: "string" } } },
    },
  },
};

describe("limitsOf", () => {
  it("collects only the numeric keywords of each property", () => {
    const limits = limitsOf(contract, ["PresentationPatch", "Plain"]);
    expect(limits["PresentationPatch"]).toEqual({ title: { minLength: 1, maxLength: 120 } });
    expect(limits["Plain"]).toEqual({});
  });

  it("keeps the limits of the items of a list", () => {
    expect(limitsOf(contract, ["Bullets"])["Bullets"]).toEqual({
      items: { minItems: 1, maxItems: 6, itemMaxLength: 120 },
    });
  });

  it("takes the search limits from the referenced query parameter", () => {
    expect(limitsOf(contract, ["Plain"])["SearchQuery"]).toEqual({ q: { minLength: 1, maxLength: 100 } });
  });

  it("fails when a schema is missing", () => {
    expect(() => limitsOf(contract, ["Missing"])).toThrow(/Missing/);
  });

  it("fails when the search parameter is missing", () => {
    expect(() => limitsOf({ ...contract, paths: {} }, ["Plain"])).toThrow(/search parameter/);
  });

  it("writes a typed module", () => {
    expect(limitsModule({ A: { b: { maxLength: 1 } } })).toContain("as const");
  });
});
