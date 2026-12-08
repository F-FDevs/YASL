export class YASLParseError extends Error {
  line: number;
  col: number;

  constructor(line: number, col: number, msg: string) {
    super(`line ${line}, col ${col}: ${msg}`);
    this.name = "YASLParseError";
    this.line = line;
    this.col = col;
  }
}