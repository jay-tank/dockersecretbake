pub mod model;
pub mod parse;
pub mod rename;
pub mod rules;

use anyhow::Result;
use rules::Finding;

/// Diff every serde-derived struct/enum shared by name between two Rust
/// source files and return all breaking-change findings, sorted for
/// deterministic output.
pub fn diff_sources(old_src: &str, new_src: &str) -> Result<Vec<Finding>> {
    let old_containers = parse::parse_source(old_src)?;
    let new_containers = parse::parse_source(new_src)?;

    let mut findings = Vec::new();
    for old in &old_containers {
        if !old.has_deserialize {
            // Only Deserialize-relevant containers matter for wire
            // compatibility of *incoming* data.
            continue;
        }
        if let Some(new) = new_containers.iter().find(|c| c.name == old.name) {
            findings.extend(rules::diff_containers(old, new));
        }
    }
    findings.sort_by(|a, b| {
        a.container
            .cmp(&b.container)
            .then(a.code.cmp(b.code))
            .then(a.message.cmp(&b.message))
    });
    Ok(findings)
}
