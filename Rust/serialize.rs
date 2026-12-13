use crate::ast::*;

pub fn serialize(doc: &Document) -> String {
    let mut out = String::new();
    emit_entries(&mut out, &doc.entries, 0);
    if !out.ends_with('\n') { out.push('\n'); }
    out
}

fn emit_entries(out: &mut String, entries: &[Entry], indent: usize) {
    let pad = "  ".repeat(indent);
    let max_key_len = entries.iter()
        .filter(|e| !e.key.is_empty())
        .map(|e| e.key.len())
        .max()
        .unwrap_or(0);

    for e in entries {
        if let Some(Node::Include(path)) = &e.value {
            out.push_str(&format!("{}@include \"{}\"\n", pad, path));
            continue;
        }

        if let Some(Node::Object(obj_entries)) = &e.value {
            out.push_str(&format!("{}{} {{\n", pad, e.key));
            emit_entries(out, obj_entries, indent + 1);
            out.push_str(&format!("{}}}\n", pad));
        } else if let Some(val) = &e.value {
            let val_str = emit_value(val, indent);
            out.push_str(&format!("{}{:width$} : {}\n", pad, e.key, val_str, width = max_key_len));
        }
    }
}

fn emit_value(node: &Node, indent: usize) -> String {
    match node {
        Node::String(s) => {
            if s.is_empty() || s.contains(' ') || s.contains('>') || s.contains('<') {
                format!("\"{}\"", s)
            } else {
                s.clone()
            }
        }
        Node::Int(i) => i.to_string(),
        Node::Float(f) => f.to_string(),
        Node::Bool(b) => b.to_string(),
        Node::Null => "null".to_string(),
        Node::Reference(r) => format!("*{}", r),
        Node::Include(p) => format!("@include \"{}\"", p),
        Node::Anchor(name, val) => format!("&{} {}", name, emit_value(val, indent)),
        Node::Array(items) => {
            let items_str: Vec<String> = items.iter().map(|x| emit_value(x, indent)).collect();
            format!("[{}]", items_str.join(", "))
        }
        Node::Object(entries) => {
            let items_str: Vec<String> = entries.iter().map(|e| {
                let val = e.value.as_ref().map(|v| emit_value(v, indent)).unwrap_or("null".into());
                format!("{}: {}", e.key, val)
            }).collect();
            format!("{{{}}}", items_str.join(", "))
        }
    }
}