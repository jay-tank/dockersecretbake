// Run: node examples/scan-project.mjs
// Scans a project's node_modules for the realized dual-package hazard:
// the same package installed at multiple locations with dual require/import
// entry files, meaning require() and import() can resolve to different
// physical copies.
import { scanNodeModules } from "../dist/index.js";

const result = scanNodeModules({ rootDir: process.argv[2] ?? process.cwd() });
console.log(`Scanned ${result.packagesScanned} packages.`);
for (const finding of result.findings) {
  console.log(`- [${finding.severity}] ${finding.kind}: ${finding.message}`);
}
