import { analyze } from "../src/index.js";

// Example: run the analyzer programmatically against the bundled fixtures.
const result = analyze({
  specPath: new URL("./fixtures/spec.yaml", import.meta.url).pathname,
  sourceDir: new URL("./fixtures/drift", import.meta.url).pathname,
});

console.log(`Scanned ${result.filesScanned} file(s).`);
console.log(`Spec operations: ${result.specOperations.length}`);
console.log(`Routes found: ${result.routeRegistrations.length}`);
for (const finding of result.findings) {
  console.log(`[${finding.rule}] ${finding.method.toUpperCase()} ${finding.path}`);
}
