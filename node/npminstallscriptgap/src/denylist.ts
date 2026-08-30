import { readFileSync } from "node:fs";

/**
 * Loads a deny-list file: one package name per line. Blank lines and lines
 * starting with "#" (comments) are ignored. Names are matched exactly
 * against the package name field, including scope (e.g. "@org/pkg").
 *
 * npminstallscriptgap does not ship a built-in deny list of "known bad"
 * packages — such a list goes stale the moment a new supply-chain attack
 * lands, and pretending otherwise would give false confidence. This is
 * strictly an opt-in mechanism for a project or org to encode its own
 * "never allow an install script from this package" policy.
 */
export function loadDenyList(filePath: string): string[] {
  const raw = readFileSync(filePath, "utf8");
  return raw
    .split(/\r?\n/)
    .map((line) => line.trim())
    .filter((line) => line.length > 0 && !line.startsWith("#"));
}
