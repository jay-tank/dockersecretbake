import { pathToFileURL } from "node:url";
import { resolve } from "node:path";

/**
 * Dynamically imports a module by file path (relative or absolute) and
 * returns its exports as a plain object, regardless of whether it is ESM
 * or CJS-with-interop. Used by the CLI; the library API itself only deals
 * with plain exports objects so it stays loader-agnostic.
 */
export async function loadModule(
  filePath: string,
): Promise<Record<string, unknown>> {
  const absolute = resolve(process.cwd(), filePath);
  const mod: unknown = await import(pathToFileURL(absolute).href);
  return mod as Record<string, unknown>;
}
