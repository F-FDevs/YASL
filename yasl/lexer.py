from dataclasses import dataclass
from typing import Optional
from .errors import YASLParseError

@dataclass
class Token:
    kind: str
    value: object
    line: int
    col: int
    comment: Optional[str] = None

KEYWORDS = {"true": ("BOOL", True), "false": ("BOOL", False), "null": ("NULL", None)}

class Lexer:
    def __init__(self, src: str):
        self.src = src
        self.pos = 0
        self.line = 1
        self.col = 1
        self.last_comment = None

    def _peek(self, n=0):
        i = self.pos + n
        return self.src[i] if i < len(self.src) else ""

    def _advance(self):
        c = self.src[self.pos]
        self.pos += 1
        if c == "\n":
            self.line += 1
            self.col = 1
        else:
            self.col += 1
        return c

    def _error(self, msg):
        raise YASLParseError(self.line, self.col, msg)

    def _skip_ws_and_comments(self):
        while self.pos < len(self.src):
            c = self._peek()
            if c in " \t\r":
                self._advance()
            elif c == ">" and self._peek(1) == ">":
                self._read_comment()
            else:
                break

    def _read_comment(self):
        sl, sc = self.line, self.col
        self._advance(); self._advance()
        buf = []
        while self.pos < len(self.src):
            if self._peek() == "<" and self._peek(1) == "<":
                self._advance(); self._advance()
                self.last_comment = "".join(buf).strip()
                return
            buf.append(self._advance())
        raise YASLParseError(sl, sc, "unterminated comment")

    def tokens(self):
        out = []
        while True:
            self._skip_ws_and_comments()
            if self.pos >= len(self.src):
                out.append(Token("EOF", None, self.line, self.col))
                return out
            
            if self._peek() == "\n":
                line, col = self.line, self.col
                self._advance()
                tok = Token("NEWLINE", None, line, col)
                tok.comment = self.last_comment
                self.last_comment = None
                out.append(tok)
                continue
                
            tok = self._next_token()
            tok.comment = self.last_comment
            self.last_comment = None
            out.append(tok)

    def _next_token(self):
        c = self._peek()
        line, col = self.line, self.col

        if c in "{}[]:,=":
            self._advance()
            return Token(c, c, line, col)

        if c == "&":
            self._advance()
            name = self._read_bare_word()
            return Token("ANCHOR", name, line, col)
        if c == "*":
            self._advance()
            name = self._read_bare_word()
            return Token("REF", name, line, col)
        if c == "@":
            self._advance()
            word = self._read_bare_word()
            if word != "include":
                self._error(f"unknown directive '@{word}'")
            self._skip_ws_and_comments()
            path_tok = self._read_string_token()
            return Token("INCLUDE", path_tok.value[0], line, col)

        if c == '"':
            if self._peek(1) == '"' and self._peek(2) == '"':
                return self._read_triple_string()
            return self._read_string_token()
        if c == "'":
            return self._read_string_token(quote="'")
        if c == "`":
            return self._read_raw_string()

        if c in "+-" or c.isdigit():
            return self._read_number()

        if c.isalpha() or c == "_" or c == "$":
            word = self._read_bare_word()
            if word in KEYWORDS:
                kind, val = KEYWORDS[word]
                return Token(kind, val, line, col)
            return Token("WORD", word, line, col)

        self._error(f"unexpected character {c!r}")

    def _read_bare_word(self):
        start = self.pos
        while self.pos < len(self.src):
            c = self._peek()
            if c.isalnum() or c in "_.-/$":
                self._advance()
            else:
                break
        return self.src[start:self.pos]

    def _read_string_token(self, quote='"'):
        line, col = self.line, self.col
        self._advance()
        buf = []
        while self.pos < len(self.src):
            c = self._peek()
            if c == quote:
                self._advance()
                return Token("STRING", (''.join(buf), quote), line, col)
            if c == "\\":
                self._advance()
                buf.append(self._read_escape())
            else:
                buf.append(self._advance())
        self._error("unterminated string")

    def _read_triple_string(self):
        line, col = self.line, self.col
        for _ in range(3): self._advance()
        buf = []
        while self.pos < len(self.src):
            if self._peek() == '"' and self._peek(1) == '"' and self._peek(2) == '"':
                for _ in range(3): self._advance()
                return Token("STRING", (''.join(buf), '"""'), line, col)
            if self._peek() == "\\":
                self._advance()
                buf.append(self._read_escape())
            else:
                buf.append(self._advance())
        self._error("unterminated triple string")

    def _read_raw_string(self):
        line, col = self.line, self.col
        self._advance()
        buf = []
        while self.pos < len(self.src):
            if self._peek() == "`":
                self._advance()
                return Token("STRING", (''.join(buf), '`'), line, col)
            buf.append(self._advance())
        self._error("unterminated raw string")

    def _read_escape(self):
        c = self._peek()
        mapping = {"n": "\n", "t": "\t", "r": "\r", "b": "\b", "f": "\f",
                   '"': '"', "'": "'", "\\": "\\"}
        if c in mapping:
            self._advance()
            return mapping[c]
        if c == "u":
            self._advance()
            if self._peek() == "{":
                self._advance()
                hexbuf = []
                while self._peek() != "}":
                    hexbuf.append(self._advance())
                self._advance()
                return chr(int(''.join(hexbuf), 16))
            else:
                hexbuf = [self._advance() for _ in range(4)]
                return chr(int(''.join(hexbuf), 16))
        self._error(f"unknown escape '\\{c}'")

    def _read_number(self):
        line, col = self.line, self.col
        start = self.pos
        if self._peek() in "+-":
            self._advance()
        if self._peek() == "0" and self._peek(1) in "xX":
            self._advance(); self._advance()
            while self._peek().isalnum() or self._peek() == "_":
                self._advance()
            text = self.src[start:self.pos].replace("_", "")
            return Token("NUMBER", int(text, 16), line, col)
        if self._peek() == "0" and self._peek(1) in "bB":
            self._advance(); self._advance()
            while self._peek() in "01_":
                self._advance()
            text = self.src[start:self.pos].replace("_", "")
            return Token("NUMBER", int(text, 2), line, col)
        while self._peek().isdigit() or self._peek() == "_":
            self._advance()
        is_float = False
        if self._peek() == ".":
            is_float = True
            self._advance()
            while self._peek().isdigit() or self._peek() == "_":
                self._advance()
        if self._peek() in "eE":
            is_float = True
            self._advance()
            if self._peek() in "+-":
                self._advance()
            while self._peek().isdigit():
                self._advance()
        text = self.src[start:self.pos].replace("_", "")
        return Token("NUMBER", float(text) if is_float else int(text), line, col)
