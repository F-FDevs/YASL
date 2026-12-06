import os
from .parser import Parser
from .serialize import serialize
from .resolve import resolve
from .ast import *

def to_dict(node):
    """Recursively converts a YASL AST node into a standard Python dict/list."""
    if isinstance(node, Document):
        return {e.key: to_dict(e.value) for e in node.entries if e.key}
    if isinstance(node, ObjectNode):
        return {e.key: to_dict(e.value) for e in node.entries}
    if isinstance(node, ArrayNode):
        return [to_dict(x) for x in node.items]
    if isinstance(node, StringNode):
        return node.value
    if isinstance(node, IntNode) or isinstance(node, FloatNode):
        return node.value
    if isinstance(node, BoolNode):
        return node.value
    if isinstance(node, NullNode):
        return None
    if isinstance(node, AnchorNode):
        return to_dict(node.value)
    if isinstance(node, RefNode):
        return None # Should be resolved before this point
    return None

def loads(src: str, base_dir: str = ".", as_dict: bool = False):
    """Parse and resolve YASL from a string."""
    doc = resolve(Parser(src).parse_document(), base_dir)
    return to_dict(doc) if as_dict else doc

def dumps(doc) -> str:
    """Serialize a YASL document to a string."""
    return serialize(doc)

def load_file(filepath: str, as_dict: bool = True):
    """Load a .ya file. Defaults to returning a standard Python dictionary."""
    with open(filepath, "r", encoding="utf-8") as f:
        src = f.read()
    base_dir = os.path.dirname(os.path.abspath(filepath))
    return loads(src, base_dir=base_dir, as_dict=as_dict)

def dump_file(doc, filepath: str):
    """Save a YASL document to a .ya file."""
    with open(filepath, "w", encoding="utf-8") as f:
        f.write(dumps(doc))