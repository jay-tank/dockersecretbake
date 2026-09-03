/**
 * Run with: npx tsx examples/basic.ts   (or node --experimental-strip-types)
 * Demonstrates middlewareordergap catching a route registered before
 * helmet() is applied, in the same file.
 */
import { analyzeFiles } from "../src/index.js";

const results = analyzeFiles({
  patterns: ["examples/fixtures/mo001-route-before-helmet.ts"],
});

for (const result of results) {
  console.log(`${result.file}`);
  for (const finding of result.findings) {
    console.log(`  ${finding.line}:${finding.column}  ${finding.rule}  ${finding.message}`);
  }
}
