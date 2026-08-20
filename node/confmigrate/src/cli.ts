#!/usr/bin/env node
import { readFileSync } from "node:fs";
import { generateMigrationGuide, parseSchema } from "./index.js";

function usage(): never {
  console.error("Usage: confmigrate <before-schema.json|yaml> <after-schema.json|yaml>");
  process.exit(1);
}

function main(argv: string[]): void {
  const [beforePath, afterPath] = argv;
  if (!beforePath || !afterPath) usage();

  const before = parseSchema(readFileSync(beforePath, "utf8"));
  const after = parseSchema(readFileSync(afterPath, "utf8"));

  const guide = generateMigrationGuide(before, after);
  console.log(guide.markdown);
}

main(process.argv.slice(2));
