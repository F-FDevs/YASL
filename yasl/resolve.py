import os
from .ast import *
from .parser import Parser
from .errors import YASLParseError

def resolve(doc: Document, base_dir: str = ".") -> Document:
    doc = _expand_includes(doc, base_dir, seen=set())
    anchors = {}
    _collect_anchors(doc.entries, anchors)
    doc = _replace_refs_doc(doc, anchors)
    doc = _expand_env_doc(doc)
    return doc

def _expand_includes(doc, base_dir, seen):
    real = os.path.realpath(base_dir)
    if real in seen:
        raise YASLParseError(0, 0, f"include cycle detected in: {base_dir}")
    new_seen = seen | {real} if seen else {real}

    out = []
    for e in doc.entries:
        if isinstance(e.value, IncludeNode):
            path = os.path.join(base_dir, e.value.path)
            if not os.path.exists(path):
                raise YASLParseError(e.line, e.col, f"include not found: {path}")
            with open(path, encoding="utf-8") as f:
                src = f.read()
            sub = Parser(src).parse_document()
            sub = _expand_includes(sub, os.path.dirname(path) or ".", new_seen)
            out.extend(sub.entries)
        else:
            if isinstance(e.value, ObjectNode):
                sub_doc = Document(entries=e.value.entries)
                e.value.entries = _expand_includes(sub_doc, base_dir, set()).entries
            elif isinstance(e.value, ArrayNode):
                _expand_includes_in_array(e.value, base_dir)
            out.append(e)
    return Document(entries=out)

def _expand_includes_in_array(arr, base_dir):
    for item in arr.items:
        if isinstance(item, ObjectNode):
            sub_doc = Document(entries=item.entries)
            item.entries = _expand_includes(sub_doc, base_dir, set()).entries
        elif isinstance(item, ArrayNode):
            _expand_includes_in_array(item, base_dir)

def _collect_anchors(entries, anchors):
    for e in entries:
        if isinstance(e.value, AnchorNode):
            if e.value.name in anchors:
                raise YASLParseError(e.line, e.col, f"duplicate anchor &{e.value.name}")
            anchors[e.value.name] = e.value
        elif isinstance(e.value, ObjectNode):
            _collect_anchors(e.value.entries, anchors)
        elif isinstance(e.value, ArrayNode):
            _collect_anchors_in_array(e.value, anchors)

def _collect_anchors_in_array(arr, anchors):
    for item in arr.items:
        if isinstance(item, AnchorNode):
            if item.name in anchors:
                raise YASLParseError(item.line, item.col, f"duplicate anchor &{item.name}")
            anchors[item.name] = item
        elif isinstance(item, ObjectNode):
            _collect_anchors(item.entries, anchors)
        elif isinstance(item, ArrayNode):
            _collect_anchors_in_array(item, anchors)

def _replace_refs_doc(doc, anchors):
    for e in doc.entries:
        e.value = _replace_refs(e.value, anchors, e.line, e.col)
    return doc

def _replace_refs(v, anchors, line, col):
    if isinstance(v, RefNode):
        if v.name not in anchors:
            raise YASLParseError(line, col, f"undefined anchor *{v.name}")
        # Deep copy the inner value of the anchor, NOT the anchor node itself!
        target = anchors[v.name]
        inner_val = target.value if isinstance(target, AnchorNode) else target
        return _deep_copy_node(inner_val)
    if isinstance(v, AnchorNode):
        v.value = _replace_refs(v.value, anchors, line, col)
        return v
    if isinstance(v, ObjectNode):
        v.entries = [
            Entry(key=e.key, key_style=e.key_style, value=_replace_refs(e.value, anchors, e.line, e.col), comment=e.comment, line=e.line, col=e.col)
            for e in v.entries
        ]
        return v
    if isinstance(v, ArrayNode):
        v.items = [_replace_refs(x, anchors, line, col) for x in v.items]
        return v
    return v

def _deep_copy_node(n):
    if isinstance(n, ObjectNode):
        return ObjectNode(entries=[Entry(key=e.key, key_style=e.key_style, value=_deep_copy_node(e.value), comment=e.comment, line=e.line, col=e.col) for e in n.entries], line=n.line, col=n.col)
    if isinstance(n, ArrayNode):
        return ArrayNode(items=[_deep_copy_node(x) for x in n.items], line=n.line, col=n.col)
    return n

def _expand_env_doc(doc):
    for e in doc.entries:
        e.value = _expand_env(e.value)
    return doc

def _expand_env(v):
    if isinstance(v, StringNode):
        if v.style == "`":
            return v
        v.value = _expand_env_str(v.value)
        return v
    if isinstance(v, ObjectNode):
        for e in v.entries:
            e.value = _expand_env(e.value)
        return v
    if isinstance(v, ArrayNode):
        v.items = [_expand_env(x) for x in v.items]
        return v
    return v

def _expand_env_str(s):
    out = []
    i = 0
    n = len(s)
    while i < n:
        c = s[i]
        if c == "$" and i + 1 < n and s[i + 1] == "$":
            out.append("$")
            i += 2
        elif c == "$" and i + 1 < n and s[i + 1] == "{":
            end = s.find("}", i + 2)
            if end == -1:
                out.append(s[i:])
                break
            out.append(os.environ.get(s[i + 2:end], ""))
            i = end + 1
        elif c == "$" and i + 1 < n and (s[i + 1].isalnum() or s[i + 1] == "_"):
            j = i + 1
            while j < n and (s[j].isalnum() or s[j] == "_"):
                j += 1
            out.append(os.environ.get(s[i + 1:j], ""))
            i = j
        else:
            out.append(c)
            i += 1
    return "".join(out)
