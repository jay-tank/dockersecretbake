// Run: node examples/analyze-single-package.mjs
import { analyzePackage } from "../dist/index.js";
import { fileURLToPath } from "node:url";
import { join, dirname } from "node:path";

const here = dirname(fileURLToPath(import.meta.url));
const fixture = join(here, "..", "test", "fixtures", "hazard-pkg");

const result = analyzePackage({ packageDir: fixture });
console.log(JSON.stringify(result, null, 2));
