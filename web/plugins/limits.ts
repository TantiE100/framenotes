import { readFileSync, writeFileSync } from "node:fs";
import { parse } from "yaml";

export const limitedSchemas = [
  "SignupInput",
  "LoginInput",
  "UploadInput",
  "MeetingInput",
  "SegmentInput",
  "SpeakerInput",
  "ClipInput",
  "ChatMessage",
  "AskInput",
] as const;

const keywords = ["minimum", "maximum", "minLength", "maxLength", "minItems", "maxItems"] as const;

type Keyword = (typeof keywords)[number];

export type Limits = Record<string, Record<string, Partial<Record<Keyword, number>>>>;

type Property = Record<string, unknown>;

type Contract = {
  paths: Record<string, Record<string, { parameters?: Array<{ name: string; schema?: Property }> }>>;
  components: { schemas: Record<string, { properties?: Record<string, Property> }> };
};

function pick(definition: Property): Partial<Record<Keyword, number>> {
  const found: Partial<Record<Keyword, number>> = {};
  for (const keyword of keywords) {
    const value = definition[keyword];
    if (value === undefined) {
      continue;
    }
    if (typeof value !== "number") {
      throw new Error(`${keyword} is not a number`);
    }
    found[keyword] = value;
  }
  return found;
}

export function limitsOf(contract: Contract, schemas: readonly string[]): Limits {
  const limits: Limits = {};
  for (const name of schemas) {
    const properties = contract.components.schemas[name]?.properties;
    if (properties === undefined) {
      throw new Error(`the contract has no schema ${name} with properties`);
    }
    limits[name] = {};
    for (const [property, definition] of Object.entries(properties)) {
      const found = pick(definition);
      if (Object.keys(found).length > 0) {
        limits[name][property] = found;
      }
    }
  }
  const search = contract.paths["/search"]?.["get"]?.parameters?.find((parameter) => parameter.name === "q");
  if (search?.schema === undefined) {
    throw new Error("the contract has no search parameter q");
  }
  limits["SearchQuery"] = { q: pick(search.schema) };
  return limits;
}

export function limitsModule(limits: Limits): string {
  return `export const limits = ${JSON.stringify(limits, null, 2)} as const;\n`;
}

if (import.meta.main) {
  const [input, output] = process.argv.slice(2);
  if (input === undefined || output === undefined) {
    throw new Error("usage: limits.ts <http.yaml> <limits.gen.ts>");
  }
  const contract = parse(readFileSync(input, "utf8")) as Contract;
  writeFileSync(output, limitsModule(limitsOf(contract, limitedSchemas)));
}
