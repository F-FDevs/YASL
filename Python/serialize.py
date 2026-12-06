from .ast import *

INLINE_THRESHOLD = 60

def serialize(doc: Document) -> str:
    out = []
    if doc.comment:
        out.append(f">> {doc.comment} <<")
    entries_str = _emit_entries(doc.entries, indent=0)
    if entries_str:
        out.append(entries_str)
    return "\n".join(filter(None, out)) + "\n"

def _emit_entries(entries, indent):
    lines = []
    pad = "  " * indent
    key_len = max((len(_key_text(e)) for e in entries if e.key), default=0)
    for e in entries:
        lines.extend(_emit_entry(e, indent, pad, key_len))
    return "\n".join(lines)

def _key_text(e):
    if e.key_style == "bare":
        return e.key
    return '"' + e.key + '"'

def _emit_entry(e, indent, pad, key_len):
    if isinstance(e.value, IncludeNode):
        line = pad + '@include "' + e.value.path + '"'
        if e.comment:
            line += f"  >> {e.comment} <<"
        return [line]

    key = _key_text(e)

    if isinstance(e.value, ObjectNode) and not _can_inline(e.value):
        out = []
        if e.comment:
            out.append(f"{pad}>> {e.comment} <<")
        out.append(pad + key + " {")
        out.append(_emit_entries(e.value.entries, indent + 1))
        out.append(pad + "}")
        return out

    val = _emit_value(e.value, indent, inline_context=False)
    aligned = key.ljust(key_len)
    line = pad + aligned + " : " + val
    if e.comment:
        line += f"  >> {e.comment} <<"
    return [line]

def _can_inline(node):
    return len(_emit_value(node, 0, inline_context=True)) <= INLINE_THRESHOLD

def _emit_value(v, indent, inline_context=False):
    if isinstance(v, StringNode):
        return _emit_string(v)
    if isinstance(v, IntNode):
        return str(v.value)
    if isinstance(v, FloatNode):
        return repr(v.value)
    if isinstance(v, BoolNode):
        return "true" if v.value else "false"
    if isinstance(v, NullNode):
        return "null"
    if isinstance(v, AnchorNode):
        return "&" + v.name + " " + _emit_value(v.value, indent, inline_context)
    if isinstance(v, RefNode):
        return "*" + v.name
    if isinstance(v, IncludeNode):
        return '@include "' + v.path + '"'

    if isinstance(v, ArrayNode):
        if inline_context or _can_inline(v):
            inner = ", ".join(_emit_value(x, indent, True) for x in v.items)
            return "[" + inner + "]"
        pad = "  " * (indent + 1)
        lines = [pad + _emit_value(x, indent + 1) for x in v.items]
        return "[\n" + "\n".join(lines) + "\n" + "  " * indent + "]"

    if isinstance(v, ObjectNode):
        if inline_context or _can_inline(v):
            inner = ", ".join(_key_text(e) + ": " + _emit_value(e.value, indent, True) for e in v.entries)
            return "{" + inner + "}"
        return "{}"

    raise ValueError("cannot serialize " + repr(v))

def _emit_string(s):
    if s.style == "bare" and _is_bare_ok(s.value):
        return s.value
    if s.style == "`":
        return "`" + s.value + "`"
    if s.style == '"""':
        return '"""' + _escape(s.value, double=True) + '"""'
    if s.style == "'":
        return "'" + _escape(s.value, double=False, quote="'") + "'"
    return '"' + _escape(s.value, double=True) + '"'

def _is_bare_ok(s):
    if not s:
        return False
    if s[0] not in "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz_":
        return False
    return all(c.isalnum() or c in "_.-/" for c in s)

def _escape(s, double=True, quote='"'):
    out = []
    for c in s:
        if c == "\n": out.append("\\n")
        elif c == "\t": out.append("\\t")
        elif c == "\r": out.append("\\r")
        elif c == "\\": out.append("\\\\")
        elif c == quote: out.append("\\" + quote)
        elif ord(c) < 0x20: out.append(f"\\u{{{ord(c):X}}}")
        else: out.append(c)
    return "".join(out)
