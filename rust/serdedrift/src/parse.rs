use crate::model::{ContainerKind, WireContainer, WireField};
use crate::rename::apply_rename_all;
use anyhow::{Context, Result};
use syn::{Attribute, Data, DeriveInput, Fields, Item, Meta};

/// Parse a Rust source file and extract every serde-derived struct/enum as
/// a [`WireContainer`].
pub fn parse_source(src: &str) -> Result<Vec<WireContainer>> {
    let file: syn::File = syn::parse_str(src).context("failed to parse Rust source")?;
    let mut out = Vec::new();
    for item in file.items {
        match item {
            Item::Struct(s) => {
                let input: DeriveInput = DeriveInput {
                    attrs: s.attrs.clone(),
                    vis: s.vis.clone(),
                    ident: s.ident.clone(),
                    generics: s.generics.clone(),
                    data: Data::Struct(syn::DataStruct {
                        struct_token: s.struct_token,
                        fields: s.fields.clone(),
                        semi_token: s.semi_token,
                    }),
                };
                if let Some(c) = parse_struct(&input) {
                    out.push(c);
                }
            }
            Item::Enum(e) => {
                let input: DeriveInput = DeriveInput {
                    attrs: e.attrs.clone(),
                    vis: e.vis.clone(),
                    ident: e.ident.clone(),
                    generics: e.generics.clone(),
                    data: Data::Enum(syn::DataEnum {
                        enum_token: e.enum_token,
                        brace_token: e.brace_token,
                        variants: e.variants.clone(),
                    }),
                };
                if let Some(c) = parse_enum(&input) {
                    out.push(c);
                }
            }
            _ => {}
        }
    }
    Ok(out)
}

fn derives_serde(attrs: &[Attribute]) -> (bool, bool) {
    let mut has_ser = false;
    let mut has_de = false;
    for attr in attrs {
        if !attr.path().is_ident("derive") {
            continue;
        }
        if let Meta::List(list) = &attr.meta {
            let tokens = list.tokens.to_string();
            if tokens.contains("Serialize") {
                has_ser = true;
            }
            if tokens.contains("Deserialize") {
                has_de = true;
            }
        }
    }
    (has_ser, has_de)
}

/// Extract the `#[serde(...)]` container-level attributes we care about:
/// `rename_all` and `untagged`.
fn container_serde_opts(attrs: &[Attribute]) -> (Option<String>, bool) {
    let mut rename_all = None;
    let mut untagged = false;
    for attr in attrs {
        if !attr.path().is_ident("serde") {
            continue;
        }
        let _ = attr.parse_nested_meta(|meta| {
            if meta.path.is_ident("rename_all") {
                let value = meta.value()?;
                let lit: syn::LitStr = value.parse()?;
                rename_all = Some(lit.value());
            } else if meta.path.is_ident("untagged") {
                untagged = true;
            } else if meta.input.peek(syn::token::Eq) {
                // Consume `key = value` pairs we don't care about so
                // parsing doesn't error out.
                let _ = meta.value()?.parse::<proc_macro2::TokenTree>();
            }
            Ok(())
        });
    }
    (rename_all, untagged)
}

/// Extract field/variant-level `#[serde(...)]` attributes: `rename`,
/// `alias` (repeatable), `default`, `skip`, `skip_deserializing`.
struct FieldSerdeOpts {
    rename: Option<String>,
    aliases: Vec<String>,
    has_default: bool,
    skipped: bool,
}

