// Run with: node examples/programmatic-usage.mjs
// (after `npm run build`, from the package root)
import { readFileSync } from "node:fs";
import { checkDocs } from "../dist/index.js";

const docs = readFileSync(new URL("./README.md", import.meta.url), "utf8");
const pkg = JSON.parse(readFileSync(new URL("./package.json", import.meta.url), "utf8"));

const violations = checkDocs(docs, pkg);

console.log(violations);
