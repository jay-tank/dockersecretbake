//! Minimal implementation of serde's `rename_all` case conversions, applied
//! to a Rust field/variant identifier to compute its implicit wire name.

pub fn apply_rename_all(ident: &str, style: &str) -> String {
    let words = split_words(ident);
    match style {
        "lowercase" => words.join("").to_lowercase(),
        "UPPERCASE" => words.join("").to_uppercase(),
        "camelCase" => to_camel(&words),
        "PascalCase" => to_pascal(&words),
        "snake_case" => words
            .iter()
            .map(|w| w.to_lowercase())
            .collect::<Vec<_>>()
            .join("_"),
        "SCREAMING_SNAKE_CASE" => words
            .iter()
            .map(|w| w.to_uppercase())
            .collect::<Vec<_>>()
            .join("_"),
        "kebab-case" => words
            .iter()
            .map(|w| w.to_lowercase())
            .collect::<Vec<_>>()
            .join("-"),
        "SCREAMING-KEBAB-CASE" => words
            .iter()
            .map(|w| w.to_uppercase())
            .collect::<Vec<_>>()
            .join("-"),
        // Unknown/unsupported style: fall back to the identifier as-is
        // rather than guessing wrong.
        _ => ident.to_string(),
    }
}

fn split_words(ident: &str) -> Vec<String> {
    // Split a Rust identifier (snake_case or PascalCase/camelCase) into
    // lowercase words.
    let mut words = Vec::new();
    let mut current = String::new();
    let mut prev_lower = false;
    for c in ident.chars() {
        if c == '_' || c == '-' {
            if !current.is_empty() {
                words.push(current.to_lowercase());
                current.clear();
            }
            prev_lower = false;
            continue;
        }
        if c.is_uppercase() && prev_lower {
            if !current.is_empty() {
                words.push(current.to_lowercase());
                current.clear();
            }
        }
        current.push(c);
        prev_lower = c.is_lowercase() || c.is_numeric();
    }
    if !current.is_empty() {
        words.push(current.to_lowercase());
    }
    words
}

fn to_camel(words: &[String]) -> String {
    let mut out = String::new();
    for (i, w) in words.iter().enumerate() {
        if i == 0 {
            out.push_str(w);
        } else {
            out.push_str(&capitalize(w));
        }
    }
    out
}

fn to_pascal(words: &[String]) -> String {
    words.iter().map(|w| capitalize(w)).collect()
}

fn capitalize(w: &str) -> String {
    let mut chars = w.chars();
    match chars.next() {
        Some(first) => first.to_uppercase().collect::<String>() + chars.as_str(),
        None => String::new(),
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn camel_case() {
        assert_eq!(apply_rename_all("user_id", "camelCase"), "userId");
    }

    #[test]
    fn kebab_case() {
        assert_eq!(apply_rename_all("user_id", "kebab-case"), "user-id");
    }

    #[test]
    fn screaming_snake() {
        assert_eq!(
            apply_rename_all("user_id", "SCREAMING_SNAKE_CASE"),
            "USER_ID"
        );
    }
}
