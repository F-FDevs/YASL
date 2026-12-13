use crate::ast::*;
use crate::errors::YASLParseError;
use crate::loads;
use std::collections::HashMap;
use std::env;
use std::fs;
use std::path::Path;

pub fn resolve(mut doc: Document, base_dir: &str) -> Result<Document, YASLParseError> {
    doc = expand_includes(&doc, base_dir, &mut Vec::new())?;

    let mut anchors = HashMap::new();
    collect_anchors(&doc.entries, &mut anchors);

    replace_refs_doc(&mut doc, &anchors);
    expand_env_doc(&mut doc);

    Ok(doc)
}

fn expand_includes(doc: &Document, base_dir: &str, seen: &mut Vec<String>) -> Result<Document, YASLParseError> {
    let real = fs::canonicalize(base_dir).unwrap_or_else(|_| Path::new(base_dir).to_path_buf());
    let real_str = real.to_string_lossy().to_string();

    if seen.contains(&real_str) {
        return Err(YASLParseError { line: 0, col: 0, msg: format!("include cycle detected in: {}", base_dir) });
    }
    seen.push(real_str);

    let mut out = Vec::new();

    for e in &doc.entries {
        if let Some(Node::Include(path)) = &e.value {
            let full_path = Path::new(base_dir).join(path);
            let src = fs::read_to_string(&full_path).map_err(|_| YASLParseError {
                line: 0, col: 0, msg: format!("include not found: {}", full_path.display())
            })?;

            let sub_doc = loads(&src).map_err(|mut err| {
                err.msg = format!("in included file: {}", err.msg);
                err
            })?;

            let next_dir = full_path.parent().unwrap_or(Path::new(".")).to_string_lossy().to_string();
            let expanded = expand_includes(&sub_doc, &next_dir, seen)?;
            out.extend(expanded.entries);
        } else {
            let mut new_e = e.clone();
            if let Some(Node::Object(entries)) = &mut new_e.value {
                let sub_doc = Document { entries: entries.clone() };
                let expanded = expand_includes(&sub_doc, base_dir, &mut Vec::new())?;
                *entries = expanded.entries;
            } else if let Some(Node::Array(items)) = &mut new_e.value {
                expand_includes_array(items, base_dir)?;
            }
            out.push(new_e);
        }
    }

    seen.pop();
    Ok(Document { entries: out })
}

fn expand_includes_array(items: &mut Vec<Node>, base_dir: &str) -> Result<(), YASLParseError> {
    for item in items {
        if let Node::Object(entries) = item {
            let sub_doc = Document { entries: entries.clone() };
            let expanded = expand_includes(&sub_doc, base_dir, &mut Vec::new())?;
            *entries = expanded.entries;
        } else if let Node::Array(sub_items) = item {
            expand_includes_array(sub_items, base_dir)?;
        }
    }
    Ok(())
}

fn collect_anchors(entries: &[Entry], anchors: &mut HashMap<String, Node>) {
    for e in entries {
        if let Some(val) = &e.value {
            match val {
                Node::Anchor(name, inner) => {
                    anchors.insert(name.clone(), *inner.clone());
                }
                Node::Object(obj_entries) => collect_anchors(obj_entries, anchors),
                Node::Array(items) => collect_anchors_array(items, anchors),
                _ => {}
            }
        }
    }
}

fn collect_anchors_array(items: &[Node], anchors: &mut HashMap<String, Node>) {
    for item in items {
        match item {
            Node::Anchor(name, inner) => {
                anchors.insert(name.clone(), *inner.clone());
            }
            Node::Object(entries) => collect_anchors(entries, anchors),
            Node::Array(sub_items) => collect_anchors_array(sub_items, anchors),
            _ => {}
        }
    }
}

fn replace_refs_doc(doc: &mut Document, anchors: &HashMap<String, Node>) {
    for e in &mut doc.entries {
        if let Some(val) = &mut e.value {
            *val = replace_refs(val.clone(), anchors);
        }
    }
}

fn replace_refs(node: Node, anchors: &HashMap<String, Node>) -> Node {
    match node {
        Node::Reference(ref name) => { // Fixed E0382 by borrowing here
            if let Some(target) = anchors.get(name) {
                deep_copy_node(target.clone())
            } else {
                node
            }
        }
        Node::Anchor(_, inner) => replace_refs(*inner, anchors),
        Node::Object(mut entries) => {
            for e in &mut entries {
                if let Some(v) = &mut e.value {
                    *v = replace_refs(v.clone(), anchors);
                }
            }
            Node::Object(entries)
        }
        Node::Array(items) => {
            let new_items = items.into_iter().map(|x| replace_refs(x, anchors)).collect();
            Node::Array(new_items)
        }
        _ => node,
    }
}

fn deep_copy_node(node: Node) -> Node {
    node.clone()
}

fn expand_env_doc(doc: &mut Document) {
    for e in &mut doc.entries {
        if let Some(val) = &mut e.value {
            *val = expand_env(val.clone());
        }
    }
}

fn expand_env(node: Node) -> Node {
    match node {
        Node::String(s) => Node::String(expand_env_str(&s)),
        Node::Object(mut entries) => {
            for e in &mut entries {
                if let Some(v) = &mut e.value {
                    *v = expand_env(v.clone());
                }
            }
            Node::Object(entries)
        }
        Node::Array(items) => {
            let new_items = items.into_iter().map(expand_env).collect();
            Node::Array(new_items)
        }
        _ => node,
    }
}

fn expand_env_str(s: &str) -> String {
    let mut out = String::new();
    let chars: Vec<char> = s.chars().collect();
    let mut i = 0;

    while i < chars.len() {
        if chars[i] == '$' && i + 1 < chars.len() && chars[i + 1] == '$' {
            out.push('$');
            i += 2;
        } else if chars[i] == '$' && i + 1 < chars.len() && chars[i + 1] == '{' {
            let mut j = i + 2;
            while j < chars.len() && chars[j] != '}' {
                j += 1;
            }
            if j < chars.len() {
                let var_name: String = chars[i + 2..j].iter().collect();
                out.push_str(&env::var(var_name).unwrap_or_default());
                i = j + 1;
            } else {
                out.push(chars[i]);
                i += 1;
            }
        } else if chars[i] == '$' && i + 1 < chars.len() && (chars[i + 1].is_alphanumeric() || chars[i + 1] == '_') {
            let mut j = i + 1;
            while j < chars.len() && (chars[j].is_alphanumeric() || chars[j] == '_') {
                j += 1;
            }
            let var_name: String = chars[i + 1..j].iter().collect();
            out.push_str(&env::var(var_name).unwrap_or_default());
            i = j;
        } else {
            out.push(chars[i]);
            i += 1;
        }
    }
    out
}