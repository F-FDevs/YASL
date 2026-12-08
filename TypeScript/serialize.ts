import { Document, Entry, Node, AnchorNode, RefNode, IncludeNode, StringNode, ObjectNode, ArrayNode } from "./ast";

const INLINE_THRESHOLD = 60;

export function serialize(doc: Document): string {
  const out: string[] = [];
  if (doc.comment) out.push(`>> ${doc.comment} <<`);
  const entriesStr = emitEntries(doc.entries, 0);
  if (entriesStr) out.push(entriesStr);
  return out.filter(x => x).join("\n") + "\n";
}

function emitEntries(entries: Entry[], indent: number): string {
  const lines: string[] = [];
  const pad = "  ".repeat(indent);
  const keyLen = Math.max(0, ...entries.filter(e => e.key).map(e => keyText(e).length));

  for (const e of entries) {
    lines.push(...emitEntry(e, indent, pad, keyLen));
  }
  return lines.join("\n");
}

function keyText(e: Entry): string {
  return e.key_style === "bare" ? e.key : `"${e.key}"`;
}

function emitEntry(e: Entry, indent: number, pad: string, keyLen: number): string[] {
  if (e.value && e.value.kind === "Include") {
    let line = `${pad}@include "${e.value.path}"`;
    if (e.comment) line += `  >> ${e.comment} <<`;
    return [line];
  }

  const key = keyText(e);

  if (e.value && e.value.kind === "Object" && !canInline(e.value)) {
    const out: string[] = [];
    if (e.comment) out.push(`${pad}>> ${e.comment} <<`);
    out.push(`${pad}${key} {`);
    out.push(emitEntries(e.value.entries, indent + 1));
    out.push(`${pad}}`);
    return out;
  }

  const val = e.value ? emitValue(e.value, indent, false) : "null";
  const aligned = key.padEnd(keyLen);
  let line = `${pad}${aligned} : ${val}`;
  if (e.comment) line += `  >> ${e.comment} <<`;
  return [line];
}

function canInline(node: Node): boolean {
  return emitValue(node, 0, true).length <= INLINE_THRESHOLD;
}

function emitValue(v: Node, indent: number, inlineContext: boolean = false): string {
  switch (v.kind) {
    case "String": return emitString(v);
    case "Int": case "Float": return v.value.toString();
    case "Bool": return v.value ? "true" : "false";
    case "Null": return "null";
    case "Anchor": return `&${v.name} ${v.value ? emitValue(v.value, indent, inlineContext) : ""}`;
    case "Ref": return `*${v.name}`;
    case "Include": return `@include "${v.path}"`;
    
    case "Array": {
      if (inlineContext || canInline(v)) {
        const inner = v.items.map(x => emitValue(x, indent, true)).join(", ");
        return `[${inner}]`;
      }
      const pad = "  ".repeat(indent + 1);
      const lines = v.items.map(x => pad + emitValue(x, indent + 1));
      return `[\n${lines.join("\n")}\n${"  ".repeat(indent)}]`;
    }
    
    case "Object": {
      if (inlineContext || canInline(v)) {
        const inner = v.entries.map(e => `${keyText(e)}: ${e.value ? emitValue(e.value, indent, true) : "null"}`).join(", ");
        return `{${inner}}`;
      }
      return "{}";
    }
  }
}

function emitString(s: StringNode): string {
  if (s.style === "bare" && isBareOk(s.value)) return s.value;
  if (s.style === "`") return `\`${s.value}\``;
  if (s.style === '"""') return `"""${escapeStr(s.value, '"')}"""`;
  if (s.style === "'") return `'${escapeStr(s.value, "'")}'`;
  return `"${escapeStr(s.value, '"')}"`;
}

function isBareOk(s: string): boolean {
  if (!s) return false;
  if (!/[a-zA-Z_]/.test(s[0])) return false;
  return [...s].every(c => /[a-zA-Z0-9_.\-\/]/.test(c));
}

function escapeStr(s: string, quote: string): string {
  return s.replace(/[\\\n\t\r\x00-\x1F]/g, (c) => {
    if (c === "\\") return "\\\\";
    if (c === "\n") return "\\n";
    if (c === "\t") return "\\t";
    if (c === "\r") return "\\r";
    if (c === quote) return "\\" + quote;
    return `\\u{${c.codePointAt(0)!.toString(16)}}`;
  }).replace(new RegExp(quote, "g"), "\\" + quote); // Double-escape the quote
}