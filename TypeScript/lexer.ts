import { YASLParseError } from "./errors";

export interface Token {
  kind: string;
  value: any;
  line: number;
  col: number;
  comment: string | null;
}

const KEYWORDS: Record<string, [string, any]> = {
  "true": ["BOOL", true],
  "false": ["BOOL", false],
  "null": ["NULL", null]
};

export class Lexer {
  src: string;
  pos: number = 0;
  line: number = 1;
  col: number = 1;
  lastComment: string | null = null;

  constructor(src: string) {
    this.src = src;
  }

  peek(n: number = 0): string {
    const i = this.pos + n;
    return i < this.src.length ? this.src[i] : "";
  }

  advance(): string {
    const c = this.src[this.pos];
    this.pos++;
    if (c === "\n") {
      this.line++;
      this.col = 1;
    } else {
      this.col++;
    }
    return c;
  }

  error(msg: string): never {
    throw new YASLParseError(this.line, this.col, msg);
  }

  skipWsAndComments(): void {
    while (this.pos < this.src.length) {
      const c = this.peek();
      if (c === " " || c === "\t" || c === "\r") {
        this.advance();
      } else if (c === ">" && this.peek(1) === ">") {
        this.readComment();
      } else {
        break;
      }
    }
  }

  readComment(): void {
    const sl = this.line;
    const sc = this.col;
    this.advance(); this.advance();
    let buf: string[] = [];
    while (this.pos < this.src.length) {
      if (this.peek() === "<" && this.peek(1) === "<") {
        this.advance(); this.advance();
        this.lastComment = buf.join("").trim();
        return;
      }
      buf.push(this.advance());
    }
    throw new YASLParseError(sl, sc, "unterminated comment");
  }

  tokens(): Token[] {
    const out: Token[] = [];
    while (true) {
      this.skipWsAndComments();
      if (this.pos >= this.src.length) {
        out.push({ kind: "EOF", value: null, line: this.line, col: this.col, comment: null });
        return out;
      }
      
      if (this.peek() === "\n") {
        const line = this.line, col = this.col;
        this.advance();
        out.push({ kind: "NEWLINE", value: null, line, col, comment: this.lastComment });
        this.lastComment = null;
        continue;
      }

      const tok = this.nextToken();
      tok.comment = this.lastComment;
      this.lastComment = null;
      out.push(tok);
    }
  }

  nextToken(): Token {
    const c = this.peek();
    const line = this.line, col = this.col;

    if ("{}[]:,=".includes(c)) {
      this.advance();
      return { kind: c, value: c, line, col, comment: null };
    }

    if (c === "&") {
      this.advance();
      return { kind: "ANCHOR", value: this.readBareWord(), line, col, comment: null };
    }
    if (c === "*") {
      this.advance();
      return { kind: "REF", value: this.readBareWord(), line, col, comment: null };
    }
    if (c === "@") {
      this.advance();
      const word = this.readBareWord();
      if (word !== "include") this.error(`unknown directive '@${word}'`);
      this.skipWsAndComments();
      const pathTok = this.readStringToken();
      return { kind: "INCLUDE", value: pathTok.value[0], line, col, comment: null };
    }

    if (c === '"') {
      if (this.peek(1) === '"' && this.peek(2) === '"') return this.readTripleString();
      return this.readStringToken();
    }
    if (c === "'") return this.readStringToken("'");
    if (c === "`") return this.readRawString();

    if ("+-".includes(c) || (c >= "0" && c <= "9")) {
      return this.readNumber();
    }

    if (/[a-zA-Z_$]/.test(c)) {
      const word = this.readBareWord();
      if (word in KEYWORDS) {
        const [kind, val] = KEYWORDS[word];
        return { kind, value: val, line, col, comment: null };
      }
      return { kind: "WORD", value: word, line, col, comment: null };
    }

    this.error(`unexpected character '${c}'`);
  }

  readBareWord(): string {
    const start = this.pos;
    while (this.pos < this.src.length) {
      const c = this.peek();
      if (/[a-zA-Z0-9_.\-\/$]/.test(c)) this.advance();
      else break;
    }
    return this.src.slice(start, this.pos);
  }

