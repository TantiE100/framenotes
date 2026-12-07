import { describe, expect, it } from "vitest";
import { limitsModule, limitsOf } from "./limits.ts";

const contract = {
  paths: { "/search": { get: { parameters: [{ name: "q", schema: { minLength: 2, maxLength: 100 } }] } } },
  components: {
    schemas: {
      MeetingInput: { properties: { title: { type: "string", minLength: 1, maxLength: 120 } } },
      Plain: { properties: { name: { type: "string" } } },
    },
  },
};

describe("limitsOf", () => {
  it("collects only the numeric keywords of each property", () => {
    const limits = limitsOf(contract, ["MeetingInput", "Plain"]);
    expect(limits["MeetingInput"]).toEqual({ title: { minLength: 1, maxLength: 120 } });
    expect(limits["Plain"]).toEqual({});
  });

  it("takes the search limits from the query parameter", () => {
    expect(limitsOf(contract, ["MeetingInput"])["SearchQuery"]).toEqual({ q: { minLength: 2, maxLength: 100 } });
  });

  it("fails when a schema is missing", () => {
    expect(() => limitsOf(contract, ["Missing"])).toThrow(/Missing/);
  });

  it("writes a typed module", () => {
    expect(limitsModule({ A: { b: { maxLength: 1 } } })).toContain("as const");
  });
});
