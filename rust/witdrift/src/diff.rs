use std::collections::BTreeMap;
use wit_parser::{Function, InterfaceId, Resolve, Type, TypeDefKind};

/// A raw, domain-agnostic difference found between two resolved WIT graphs.
/// `rules.rs` interprets these into WD-coded findings.
#[derive(Debug, Clone, PartialEq, Eq)]
pub enum Change {
    FunctionRemoved {
        interface: String,
        function: String,
    },
    FunctionSignatureChanged {
        interface: String,
        function: String,
        old_signature: String,
        new_signature: String,
    },
    RecordFieldRemoved {
        interface: String,
        record: String,
        field: String,
    },
}

/// Walks every named interface present in both `old` and `new`, comparing
/// functions (by name) and record types (by name, field set). Interfaces or
/// items present only in `new` (additions) are not reported — additions are
/// not breaking changes in v0.1's scope.
pub fn diff(old: &Resolve, new: &Resolve) -> Vec<Change> {
    let mut changes = Vec::new();

    let old_ifaces = named_interfaces(old);
    let new_ifaces = named_interfaces(new);

    for (iface_name, old_iface_id) in &old_ifaces {
        let Some(new_iface_id) = new_ifaces.get(iface_name) else {
            // Whole interface removed: not separately WD-coded in v0.1;
            // its functions/records simply won't be found below, which is
            // fine since there's nothing further to compare against.
            continue;
        };

        let old_iface = &old.interfaces[*old_iface_id];
        let new_iface = &new.interfaces[*new_iface_id];

        diff_functions(old, new, iface_name, old_iface_id, new_iface_id, &mut changes);
        diff_records(old, new, iface_name, old_iface, new_iface, &mut changes);
    }

    changes
}

fn diff_functions(
    old: &Resolve,
    new: &Resolve,
    iface_name: &str,
    old_iface_id: &InterfaceId,
    new_iface_id: &InterfaceId,
    changes: &mut Vec<Change>,
) {
    let old_iface = &old.interfaces[*old_iface_id];
    let new_iface = &new.interfaces[*new_iface_id];

    for (fname, old_func) in old_iface.functions.iter() {
        match new_iface.functions.get(fname) {
            None => changes.push(Change::FunctionRemoved {
                interface: iface_name.to_string(),
                function: fname.clone(),
            }),
            Some(new_func) => {
                let old_sig = signature_str(old, old_func);
                let new_sig = signature_str(new, new_func);
                if old_sig != new_sig {
                    changes.push(Change::FunctionSignatureChanged {
                        interface: iface_name.to_string(),
                        function: fname.clone(),
                        old_signature: old_sig,
                        new_signature: new_sig,
                    });
                }
            }
        }
    }
}

fn diff_records(
    old: &Resolve,
    new: &Resolve,
    iface_name: &str,
    old_iface: &wit_parser::Interface,
    new_iface: &wit_parser::Interface,
    changes: &mut Vec<Change>,
) {
    for (tname, old_tid) in old_iface.types.iter() {
        let old_td = &old.types[*old_tid];
        let TypeDefKind::Record(old_rec) = &old_td.kind else {
            continue;
        };
        let Some(new_tid) = new_iface.types.get(tname) else {
            continue;
        };
        let new_td = &new.types[*new_tid];
        let TypeDefKind::Record(new_rec) = &new_td.kind else {
            continue;
        };

        let new_field_names: std::collections::BTreeSet<&str> =
            new_rec.fields.iter().map(|f| f.name.as_str()).collect();

        for field in &old_rec.fields {
            if !new_field_names.contains(field.name.as_str()) {
                changes.push(Change::RecordFieldRemoved {
                    interface: iface_name.to_string(),
                    record: tname.clone(),
                    field: field.name.clone(),
                });
            }
        }
    }
}

fn named_interfaces(resolve: &Resolve) -> BTreeMap<String, InterfaceId> {
    let mut map = BTreeMap::new();
    for (id, iface) in resolve.interfaces.iter() {
        if let Some(name) = &iface.name {
            map.insert(name.clone(), id);
        }
    }
    map
}

/// Renders a function's parameter list and return type as a canonical
/// string, used to detect count/order/type changes regardless of which
/// `Resolve` graph the function came from (the two graphs have unrelated
/// `TypeId` numbering, so raw `Type` equality can't be used across them).
fn signature_str(resolve: &Resolve, func: &Function) -> String {
    let params: Vec<String> = func
        .params
        .iter()
        .map(|p| format!("{}: {}", p.name, type_str(resolve, &p.ty)))
        .collect();
    let result = func
        .result
        .as_ref()
        .map(|t| type_str(resolve, t))
        .unwrap_or_else(|| "()".to_string());
    format!("({}) -> {}", params.join(", "), result)
}

/// Renders a `Type` as a canonical, comparable string. Named types resolve
/// to their declared name; anonymous/structural types fall back to a
/// best-effort textual description of their shape.
fn type_str(resolve: &Resolve, ty: &Type) -> String {
    match ty {
        Type::Bool => "bool".to_string(),
        Type::U8 => "u8".to_string(),
        Type::U16 => "u16".to_string(),
        Type::U32 => "u32".to_string(),
        Type::U64 => "u64".to_string(),
        Type::S8 => "s8".to_string(),
        Type::S16 => "s16".to_string(),
        Type::S32 => "s32".to_string(),
        Type::S64 => "s64".to_string(),
        Type::F32 => "f32".to_string(),
        Type::F64 => "f64".to_string(),
        Type::Char => "char".to_string(),
        Type::String => "string".to_string(),
        Type::ErrorContext => "error-context".to_string(),
        Type::Id(id) => {
            let td = &resolve.types[*id];
            match &td.name {
                Some(name) => name.clone(),
                None => match &td.kind {
                    TypeDefKind::Option(t) => format!("option<{}>", type_str(resolve, t)),
                    TypeDefKind::List(t) => format!("list<{}>", type_str(resolve, t)),
                    TypeDefKind::Type(t) => type_str(resolve, t),
                    other => format!("{}", other.as_str()),
                },
            }
        }
    }
}