  readStringToken(quote: string = '"'): Token {
    const line = this.line, col = this.col;
    this.advance();
    let buf: string[] = [];
    while (this.pos < this.src.length) {
      const c = this.peek();
      if (c === quote) {
        this.advance();
        return { kind: "STRING", value: [buf.join(""), quote], line, col, comment: null };
      }
      if (c === "\\") {
        this.advance();
        buf.push(this.readEscape());
      } else {
        buf.push(this.advance());
      }
    }
    this.error("unterminated string");
  }

  readTripleString(): Token {
    const line = this.line, col = this.col;
    for (let i=0; i<3; i++) this.advance();
    let buf: string[] = [];
    while (this.pos < this.src.length) {
      if (this.peek() === '"' && this.peek(1) === '"' && this.peek(2) === '"') {
        for (let i=0; i<3; i++) this.advance();
        return { kind: "STRING", value: [buf.join(""), '"""'], line, col, comment: null };
      }
      if (this.peek() === "\\") {
        this.advance();
        buf.push(this.readEscape());
      } else {
        buf.push(this.advance());
      }
    }
    this.error("unterminated triple string");
  }

  readRawString(): Token {
    const line = this.line, col = this.col;
    this.advance();
    let buf: string[] = [];
    while (this.pos < this.src.length) {
      if (this.peek() === "`") {
        this.advance();
        return { kind: "STRING", value: [buf.join(""), "`"], line, col, comment: null };
      }
      buf.push(this.advance());
    }
    this.error("unterminated raw string");
  }

  readEscape(): string {
    const c = this.peek();
    const mapping: Record<string, string> = {
      "n": "\n", "t": "\t", "r": "\r", "b": "\b", "f": "\f",
      '"': '"', "'": "'", "\\": "\\"
    };
    if (c in mapping) {
      this.advance();
      return mapping[c];
    }
    if (c === "u") {
      this.advance();
      if (this.peek() === "{") {
        this.advance();
        let hexbuf = "";
        while (this.peek() !== "}") hexbuf += this.advance();
        this.advance();
        return String.fromCodePoint(parseInt(hexbuf, 16));
      } else {
        let hexbuf = "";
        for (let i=0; i<4; i++) hexbuf += this.advance();
        return String.fromCodePoint(parseInt(hexbuf, 16));
      }
    }
    this.error(`unknown escape '\\${c}'`);
  }

  readNumber(): Token {
    const line = this.line, col = this.col;
    const start = this.pos;
    if ("+-".includes(this.peek())) this.advance();

    if (this.peek() === "0" && (this.peek(1) === "x" || this.peek(1) === "X")) {
      this.advance(); this.advance();
      while (/[a-zA-Z0-9_]/.test(this.peek())) this.advance();
      const text = this.src.slice(start, this.pos).replace(/_/g, "");
      return { kind: "NUMBER", value: parseInt(text, 16), line, col, comment: null };
    }
    if (this.peek() === "0" && (this.peek(1) === "b" || this.peek(1) === "B")) {
      this.advance(); this.advance();
      while ("01_".includes(this.peek())) this.advance();
      const text = this.src.slice(start, this.pos).replace(/_/g, "");
      return { kind: "NUMBER", value: parseInt(text.substring(2), 2), line, col, comment: null };
    }

    while (/[0-9_]/.test(this.peek())) this.advance();
    let isFloat = false;
    if (this.peek() === ".") {
      isFloat = true;
      this.advance();
      while (/[0-9_]/.test(this.peek())) this.advance();
    }
    if (this.peek() === "e" || this.peek() === "E") {
      isFloat = true;
      this.advance();
      if ("+-".includes(this.peek())) this.advance();
      while (/[0-9]/.test(this.peek())) this.advance();
    }

    const text = this.src.slice(start, this.pos).replace(/_/g, "");
    return { kind: "NUMBER", value: isFloat ? parseFloat(text) : parseInt(text, 10), line, col, comment: null };
  }
}