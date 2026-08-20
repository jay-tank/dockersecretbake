use crate::diff::Change;
use serde::Serialize;

/// A single breaking-change finding, coded WD001-WD003. All v0.1 findings
/// are blockers (see DETAILS.md for rationale).
#[derive(Debug, Clone, Serialize)]
pub struct Finding {
    pub code: &'static str,
    pub interface: String,
    pub message: String,
}

/// Maps each raw `Change` to a `Finding`, attaching the WD-code and a
/// human-readable message. This is where WIT-specific breaking-change
/// framing lives, separate from the mechanical diffing in `diff.rs`.
pub fn apply_rules(changes: &[Change]) -> Vec<Finding> {
    changes
        .iter()
        .map(|change| match change {
            Change::FunctionRemoved {
                interface,
                function,
            } => Finding {
                code: "WD001",
                interface: interface.clone(),
                message: format!(
                    "function '{function}' in interface '{interface}' was removed \
                     — importers calling it will fail to link against the new interface"
                ),
            },
            Change::FunctionSignatureChanged {
                interface,
                function,
                old_signature,
                new_signature,
            } => Finding {
                code: "WD002",
                interface: interface.clone(),
                message: format!(
                    "function '{function}' in interface '{interface}' changed signature \
                     from '{old_signature}' to '{new_signature}' — existing callers and \
                     implementers are no longer binary-compatible"
                ),
            },
            Change::RecordFieldRemoved {
                interface,
                record,
                field,
            } => Finding {
                code: "WD003",
                interface: interface.clone(),
                message: format!(
                    "record '{record}' in interface '{interface}' removed field '{field}' \
                     — code depending on that field will fail to compile or link"
                ),
            },
        })
        .collect()
}
