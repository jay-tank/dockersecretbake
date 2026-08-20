import type { FieldChange } from "./types.js";

function fmtValue(v: unknown): string {
  if (v === undefined) return "undefined";
  return JSON.stringify(v);
}

/** Renders one deterministic, structurally-grounded prose paragraph for a single change. */
export function noteForChange(change: FieldChange): string {
  switch (change.kind) {
    case "field-removed": {
      const flag = change.breaking ? " This field was required, so removing it from your config will not raise an error, but any behavior that depended on it is gone." : "";
      return `Field \`${change.field}\` was removed. Delete it from your config — it is no longer read by the new version.${flag}`;
    }

    case "field-added": {
      if (change.breaking) {
        return `Field \`${change.field}\` was added and is now required, with no default value. You must add \`${change.field}\` (type: ${change.after?.type}) to your config, or the new version will fail validation.`;
      }
      const def = change.after?.default !== undefined
        ? ` It defaults to ${fmtValue(change.after.default)} if you don't set it.`
        : "";
      const requiredness = change.after?.required ? "required, but defaulted" : "optional";
      return `Field \`${change.field}\` was added (type: ${change.after?.type}, ${requiredness}).${def} No action is required unless you want to override it.`;
    }

    case "type-changed": {
      return `Field \`${change.field}\` changed type from \`${change.before?.type}\` to \`${change.after?.type}\`. Update the value in your config to match the new type — a straight copy of the old value will likely fail validation or be silently coerced incorrectly. Field removed/added semantics were not assumed; verify the new expected shape for \`${change.field}\` before migrating its value.`;
    }

    case "required-changed": {
      if (change.after?.required) {
        const defNote = change.after?.default !== undefined
          ? ` It has a default of ${fmtValue(change.after.default)}, so this is non-breaking if you're fine with that default.`
          : " There is no default, so you must supply a value.";
        return `Field \`${change.field}\` changed from optional to required.${defNote}`;
      }
      return `Field \`${change.field}\` changed from required to optional. You may remove it from your config; if omitted, ${
        change.after?.default !== undefined ? `it will default to ${fmtValue(change.after.default)}.` : "no default is defined for it."
      }`;
    }

    case "default-changed": {
      return `The default value of \`${change.field}\` changed from ${fmtValue(change.before?.default)} to ${fmtValue(change.after?.default)}. This only affects you if you were relying on the old default by omitting \`${change.field}\` from your config — set it explicitly if you need the old behavior.`;
    }
  }
}

/** Builds a short summary paragraph covering all changes. */
export function summarize(changes: FieldChange[]): string {
  if (changes.length === 0) {
    return "No structural changes were detected between the two schema versions.";
  }
  const breaking = changes.filter((c) => c.breaking);
  const counts: Record<string, number> = {};
  for (const c of changes) counts[c.kind] = (counts[c.kind] ?? 0) + 1;

  const parts = Object.entries(counts).map(([kind, n]) => `${n} ${kind.replace(/-/g, " ")}${n > 1 ? "s" : ""}`);
  const breakingNote = breaking.length > 0
    ? ` ${breaking.length} of these change${breaking.length > 1 ? "s are" : " is"} breaking and require${breaking.length > 1 ? "" : "s"} action: ${breaking.map((c) => `\`${c.field}\``).join(", ")}.`
    : " None of these changes are breaking.";

  return `This migration involves ${changes.length} change${changes.length > 1 ? "s" : ""}: ${parts.join(", ")}.${breakingNote}`;
}

/** Builds the full markdown migration guide document. */
export function buildMarkdown(summary: string, notes: string[]): string {
  const sections = notes.map((n, i) => `${i + 1}. ${n}`).join("\n\n");
  return `## Migration Guide\n\n${summary}\n\n${sections}`.trimEnd();
}
