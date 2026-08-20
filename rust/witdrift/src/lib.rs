pub mod diff;
pub mod parse;
pub mod report;
pub mod rules;

use anyhow::Result;
use std::path::Path;

pub use report::Report;

/// Parses `old` and `new`, diffs them, and applies the WD rules. This is
/// the single entry point both the CLI and the integration tests use.
pub fn run(old: &Path, new: &Path) -> Result<Report> {
    report::run_diff(old, new)
}
