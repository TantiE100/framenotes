import { readFileSync, writeFileSync } from "node:fs";
import { parse } from "yaml";

export const limitedSchemas = [
  "SignupInput",
  "LoginInput",
  "PresentationInput",
  "PresentationPatch",
  "PreferenceInput",
  "RunInput",
  "TemplateImport",
  "TemplatePatch",
  "TemplateCopyInput",
  "TitleElement",
  "TextElement",
  "BulletsElement",
  "QuoteElement",
  "SetNotesEdit",
  "SetTableEdit",
  "SetChartEdit",
] as const;

const keywords = ["minimum", "maximum", "minLength", "maxLength", "minItems", "maxItems"] as const;

type Keyword = (typeof keywords)[number];

type Found = Partial<Record<Keyword | "itemMinLength" | "itemMaxLength", number>>;

export type Limits = Record<string, Record<string, Found>>;

type Property = Record<string, unknown>;

type Operation = { parameters?: Array<{ name?: string; schema?: Property; $ref?: string }> };

type Contract = {
  paths: Record<string, Record<string, Operation>>;
  components: {
    schemas: Record<string, { properties?: Record<string, Property> }>;
    parameters?: Record<string, { name: string; schema?: Property }>;
  };
};

function pick(definition: Property): Found {
  const found: Found = {};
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
  const items = definition["items"];
  if (typeof items === "object" && items !== null) {
    const inner = pick(items as Property);
    if (inner.minLength !== undefined) {
      found.itemMinLength = inner.minLength;
    }
    if (inner.maxLength !== undefined) {
      found.itemMaxLength = inner.maxLength;
    }
  }
  return found;
}

function searchParameter(contract: Contract): Property | undefined {
  const operation = contract.paths["/presentations"]?.["get"];
  for (const parameter of operation?.parameters ?? []) {
    const resolved =
      parameter.$ref === undefined
        ? parameter
        : contract.components.parameters?.[parameter.$ref.split("/").pop() ?? ""];
    if (resolved?.name === "q") {
      return resolved.schema;
    }
  }
  return undefined;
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
  const search = searchParameter(contract);
  if (search === undefined) {
    throw new Error("the contract has no search parameter q");
  }
  limits["SearchQuery"] = { q: pick(search) };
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
