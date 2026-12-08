import * as fs from "fs";
import * as path from "path";
import { Document, Entry, Node, ObjectNode, ArrayNode, StringNode, AnchorNode, RefNode, IncludeNode, createEntry } from "./ast";
import { Parser } from "./parser";
import { YASLParseError } from "./errors";

export function resolve(doc: Document, baseDir: string = "."): Document {
  doc = expandIncludes(doc, baseDir, new Set());
  const anchors: Record<string, AnchorNode> = {};
  collectAnchors(doc.entries, anchors);
  doc = replaceRefsDoc(doc, anchors);
  doc = expandEnvDoc(doc);
  return doc;
}

function expandIncludes(doc: Document, baseDir: string, seen: Set<string>): Document {
  const real = path.resolve(baseDir);
  if (seen.has(real)) throw new YASLParseError(0, 0, `include cycle detected in: ${baseDir}`);
  
  const newSeen = new Set(seen);
  newSeen.add(real);

  const out: Entry[] = [];
  for (const e of doc.entries) {
    if (e.value && e.value.kind === "Include") {
      const filePath = path.join(baseDir, e.value.path);
      if (!fs.existsSync(filePath)) throw new YASLParseError(e.line, e.col, `include not found: ${filePath}`);
      
      const src = fs.readFileSync(filePath, "utf-8");
      const sub = new Parser(src).parseDocument();
      const expandedSub = expandIncludes(sub, path.dirname(filePath) || ".", newSeen);
      out.push(...expandedSub.entries);
    } else {
      if (e.value && e.value.kind === "Object") {
        const subDoc = { entries: e.value.entries, comment: null };
        e.value.entries = expandIncludes(subDoc, baseDir, new Set()).entries;
      } else if (e.value && e.value.kind === "Array") {
        expandIncludesInArray(e.value, baseDir);
      }
      out.push(e);
    }
  }
  return { entries: out, comment: null };
}

function expandIncludesInArray(arr: ArrayNode, baseDir: string) {
  for (const item of arr.items) {
    if (item.kind === "Object") {
      const subDoc = { entries: item.entries, comment: null };
      item.entries = expandIncludes(subDoc, baseDir, new Set()).entries;
    } else if (item.kind === "Array") {
      expandIncludesInArray(item, baseDir);
    }
  }
}

function collectAnchors(entries: Entry[], anchors: Record<string, AnchorNode>) {
  for (const e of entries) {
    if (e.value) {
      if (e.value.kind === "Anchor") {
        if (e.value.name in anchors) throw new YASLParseError(e.line, e.col, `duplicate anchor &${e.value.name}`);
        anchors[e.value.name] = e.value;
      } else if (e.value.kind === "Object") {
        collectAnchors(e.value.entries, anchors);
      } else if (e.value.kind === "Array") {
        collectAnchorsInArray(e.value, anchors);
      }
    }
  }
}

function collectAnchorsInArray(arr: ArrayNode, anchors: Record<string, AnchorNode>) {
  for (const item of arr.items) {
    if (item.kind === "Anchor") {
      if (item.name in anchors) throw new YASLParseError(item.line, item.col, `duplicate anchor &${item.name}`);
      anchors[item.name] = item;
    } else if (item.kind === "Object") {
      collectAnchors(item.entries, anchors);
    } else if (item.kind === "Array") {
      collectAnchorsInArray(item, anchors);
    }
  }
}

function replaceRefsDoc(doc: Document, anchors: Record<string, AnchorNode>): Document {
  for (const e of doc.entries) {
    if (e.value) e.value = replaceRefs(e.value, anchors, e.line, e.col);
  }
  return doc;
}

function replaceRefs(v: Node, anchors: Record<string, AnchorNode>, line: number, col: number): Node {
  if (v.kind === "Ref") {
    if (!(v.name in anchors)) throw new YASLParseError(line, col, `undefined anchor *${v.name}`);
    const target = anchors[v.name];
    const innerVal = target.value || { kind: "Null", line: 0, col: 0 };
    return deepCopyNode(innerVal);
  }
  if (v.kind === "Anchor") {
    if (v.value) v.value = replaceRefs(v.value, anchors, line, col);
    return v;
  }
  if (v.kind === "Object") {
    v.entries = v.entries.map(e => {
      if (e.value) e.value = replaceRefs(e.value, anchors, e.line, e.col);
      return e;
    });
    return v;
  }
  if (v.kind === "Array") {
    v.items = v.items.map(x => replaceRefs(x, anchors, line, col));
    return v;
  }
  return v;
}

function deepCopyNode(n: Node): Node {
  if (n.kind === "Object") {
    return { ...n, entries: n.entries.map(e => ({ ...e, value: e.value ? deepCopyNode(e.value) : null })) };
  }
  if (n.kind === "Array") {
    return { ...n, items: n.items.map(x => deepCopyNode(x)) };
  }
  return { ...n };
}

function expandEnvDoc(doc: Document): Document {
  for (const e of doc.entries) {
    if (e.value) e.value = expandEnv(e.value);
  }
  return doc;
}

function expandEnv(v: Node): Node {
  if (v.kind === "String") {
    if (v.style === "`") return v;
    v.value = expandEnvStr(v.value);
    return v;
  }
  if (v.kind === "Object") {
    for (const e of v.entries) {
      if (e.value) e.value = expandEnv(e.value);
    }
    return v;
  }
  if (v.kind === "Array") {
    v.items = v.items.map(x => expandEnv(x));
    return v;
  }
  return v;
}

function expandEnvStr(s: string): string {
  let out = "";
  let i = 0;
  const n = s.length;
  while (i < n) {
    const c = s[i];
    if (c === "$" && i + 1 < n && s[i+1] === "$") {
      out += "$"; i += 2;
    } else if (c === "$" && i + 1 < n && s[i+1] === "{") {
      const end = s.indexOf("}", i + 2);
      if (end === -1) { out += s.slice(i); break; }
      out += process.env[s.slice(i + 2, end)] || "";
      i = end + 1;
    } else if (c === "$" && i + 1 < n && /[a-zA-Z0-9_]/.test(s[i+1])) {
      let j = i + 1;
      while (j < n && /[a-zA-Z0-9_]/.test(s[j])) j++;
      out += process.env[s.slice(i + 1, j)] || "";
      i = j;
    } else {
      out += c; i++;
    }
  }
  return out;
}