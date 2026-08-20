//! Data model for serde-derived struct/enum "wire shapes" extracted from
//! Rust source files.

#[derive(Debug, Clone, PartialEq, Eq)]
pub struct WireField {
    /// The Rust field identifier (or variant identifier for enums).
    pub ident: String,
    /// The name(s) serde will accept/produce on the wire for this field:
    /// the renamed name (if `#[serde(rename = "...")]`), plus any
    /// `#[serde(alias = "...")]` names. The first entry is always the
    /// "current" wire name; later entries are accepted-on-read aliases.
    pub wire_names: Vec<String>,
    /// True if the field is `#[serde(default)]` or `Option<_>` — i.e.
    /// missing-on-read is tolerated.
    pub has_default: bool,
    /// True if the field carries `#[serde(skip)]` or
    /// `#[serde(skip_deserializing)]` (never read from the wire; a
    /// removal here is not user-visible breakage).
    pub skipped: bool,
}

#[derive(Debug, Clone, PartialEq, Eq)]
pub enum ContainerKind {
    Struct,
    Enum,
}

#[derive(Debug, Clone, PartialEq, Eq)]
pub struct WireContainer {
    pub name: String,
    pub kind: ContainerKind,
    /// Container-level `#[serde(rename_all = "...")]`, applied before any
    /// per-field rename/alias when computing an implicit wire name.
    pub rename_all: Option<String>,
    /// Fields (structs) or variants (enums), in source order.
    pub fields: Vec<WireField>,
    /// True if this is a `#[serde(untagged)]` enum — for v0.1 we skip
    /// tagging-specific analysis but still diff variant field sets.
    pub untagged: bool,
    /// True if any of Serialize/Deserialize derive is present (we still
    /// require Deserialize to consider it wire-compatibility-relevant).
    pub has_deserialize: bool,
    pub has_serialize: bool,
}
