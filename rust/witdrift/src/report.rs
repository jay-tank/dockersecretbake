use crate::diff::diff;
use crate::parse::parse_wit;
use crate::rules::{apply_rules, Finding};
use anyhow::Result;
use std::path::Path;

pub struct Report {
    pub findings: Vec<Finding>,
}

/// Orchestrates parsing both files, diffing their resolved graphs, and
/// applying the WD rules. Does not render output — see `render_text` /
/// `render_json`.
pub fn run_diff(old_path: &Path, new_path: &Path) -> Result<Report> {
    let old = parse_wit(old_path)?;
    let new = parse_wit(new_path)?;
    let changes = diff(&old, &new);
    let findings = apply_rules(&changes);
    Ok(Report { findings })
}

pub fn render_text(report: &Report) -> String {
    if report.findings.is_empty() {
        return "No breaking changes found.\n".to_string();
    }

    let mut out = format!(
        "Found {} breaking change(s):\n\n",
        report.findings.len()
    );
    for finding in &report.findings {
        out.push_str(&format!(
            "  [{}] ({}) {}\n",
            finding.code, finding.interface, finding.message
        ));
    }
    out
}

pub fn render_json(report: &Report) -> String {
    serde_json::to_string_pretty(&report.findings).unwrap_or_else(|_| "[]".to_string())
}
