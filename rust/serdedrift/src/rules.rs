use crate::model::WireContainer;

#[derive(Debug, Clone, PartialEq, Eq)]
pub struct Finding {
    pub code: &'static str,
    pub container: String,
    pub message: String,
}

/// Compare an old and new [`WireContainer`] of the same name and return
/// deterministic breaking-change findings.
///
/// v0.1 checks (all treated as blockers):
///
/// - SD001: a field/variant present in the old wire shape has no
///   corresponding entry (by any wire name) in the new shape, and the new
///   shape has no field/variant whose alias list covers one of the old
///   wire names — i.e. data serialized by the old version can no longer
///   be deserialized by the new version for that field, and it is not
///   defaultable.
/// - SD002: a field was renamed (its Rust identifier's current wire name
///   changed) without the new field carrying `#[serde(alias = "<old
///   name>")]` — old wire payloads will silently fail to populate that
///   field (or fail deserialization if the field has no default).
/// - SD003: a wire name that used to be accepted (main name or alias) is
///   no longer accepted by anything in the new shape, even though the
///   Rust field itself still exists — i.e. an alias was dropped, so
///   payloads produced by an older client using that historical name
///   will lose the field.
pub fn diff_containers(old: &WireContainer, new: &WireContainer) -> Vec<Finding> {
    let mut findings = Vec::new();
    let container = old.name.clone();

    for old_field in &old.fields {
        if old_field.skipped {
            continue;
        }
        // Find a new field that shares the same Rust identifier (a rename
        // is tracked as same ident, different wire name).
        let same_ident = new.fields.iter().find(|f| f.ident == old_field.ident);

        match same_ident {
            None => {
                // The Rust field itself is gone. Check whether some other
                // new field's alias list still accepts one of the old
                // wire names (a legitimate rename-with-alias to a
                // *different* Rust identifier).
                let covered = new.fields.iter().any(|nf| {
                    !nf.skipped
                        && old_field
                            .wire_names
                            .iter()
                            .any(|w| nf.wire_names.contains(w))
                });
                if !covered {
                    if old_field.has_default {
                        // Removed, but old field had a default — not a
                        // hard break for deserialization, though data is
                        // silently dropped. v0.1 does not flag this.
                        continue;
                    }
                    findings.push(Finding {
                        code: "SD001",
                        container: container.clone(),
                        message: format!(
                            "field '{}' (wire name '{}') was removed and no other field covers that wire name — old serialized data with this field will fail to deserialize",
                            old_field.ident, old_field.wire_names[0]
                        ),
                    });
                }
            }
            Some(new_field) => {
                if new_field.skipped {
                    findings.push(Finding {
                        code: "SD001",
                        container: container.clone(),
                        message: format!(
                            "field '{}' is now skipped during deserialization — old serialized data with this field will silently lose it",
                            old_field.ident
                        ),
                    });
                    continue;
                }
                let old_primary = &old_field.wire_names[0];
                let new_primary = &new_field.wire_names[0];
                if old_primary != new_primary {
                    // The primary wire name changed. Fine only if the new
                    // field's alias list still accepts the old primary
                    // name.
                    if !new_field.wire_names.contains(old_primary) {
                        findings.push(Finding {
                            code: "SD002",
                            container: container.clone(),
                            message: format!(
                                "field '{}' wire name changed from '{}' to '{}' with no '#[serde(alias = \"{}\")]' — old serialized data will fail to populate this field{}",
                                old_field.ident,
                                old_primary,
                                new_primary,
                                old_primary,
                                if new_field.has_default { " (field has a default, so deserialization still succeeds, but the value is silently lost)" } else { "" }
                            ),
                        });
                    }
                } else {
                    // Primary name unchanged; check that no previously
                    // accepted alias was dropped.
                    for old_alias in old_field.wire_names.iter().skip(1) {
                        if !new_field.wire_names.contains(old_alias) {
                            findings.push(Finding {
                                code: "SD003",
                                container: container.clone(),
                                message: format!(
                                    "field '{}' dropped previously accepted wire name '{}' — payloads from older clients using that name will fail to populate this field",
                                    old_field.ident, old_alias
                                ),
                            });
                        }
                    }
                }
            }
        }
    }

    findings
}
