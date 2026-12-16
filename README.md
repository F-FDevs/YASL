![PyPI version](https://img.shields.io/pypi/v/yasl-lang?color=blue)
![PyPI - Python Version](https://img.shields.io/pypi/pyversions/yasl-lang)
![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg)
![PRs Welcome](https://img.shields.io/badge/PRs-welcome-brightgreen.svg)
![Made with Love](https://img.shields.io/badge/Made%20with-%E2%9D%A4%EF%B8%8F-red)

# YASL

Hello, Reader! This is YASL (Yet Another Settings Language). YASL is a storing language similar to JSON and does the same thing but **opinionatedly** better, made by Hazel Clove & Xlue.

## Implementations

| Language | Package | Install | Time to Build | Source |
| :--- | :--- | :--- | :--- | :--- |
| **Python** | [`yasl-lang`](https://pypi.org/project/yasl-lang/) | `pip install yasl-lang` | **~10 days** | [py/](https://github.com/F-FDevs/YASL/tree/main/Python) |
| **TypeScript / JS** | [`yasl-lang`](https://www.npmjs.com/package/yasl-lang) | `npm install yasl-lang` | **~2 days** | [ts/](https://github.com/F-FDevs/YASL/tree/main/TypeScript) |
| **Go** | `yasl` | `go get github.com/F-FDevs/YASL/Go` | *~1 day* | [go/](https://github.com/F-FDevs/YASL/tree/main/Go) |
| **Rust** | [`yasl`](https://crates.io/crates/yasl) | `cargo add yasl` | *~12 days* | [rust/](https://github.com/F-FDevs/YASL/tree/main/Rust) |
| **Zig** | `coming soon` | `zig fetch --save=yasl <release tarball>` | *TBD* | [zig/](https://github.com/F-FDevs/yasl) |
| **Java** | `Jar` | Gradle or Maven | *~5 days* | [java/](https://github.com/F-FDevs/YASL/tree/main/Java) |

## Syntax

| Feature | How to type it | Example |
| :--- | :--- | :--- |
| **Key-Value** | Use a colon `:`. you don't need quotes alot. | `port : 8080` |
| **Strings** | __Only__ use quotes if there are spaces. | `name : myapp` <br> `msg : "hello world"` |
| **Comments** | Wrap in `>>` and `<<`. Works inline or on their own line. | `port : 8080 >> default port <<` |
| **Blocks** | Drop the colon and use `{ }` for nested sections. | `database {`<br>`  host : localhost`<br>`}` |
| **Arrays** | Use `[ ]`. Commas are optional. | `tags : [web, api, cli]` |
| **Anchors** | Define with `&name`. | `defaults : &base { timeout: 30 }` |
| **References** | Reuse with `*name`. | `prod : *base` |
| **Env Vars** | Use `$VAR` or `${VAR}`. | `pass : $DB_PASSWORD` |
| **Includes** | Use `@include "file.ya"`. | `@include "secrets.ya"` |
| **Numbers** | Supports dec, hex, bin, and underscores. | `hex : 0xFF` <br> `big : 1_000_000` |

## Discord
https://discord.flowmination.com
