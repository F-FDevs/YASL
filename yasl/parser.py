from .lexer import Lexer
from .ast import *
from .errors import YASLParseError

class Parser:
    def __init__(self, src: str):
        self.tokens = Lexer(src).tokens()
        self.i = 0

    def _peek(self):
        return self.tokens[self.i]

    def _advance(self):
        tok = self.tokens[self.i]
        self.i += 1
        return tok

    def _expect(self, kind):
        tok = self._peek()
        if tok.kind != kind:
            raise YASLParseError(tok.line, tok.col, f"expected {kind}, got {tok.kind}")
        return self._advance()

    def parse_document(self):
        self._skip_separators()
        root_comment = None
        if self._peek().kind == "NEWLINE" and self._peek().comment:
            root_comment = self._peek().comment
            self._peek().comment = None
        
        doc = Document(entries=self._parse_entries_until("EOF"), comment=root_comment)
        return doc

    def _skip_separators(self):
        while self._peek().kind in (",", "NEWLINE"):
            self._advance()

    def _parse_entries_until(self, end_kind):
        entries = []
        while self._peek().kind != end_kind:
            self._skip_separators()
            if self._peek().kind == end_kind:
                break
            entries.append(self._parse_entry())
        return entries

    def _parse_entry(self):
        tok = self._peek()
        line, col = tok.line, tok.col
        comment = tok.comment
        self._advance()

        if tok.kind == "INCLUDE":
            return Entry(key="", value=IncludeNode(path=tok.value, line=line, col=col), comment=comment, line=line, col=col)

        if tok.kind in ("WORD", "STRING"):
            key = tok.value if tok.kind == "WORD" else tok.value[0]
            style = "bare" if tok.kind == "WORD" else tok.value[1]
            
            if self._peek().kind == "{":
                self._advance()
                obj = ObjectNode(entries=self._parse_entries_until("}"), line=line, col=col)
                self._expect("}")
                return Entry(key=key, key_style=style, value=obj, comment=comment, line=line, col=col)

            self._expect(":")
            value = self._parse_value()
            return Entry(key=key, key_style=style, value=value, comment=comment, line=line, col=col)

        raise YASLParseError(line, col, f"expected key or @include, got {tok.kind}")

    def _parse_value(self):
        tok = self._peek()
        line, col = tok.line, tok.col
        comment = tok.comment
        self._advance()

        if tok.kind == "{":
            entries = self._parse_entries_until("}")
            self._expect("}")
            return ObjectNode(entries=entries, line=line, col=col)

        if tok.kind == "[":
            items = []
            while True:
                self._skip_separators()
                if self._peek().kind == "]":
                    break
                items.append(self._parse_value())
            self._expect("]")
            return ArrayNode(items=items, line=line, col=col)

        if tok.kind == "STRING":
            val, style = tok.value
            return StringNode(value=val, style=style, line=line, col=col)

        if tok.kind == "NUMBER":
            if isinstance(tok.value, int):
                return IntNode(value=tok.value, line=line, col=col)
            return FloatNode(value=tok.value, line=line, col=col)

        if tok.kind == "BOOL":
            return BoolNode(value=tok.value, line=line, col=col)

        if tok.kind == "NULL":
            return NullNode(line=line, col=col)

        if tok.kind == "ANCHOR":
            val = self._parse_value()
            return AnchorNode(name=tok.value, value=val, line=line, col=col)

        if tok.kind == "REF":
            return RefNode(name=tok.value, line=line, col=col)

        if tok.kind == "WORD":
            return StringNode(value=tok.value, style="bare", line=line, col=col)

        raise YASLParseError(tok.line, tok.col, f"expected value, got {tok.kind}")
