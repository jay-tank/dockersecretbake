import type { ConfigSchema, FieldChange } from "./types.js";

/**
 * Structurally diffs two flat config schemas and returns the deterministic
 * set of field-level changes: removed, added, type-changed, required-changed,
 * default-changed. No semantic inference (e.g. renames) is attempted —
 * a rename shows up as one field-removed plus one field-added.
 */
export function diffSchemas(before: ConfigSchema, after: ConfigSchema): FieldChange[] {
  const changes: FieldChange[] = [];
  const beforeKeys = Object.keys(before);
  const afterKeys = Object.keys(after);

  for (const field of beforeKeys) {
    if (!(field in after)) {
      changes.push({
        kind: "field-removed",
        field,
        before: before[field],
        breaking: before[field].required !== false,
      });
    }
  }

  for (const field of afterKeys) {
    if (!(field in before)) {
      const afterField = after[field];
      const hasDefault = afterField.default !== undefined;
      changes.push({
        kind: "field-added",
        field,
        after: afterField,
        breaking: afterField.required === true && !hasDefault,
      });
    }
  }

  for (const field of beforeKeys) {
    if (!(field in after)) continue;
    const beforeField = before[field];
    const afterField = after[field];

    if (beforeField.type !== afterField.type) {
      changes.push({
        kind: "type-changed",
        field,
        before: beforeField,
        after: afterField,
        breaking: true,
      });
    }

    const beforeRequired = beforeField.required === true;
    const afterRequired = afterField.required === true;
    if (beforeRequired !== afterRequired) {
      changes.push({
        kind: "required-changed",
        field,
        before: beforeField,
        after: afterField,
        breaking: !beforeRequired && afterRequired && afterField.default === undefined,
      });
    }

    if (JSON.stringify(beforeField.default) !== JSON.stringify(afterField.default)) {
      changes.push({
        kind: "default-changed",
        field,
        before: beforeField,
        after: afterField,
        breaking: false,
      });
    }
  }

  return changes;
}
