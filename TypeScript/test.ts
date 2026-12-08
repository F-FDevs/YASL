import { loads, dumps, loadFile } from "./index";
import * as fs from "fs";

const src = `
>> root level comment <<
name    : myapp
port    : 8080

defaults : &base {
  timeout : 30
}

prod : *base
`;

process.env.DB_PASS = "secret";

const doc = loads(src);
console.log(dumps(doc));