use anyhow::{Context, Result};
use clap::{Parser, Subcommand};
use std::fs;
use std::path::PathBuf;
use std::process::ExitCode;

#[derive(Parser)]
#[command(name = "serdedrift", version, about = "Flags serde struct/enum wire-format breaking changes between two versions of Rust source", long_about = None)]
struct Cli {
    #[command(subcommand)]
    command: Command,
}

#[derive(Subcommand)]
enum Command {
    /// Diff two Rust source files for serde wire-compatibility breaks.
    Diff {
        old: PathBuf,
        new: PathBuf,
    },
}

fn main() -> ExitCode {
    let cli = Cli::parse();
    match run(cli) {
        Ok(exit_with_findings) => {
            if exit_with_findings {
                ExitCode::FAILURE
            } else {
                ExitCode::SUCCESS
            }
        }
        Err(e) => {
            eprintln!("error: {e:?}");
            ExitCode::from(2)
        }
    }
}

fn run(cli: Cli) -> Result<bool> {
    match cli.command {
        Command::Diff { old, new } => {
            let old_src = fs::read_to_string(&old)
                .with_context(|| format!("failed to read {}", old.display()))?;
            let new_src = fs::read_to_string(&new)
                .with_context(|| format!("failed to read {}", new.display()))?;
            let findings = serdedrift::diff_sources(&old_src, &new_src)?;
            if findings.is_empty() {
                println!("No breaking changes found.");
                return Ok(false);
            }
            println!("Found {} breaking change(s):\n", findings.len());
            for f in &findings {
                println!("  [{}] ({}) {}", f.code, f.container, f.message);
            }
            Ok(true)
        }
    }
}
