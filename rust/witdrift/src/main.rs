use std::path::PathBuf;
use std::process::ExitCode;
use witdrift::report;

fn print_usage() {
    eprintln!("Usage: witdrift diff <old.wit> <new.wit> [--json]");
}

fn main() -> ExitCode {
    let args: Vec<String> = std::env::args().collect();

    if args.len() < 2 || args[1] != "diff" {
        print_usage();
        return ExitCode::from(2);
    }

    let mut json = false;
    let mut positional = Vec::new();
    for arg in &args[2..] {
        if arg == "--json" {
            json = true;
        } else {
            positional.push(arg.clone());
        }
    }

    if positional.len() != 2 {
        print_usage();
        return ExitCode::from(2);
    }

    let old_path = PathBuf::from(&positional[0]);
    let new_path = PathBuf::from(&positional[1]);

    let rep = match witdrift::run(&old_path, &new_path) {
        Ok(rep) => rep,
        Err(err) => {
            eprintln!("error: {err:#}");
            return ExitCode::from(2);
        }
    };

    if json {
        println!("{}", report::render_json(&rep));
    } else {
        print!("{}", report::render_text(&rep));
    }

    if rep.findings.is_empty() {
        ExitCode::SUCCESS
    } else {
        ExitCode::FAILURE
    }
}
