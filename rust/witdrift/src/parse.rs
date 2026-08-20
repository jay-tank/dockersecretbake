use anyhow::{Context, Result};
use std::path::Path;
use wit_parser::Resolve;

/// Parses a single self-contained `.wit` file into a `wit-parser` `Resolve`
/// graph. This does not resolve cross-package `use` dependencies beyond what
/// `wit-parser` can infer from the single file itself — witdrift v0.1
/// targets single-file interface definitions.
pub fn parse_wit(path: &Path) -> Result<Resolve> {
    let contents = std::fs::read_to_string(path)
        .with_context(|| format!("failed to read '{}'", path.display()))?;
    let mut resolve = Resolve::default();
    resolve
        .push_str(path, &contents)
        .with_context(|| format!("failed to parse WIT in '{}'", path.display()))?;
    Ok(resolve)
}
