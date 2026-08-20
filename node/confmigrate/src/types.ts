/**
 * A minimal, flat description of a config's shape — not a full JSON Schema,
 * but the subset of it (and of an equivalent flat JSON/YAML shape) that
 * confmigrate needs to reason about: field names, types, required-ness,
 * and defaults.
 */
export interface FieldSchema {
  /** JSON Schema-ish primitive type name, e.g. "string", "number", "boolean", "object", "array". */
  type: string;
  /** Whether the field must be present. */
  required?: boolean;
  /** Default value applied when the field is absent. */
  default?: unknown;
  /** Optional human description, carried through for context only. */
  description?: string;
}

/** A flat map of field name -> field schema. Top-level only (v0.1 scope). */
export type ConfigSchema = Record<string, FieldSchema>;

export type ChangeKind =
  | "field-removed"
  | "field-added"
  | "type-changed"
  | "required-changed"
  | "default-changed";

export interface FieldChange {
  kind: ChangeKind;
  field: string;
  before?: FieldSchema;
  after?: FieldSchema;
  /** True when applying the new schema as-is to an old config would break it. */
  breaking: boolean;
}

export interface MigrationGuide {
  changes: FieldChange[];
  /** One prose paragraph per change, in the same order as `changes`. */
  notes: string[];
  /** Short overview paragraph summarizing the migration. */
  summary: string;
  /** Full guide: summary + notes, joined as markdown-ish prose. */
  markdown: string;
}
