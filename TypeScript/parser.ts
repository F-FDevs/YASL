import { Lexer, Token } from "./lexer";
import { Document, Entry, Node, ObjectNode, ArrayNode, StringNode, IntNode, FloatNode, BoolNode, NullNode, AnchorNode, RefNode, IncludeNode, createEntry } from "./ast";
import { YASLParseError } from "./errors";

export class Parser {
  tokens: Token[];
  i: number = 0;

  constructor(src: string) {
    this.tokens = new Lexer(src).tokens();
  }

  peek(): Token {
    return this.tokens[this.i];
  }

  advance(): Token {
    return this.tokens[this.i++];
  }

  expect(kind: string): Token {
    const tok = this.peek();
    if (tok.kind !== kind) {
      throw new YASLParseError(tok.line, tok.col, `expected ${kind}, got ${tok.kind}`);
    }
    return this.advance();
  }

  parseDocument(): Document {
    this.skipSeparators();
    let rootComment: string | null = null;
    if (this.peek().kind === "NEWLINE" && this.peek().comment) {
      rootComment = this.peek().comment;
      this.peek().comment = null;
    }
    return {
      entries: this.parseEntriesUntil("EOF"),
      comment: rootComment
    };
  }

  skipSeparators(): void {
    while (["NEWLINE", ","].includes(this.peek().kind)) {
      this.advance();
    }
  }

  parseEntriesUntil(endKind: string): Entry[] {
    const entries: Entry[] = [];
    while (this.peek().kind !== endKind) {
      this.skipSeparators();
      if (this.peek().kind === endKind) break;
      entries.push(this.parseEntry());
    }
    return entries;
  }

  parseEntry(): Entry {
    const tok = this.peek();
    const { line, col, comment } = tok;
    this.advance();

    if (tok.kind === "INCLUDE") {
      return createEntry("", '"', { kind: "Include", path: tok.value, line, col }, comment, line, col);
    }

    if (tok.kind === "WORD" || tok.kind === "STRING") {
      const key = tok.kind === "WORD" ? tok.value : tok.value[0];
      const style = tok.kind === "WORD" ? "bare" : tok.value[1];

      if (this.peek().kind === "{") {
        this.advance();
        const entries = this.parseEntriesUntil("}");
        this.expect("}");
        return createEntry(key, style, { kind: "Object", entries, line, col }, comment, line, col);
      }

      this.expect(":");
      const value = this.parseValue();
      return createEntry(key, style, value, comment, line, col);
    }

    throw new YASLParseError(line, col, `expected key or @include, got ${tok.kind}`);
  }

  parseValue(): Node {
    const tok = this.peek();
    const { line, col } = tok;
    this.advance();

    switch (tok.kind) {
      case "{": {
        const entries = this.parseEntriesUntil("}");
        this.expect("}");
        return { kind: "Object", entries, line, col };
      }
      case "[": {
        const items: Node[] = [];
        while (true) {
          this.skipSeparators();
          if (this.peek().kind === "]") break;
          items.push(this.parseValue());
        }
        this.expect("]");
        return { kind: "Array", items, line, col };
      }
      case "STRING":
        return { kind: "String", value: tok.value[0], style: tok.value[1], line, col };
      case "NUMBER":
        return Number.isInteger(tok.value) 
          ? { kind: "Int", value: tok.value, line, col }
          : { kind: "Float", value: tok.value, line, col };
      case "BOOL":
        return { kind: "Bool", value: tok.value, line, col };
      case "NULL":
        return { kind: "Null", line, col };
      case "ANCHOR":
        return { kind: "Anchor", name: tok.value, value: this.parseValue(), line, col };
      case "REF":
        return { kind: "Ref", name: tok.value, line, col };
      case "WORD":
        return { kind: "String", value: tok.value, style: "bare", line, col };
      default:
        throw new YASLParseError(line, col, `expected value, got ${tok.kind}`);
    }
  }
}