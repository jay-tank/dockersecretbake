import yaml from "js-yaml";
import { diffSchemas } from "./diff.js";
import { buildMarkdown, noteForChange, summarize } from "./prose.js";
import type { ConfigSchema, FieldChange, MigrationGuide } from "./types.js";

export type { ConfigSchema, FieldSchema, FieldChange, ChangeKind, MigrationGuide } from "./types.js";
export { diffSchemas } from "./diff.js";
export { noteForChange, summarize, buildMarkdown } from "./prose.js";

/**
 * Diffs two config schema versions and generates a full human-readable
 * migration guide describing what changed and what a user must do.
 */
export function generateMigrationGuide(before: ConfigSchema, after: ConfigSchema): MigrationGuide {
  const changes: FieldChange[] = diffSchemas(before, after);
  const notes = changes.map(noteForChange);
  const summary = summarize(changes);
  const markdown = buildMarkdown(summary, notes);
  return { changes, notes, summary, markdown };
}

/** Parses a schema from a JSON or YAML string. */
export function parseSchema(text: string): ConfigSchema {
  const parsed = yaml.load(text);
  if (typeof parsed !== "object" || parsed === null || Array.isArray(parsed)) {
    throw new Error("Schema must parse to a flat object of field name -> field definition.");
  }
  return parsed as ConfigSchema;
}