fn field_serde_opts(attrs: &[Attribute]) -> FieldSerdeOpts {
    let mut rename = None;
    let mut aliases = Vec::new();
    let mut has_default = false;
    let mut skipped = false;
    for attr in attrs {
        if !attr.path().is_ident("serde") {
            continue;
        }
        let _ = attr.parse_nested_meta(|meta| {
            if meta.path.is_ident("rename") {
                let value = meta.value()?;
                let lit: syn::LitStr = value.parse()?;
                rename = Some(lit.value());
            } else if meta.path.is_ident("alias") {
                let value = meta.value()?;
                let lit: syn::LitStr = value.parse()?;
                aliases.push(lit.value());
            } else if meta.path.is_ident("default") {
                has_default = true;
                // `default` may optionally carry `= "path"`; consume it.
                if meta.input.peek(syn::token::Eq) {
                    let _ = meta.value()?.parse::<syn::LitStr>();
                }
            } else if meta.path.is_ident("skip") || meta.path.is_ident("skip_deserializing") {
                skipped = true;
            } else if meta.input.peek(syn::token::Eq) {
                let _ = meta.value()?.parse::<proc_macro2::TokenTree>();
            }
            Ok(())
        });
    }
    FieldSerdeOpts {
        rename,
        aliases,
        has_default,
        skipped,
    }
}

fn is_option_type(ty: &syn::Type) -> bool {
    if let syn::Type::Path(p) = ty {
        if let Some(seg) = p.path.segments.last() {
            return seg.ident == "Option";
        }
    }
    false
}

fn parse_struct(input: &DeriveInput) -> Option<WireContainer> {
    let (has_ser, has_de) = derives_serde(&input.attrs);
    if !has_ser && !has_de {
        return None;
    }
    let (rename_all, untagged) = container_serde_opts(&input.attrs);
    let fields = match &input.data {
        Data::Struct(s) => &s.fields,
        _ => return None,
    };
    let named = match fields {
        Fields::Named(n) => &n.named,
        // Tuple/unit structs have no named wire fields to track in v0.1.
        _ => {
            return Some(WireContainer {
                name: input.ident.to_string(),
                kind: ContainerKind::Struct,
                rename_all,
                fields: Vec::new(),
                untagged,
                has_deserialize: has_de,
                has_serialize: has_ser,
            })
        }
    };
    let mut wire_fields = Vec::new();
    for f in named {
        let ident = f.ident.as_ref().unwrap().to_string();
        let opts = field_serde_opts(&f.attrs);
        let implicit = rename_all
            .as_deref()
            .map(|style| apply_rename_all(&ident, style))
            .unwrap_or_else(|| ident.clone());
        let current_wire_name = opts.rename.clone().unwrap_or(implicit);
        let mut wire_names = vec![current_wire_name];
        wire_names.extend(opts.aliases);
        wire_fields.push(WireField {
            ident,
            wire_names,
            has_default: opts.has_default || is_option_type(&f.ty),
            skipped: opts.skipped,
        });
    }
    Some(WireContainer {
        name: input.ident.to_string(),
        kind: ContainerKind::Struct,
        rename_all,
        fields: wire_fields,
        untagged,
        has_deserialize: has_de,
        has_serialize: has_ser,
    })
}

fn parse_enum(input: &DeriveInput) -> Option<WireContainer> {
    let (has_ser, has_de) = derives_serde(&input.attrs);
    if !has_ser && !has_de {
        return None;
    }
    let (rename_all, untagged) = container_serde_opts(&input.attrs);
    let variants = match &input.data {
        Data::Enum(e) => &e.variants,
        _ => return None,
    };
    let mut wire_fields = Vec::new();
    for v in variants {
        let ident = v.ident.to_string();
        let opts = field_serde_opts(&v.attrs);
        let implicit = rename_all
            .as_deref()
            .map(|style| apply_rename_all(&ident, style))
            .unwrap_or_else(|| ident.clone());
        let current_wire_name = opts.rename.clone().unwrap_or(implicit);
        let mut wire_names = vec![current_wire_name];
        wire_names.extend(opts.aliases);
        wire_fields.push(WireField {
            ident,
            wire_names,
            has_default: opts.has_default,
            skipped: opts.skipped,
        });
    }
    Some(WireContainer {
        name: input.ident.to_string(),
        kind: ContainerKind::Enum,
        rename_all,
        fields: wire_fields,
        untagged,
        has_deserialize: has_de,
        has_serialize: has_ser,
    })
}
