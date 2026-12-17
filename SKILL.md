---
name: yasl
description: Write, parse, and validate YASL (Yet Another Settings Language) configuration files (.ya).
---

# YASL (Yet Another Settings Language)

YASL is a configuration language similar to JSON, designed to be faster to type and easier to read. It is **not** JSON, TOML, or YAML.

## Core Rules

1. **Root is implicit**: Never wrap the whole file in `{ ... }`.
2. **Separators**: Newlines separate entries. Commas `,` are optional.
3. **Keys**: Bare words by default (`name`). Quote only if spaces/special chars.
4. **Strings**: Bare words by default. Quote only when needed.
5. **Blocks**: `section { ... }` without a colon.
6. **Empty values**: `key :` parses as `null`.
7. **Duplicate keys**: Error.
8. **Comments**: `>> ... <<` only. No `#`, `//`, or `/* */`.
9. **Env vars**: `$VAR` or `${VAR}`. `$$` escapes `$`.
10. **Anchors**: `&name { ... }` defines, `*name` reuses.

## Grammar

```ebnf
document   := entry*
entry      := key ( ':' value )? | key '{' entry* '}' | '@include' string
key        := bare_word | quoted_string
value      := object | array | string | number | bool | null
            | bare_word | anchor | ref | include
object     := '{' (entry (sep entry)*)? '}'
array      := '[' (value (sep value)*)? ']'
sep        := newline | ','
bare_word  := [A-Za-z_][A-Za-z0-9_.\-/$]*
string     := '"' ... '"' | "'" ... "'" | '"""' ... '"""' | '`' ... '`'
number     := [+-]? ( '0x' hex | '0b' bin | dec ) ('_' digits)*
bool       := 'true' | 'false'
null       := 'null'
anchor     := '&' name
ref        := '*' name
include    := '@include' string
comment    := '>>' ... '<<'
```

## Values

- **Bool**: `true`, `false`
- **Null**: `null` or empty after `:`
- **Numbers**: decimal, float, exponent (`1e10`), hex (`0xFF`), binary (`0b1010`), underscores (`1_000_000`), `+`/`-`. `NaN` and `Infinity` are strings.
- **Strings**:
  - Bare: `myapp`, `localhost`, `/etc/cert.pem`
  - Quoted: `"hello world"`, `'hello world'`
  - Multi-line: `"""line one\nline two"""`
  - Raw: `` `C:\Users\name\no_escapes` `` (no escapes, no env expansion)
  - Escapes: `\n`, `\t`, `\r`, `\b`, `\f`, `\"`, `\'`, `\\`, `\uXXXX`, `\u{XXXXXX}`
- **Arrays**: `[web, api, cli]` or multi-line with newline separators.
- **Objects**: `database { host : localhost }` or inline `point : {x: 1, y: 2}`.

## Comments

```yasl
>> full line comment <<
name    : myapp
port    : 8080   >> inline comment <<

>> multi
   line
   comment <<
```

## Anchors and References

```yasl
defaults : &base {
  timeout : 30
  retries : 3
}

prod : *base
```

## Includes

```yasl
@include "secrets.ya"
@include "database.ya"
```

## Environment Variables

```yasl
pass : $DB_PASSWORD
key  : ${STRIPE_KEY}
lit  : $$not_a_var
```

## Canonical Formatting

1. Align `:` per block to longest key + 1 space.
2. 2-space indent.
3. Expand object entries into blocks:
   ```yasl
   defaults &base {
     timeout : 30
   }
   ```
4. Inline arrays/objects if < ~60 chars, else multi-line.
5. No trailing commas.
6. `\n` line endings only.
7. Preserve root comments.
8. Remove quotes from valid bare words.

## Full Example

```yasl
>> app config <<
name    : myapp
port    : 8080
debug   : true

database {
  host  : localhost
  user  : admin
  pass  : $DB_PASS

  tls {
    cert : /etc/cert.pem
    key  : /etc/key.pem
  }
}

tags : [web, api, cli]

defaults : &base {
  timeout : 30
  retries : 3
}

prod : *base

@include "secrets.ya"
```

## Common Mistakes

- ❌ Root `{ "name": "myapp" }`
- ❌ `#` or `//` comments
- ❌ `database: { ... }` colon before block in canonical style
- ❌ Unnecessary quotes
- ❌ JSON syntax comments
