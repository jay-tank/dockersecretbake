use std::fs;
use std::path::Path;

fn fixture(name: &str) -> String {
    fs::read_to_string(Path::new(env!("CARGO_MANIFEST_DIR")).join("testdata").join(name))
        .unwrap_or_else(|e| panic!("failed to read fixture {name}: {e}"))
}

#[test]
fn sd001_field_removed_with_no_default_is_flagged() {
    let old = fixture("sd001_old.rs");
    let new = fixture("sd001_new.rs");
    let findings = serdedrift::diff_sources(&old, &new).unwrap();
    assert_eq!(findings.len(), 1);
    assert_eq!(findings[0].code, "SD001");
    assert!(findings[0].message.contains("total_cents"));
}

#[test]
fn sd002_rename_without_alias_is_flagged() {
    let old = fixture("sd002_old.rs");
    let new = fixture("sd002_new.rs");
    let findings = serdedrift::diff_sources(&old, &new).unwrap();
    assert_eq!(findings.len(), 1);
    assert_eq!(findings[0].code, "SD002");
    assert!(findings[0].message.contains("emailAddress"));
}

#[test]
fn sd003_dropped_alias_is_flagged() {
    let old = fixture("sd003_old.rs");
    let new = fixture("sd003_new.rs");
    let findings = serdedrift::diff_sources(&old, &new).unwrap();
    assert_eq!(findings.len(), 1);
    assert_eq!(findings[0].code, "SD003");
    assert!(findings[0].message.contains("acct_name"));
}

#[test]
fn clean_diff_has_no_findings() {
    let old = fixture("clean_old.rs");
    let new = fixture("clean_new.rs");
    let findings = serdedrift::diff_sources(&old, &new).unwrap();
    assert!(findings.is_empty(), "expected no findings, got {findings:?}");
}

#[test]
fn rename_with_alias_is_not_flagged() {
    let old = fixture("renamed_ok_old.rs");
    let new = fixture("renamed_ok_new.rs");
    let findings = serdedrift::diff_sources(&old, &new).unwrap();
    assert!(findings.is_empty(), "expected no findings, got {findings:?}");
}
