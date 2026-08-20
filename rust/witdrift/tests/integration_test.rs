use std::path::Path;

fn fixture(name: &str) -> std::path::PathBuf {
    Path::new(env!("CARGO_MANIFEST_DIR")).join("testdata").join(name)
}

#[test]
fn clean_pair_has_no_findings() {
    let report = witdrift::run(&fixture("clean_old.wit"), &fixture("clean_new.wit")).unwrap();
    assert!(report.findings.is_empty(), "{:?}", report.findings);
}

#[test]
fn wd001_detects_removed_function() {
    let report = witdrift::run(&fixture("wd001_old.wit"), &fixture("wd001_new.wit")).unwrap();
    assert_eq!(report.findings.len(), 1);
    assert_eq!(report.findings[0].code, "WD001");
}

#[test]
fn wd002_detects_changed_signature() {
    let report = witdrift::run(&fixture("wd002_old.wit"), &fixture("wd002_new.wit")).unwrap();
    assert_eq!(report.findings.len(), 1);
    assert_eq!(report.findings[0].code, "WD002");
}

#[test]
fn wd003_detects_removed_field() {
    let report = witdrift::run(&fixture("wd003_old.wit"), &fixture("wd003_new.wit")).unwrap();
    assert_eq!(report.findings.len(), 1);
    assert_eq!(report.findings[0].code, "WD003");
}

#[test]
fn combined_detects_all_three() {
    let report =
        witdrift::run(&fixture("combined_old.wit"), &fixture("combined_new.wit")).unwrap();
    let mut codes: Vec<&str> = report.findings.iter().map(|f| f.code).collect();
    codes.sort();
    assert_eq!(codes, vec!["WD001", "WD002", "WD003"]);
}
