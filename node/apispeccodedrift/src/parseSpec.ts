import { readFileSync } from "node:fs";
import { extname } from "node:path";
import { parse as parseYaml } from "yaml";
import { normalizePath } from "./normalize.js";
import { HttpMethod, SpecOperation } from "./types.js";

const HTTP_METHODS: HttpMethod[] = ["get", "post", "put", "delete", "patch"];

export class SpecParseError extends Error {}

/**
 * Reads and parses an OpenAPI 3.x spec file (JSON or YAML, detected by
 * extension — `.json` parses as JSON, anything else (`.yaml`/`.yml`, or no
 * extension) is attempted as YAML, which is also valid for JSON content).
 */
export function loadSpecFile(specPath: string): unknown {
  let raw: string;
  try {
    raw = readFileSync(specPath, "utf8");
  } catch (err) {
    throw new SpecParseError(`Could not read spec file "${specPath}": ${(err as Error).message}`);
  }

  const ext = extname(specPath).toLowerCase();
  try {
    if (ext === ".json") {
      return JSON.parse(raw);
    }
    return parseYaml(raw);
  } catch (err) {
    throw new SpecParseError(`Could not parse spec file "${specPath}": ${(err as Error).message}`);
  }
}

/**
 * Extracts every `paths.<path>.<method>` entry from a parsed OpenAPI 3.x
 * document into normalized (method, path) operations.
 */
export function extractSpecOperations(doc: unknown): SpecOperation[] {
  if (typeof doc !== "object" || doc === null) {
    throw new SpecParseError("Spec file does not contain a JSON/YAML object at its root.");
  }

  const paths = (doc as Record<string, unknown>).paths;
  if (typeof paths !== "object" || paths === null) {
    throw new SpecParseError('Spec file has no top-level "paths" object.');
  }

  const operations: SpecOperation[] = [];

  for (const [rawPath, pathItem] of Object.entries(paths as Record<string, unknown>)) {
    if (typeof pathItem !== "object" || pathItem === null) continue;

    for (const method of HTTP_METHODS) {
      if (!(method in (pathItem as Record<string, unknown>))) continue;
      operations.push({
        method,
        rawPath,
        normalizedPath: normalizePath(rawPath),
      });
    }
  }

  return operations;
}

export function loadSpecOperations(specPath: string): SpecOperation[] {
  const doc = loadSpecFile(specPath);
  return extractSpecOperations(doc);
}
