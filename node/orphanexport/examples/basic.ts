/**
 * Run with: npx tsx examples/basic.ts   (or node --experimental-strip-types)
 * Demonstrates orphanexport flagging two exports from the "leaky" fixture
 * package that its README never mentions.
 */
import { analyze } from "../src/index.js";
import { join, dirname } from "node:path";
import { fileURLToPath } from "node:url";

const __dirname = dirname(fileURLToPath(import.meta.url));
const entryFile = join(__dirname, "fixtures", "leaky", "index.ts");

const result = analyze({ entryFile });

console.log(`Checked ${result.exportsChecked} export(s) from ${result.entryFile}`);
console.log(`Docs scanned: ${result.readmeSources.join(", ")}`);

if (result.findings.length === 0) {
  console.log("No undocumented exports found.");
} else {
  console.log(`\nUndocumented exports (${result.findings.length}):`);
  for (const finding of result.findings) {
    console.log(`  ${finding.rule} [${finding.kind}] "${finding.name}" — line ${finding.line}`);
  }
}
