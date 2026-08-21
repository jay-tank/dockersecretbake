import { existsSync, readFileSync, readdirSync, statSync } from "node:fs";
import { dirname, join, resolve } from "node:path";

/**
 * Walks upward from `startDir` looking for the nearest directory containing
 * a package.json, treating that as the package root. Falls back to
 * `startDir` itself if none is found before reaching the filesystem root.
 */
export function findPackageRoot(startDir: string): string {
  let dir = resolve(startDir);
  while (true) {
    if (existsSync(join(dir, "package.json"))) return dir;
    const parent = dirname(dir);
    if (parent === dir) return resolve(startDir);
    dir = parent;
  }
}

function collectMarkdownFiles(dir: string): string[] {
  const results: string[] = [];
  let entries: string[];
  try {
    entries = readdirSync(dir);
  } catch {
    return results;
  }
  for (const entry of entries) {
    if (entry === "node_modules" || entry === "dist" || entry.startsWith(".")) continue;
    const full = join(dir, entry);
    const stat = statSync(full);
    if (stat.isDirectory()) {
      results.push(...collectMarkdownFiles(full));
    } else if (stat.isFile() && entry.toLowerCase().endsWith(".md")) {
      results.push(full);
    }
  }
  return results;
}

export interface DocSourcesOptions {
  entryFile: string;
  readmePath?: string;
  docsDir?: string;
}

export interface DocSourcesResult {
  /** Combined text of every documentation source read, used for matching. */
  text: string;
  /** File paths that were actually read (existing files only). */
  filesRead: string[];
}

/**
 * Resolves and reads the documentation sources to scan against, per the
 * v0.1 default scope: README.md only, unless --docs-dir is passed, in
 * which case every .md file under that directory (recursively) is also
 * included. README.md defaults to the file in the entry point's nearest
 * package root; --readme overrides that path explicitly.
 */
export function loadDocSources(options: DocSourcesOptions): DocSourcesResult {
  const packageRoot = findPackageRoot(dirname(resolve(options.entryFile)));
  const readmePath = options.readmePath
    ? resolve(options.readmePath)
    : join(packageRoot, "README.md");

  const filesRead: string[] = [];
  const chunks: string[] = [];

  if (existsSync(readmePath) && statSync(readmePath).isFile()) {
    filesRead.push(readmePath);
    chunks.push(readFileSync(readmePath, "utf8"));
  }

  if (options.docsDir) {
    const docsDirPath = resolve(options.docsDir);
    for (const file of collectMarkdownFiles(docsDirPath)) {
      filesRead.push(file);
      chunks.push(readFileSync(file, "utf8"));
    }
  }

  return { text: chunks.join("\n\n"), filesRead };
}
