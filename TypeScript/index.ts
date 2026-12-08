import { Parser } from "./parser";
import { resolve } from "./resolve";
import { serialize } from "./serialize";
import { Document } from "./ast";
import * as fs from "fs";
import * as path from "path";

export function toDict(node: any): any {
  if (!node) return null;
  switch (node.kind) {
    case "Object":
      const obj: any = {};
      for (const e of node.entries) obj[e.key] = toDict(e.value);
      return obj;
    case "Array": return node.items.map((x: any) => toDict(x));
    case "String": case "Int": case "Float": case "Bool": return node.value;
    case "Null": return null;
    case "Anchor": return toDict(node.value);
    default: return null;
  }
}

export function loads(src: string, baseDir: string = ".", asDict: boolean = false): any {
  const doc = resolve(new Parser(src).parseDocument(), baseDir);
  return asDict ? toDict(doc) : doc;
}

export function dumps(doc: Document): string {
  return serialize(doc);
}

export function loadFile(filePath: string, asDict: boolean = true): any {
  const src = fs.readFileSync(filePath, "utf-8");
  const baseDir = path.dirname(path.resolve(filePath));
  return loads(src, baseDir, asDict);
}

export function dumpFile(doc: Document, filePath: string): void {
  fs.writeFileSync(filePath, dumps(doc), "utf-8");
}