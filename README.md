[![typewit — A prism separates a beam into rows of colored solids](assets/cover.webp)](https://xrs0.github.io/typewit/)

<h3 align="center">Where did a number become a string?</h3>

<p align="center"><strong><a href="https://xrs0.github.io/typewit/">Open report</a></strong> &nbsp; · &nbsp; <a href="https://github.com/XRS0/typewit/releases/download/v0.3.0/typewit.html">Offline HTML</a> &nbsp; · &nbsp; <a href="#install">Install</a> &nbsp; · &nbsp; <a href="examples/profile.json">Sample JSON</a> &nbsp; · &nbsp; <a href="https://github.com/XRS0/typewit/releases/tag/v0.3.0">Binaries v0.3.0</a></p>

Scan JSON Lines once to find the first example of each type. Export a pair of synthetic records that preserve the field path and replace the original values.

[![A mixed price field becomes two tiny synthetic records in the terminal.](assets/terminal.gif)](https://xrs0.github.io/typewit/)

## Install

[Download a release binary](https://github.com/XRS0/typewit/releases/latest) or install with Go 1.23 or later.

```sh
go install github.com/XRS0/typewit@v0.3.0
typewit --demo --all --repro /price
```

To build from a checkout, use `go build -o typewit .` and `./typewit --demo`.

## Missing, null or mixed?

The [orders fixture](examples/orders.jsonl) has five records. One has no order at all. A second source field changes type outside the order.

```sh
typewit --all --under /order examples/orders.jsonl
```

```text
POINTER           OBSERVED TYPES              NULLS   MISSING   FIRST LINES
/order            object × 4                  0       1         1
/order/currency   string × 3                  0       2         1
/order/discount   null only                   1       4         —
/order/notes      array × 1                   0       4         3
/order/price      number × 2  |  string × 1   1       1         1, 3
```

`/order/price` has two numbers, one string and one explicit null. The fifth row lacks the parent object, so the child counts as missing. `/order/discount` only ever held null. Its absence in four rows is useful data even though it has no conflict.

| Option | What changes |
| --- | --- |
| `--all` | Include stable and null-only paths. Show missing counts. |
| `--under /order` | Report only this pointer and its descendants. A sibling like `/orders` stays out. |
| `--json` | Write one structured document. Use separately from `--html`. |
| `--repro /order/price` | Build a pair with synthetic values. The pointer must fall inside the requested scope. |

Only non-null type changes affect the conflict count. Filtering also scopes the exit code. A scope absent from the entire input is an error, so a typo cannot silently produce a clean report. The input still goes through full validation.

## JSON for scripts

```sh
typewit --json --all --under /order --repro /order/price examples/orders.jsonl > profile.json
jq '.fields[] | select(.missing > 0) | {pointer, nulls, missing}' profile.json
jq -c '.example[]' profile.json > pair.jsonl
```

The [sample document](examples/profile.json) shows `typewit/v1`. Each pointer includes `present`, `missing`, `nulls`, an optional `first_null`, a conflict flag, and non-null types in first-seen order. `present` includes explicit nulls, and `present + missing` equals the number of input records. A requested synthetic pair is embedded under `example`. The document never copies input values. It retains field names.

## Offline report

```sh
typewit --demo --html --repro /price > demo.html
typewit --html events.jsonl > report.html
```

Open the file in a browser. Press `/` to filter rows, switch between the table and text, or save the visible results. The report embeds its own styles, scripts and [fonts](assets/FONTS.txt). It runs offline without a local server.

With both `--html` and `--repro`, the two synthetic records are embedded in the page. Choose **Save JSONL** for the pair alone. The source values stay out of the report. Field names are preserved.

The usual exit codes still apply. A finding can produce a complete report and a nonzero exit code. Review the contents before sharing. Terminal emphasis on macOS and Linux respects `NO_COLOR` and is disabled when output is redirected.

[![Interactive report with a searchable table](assets/report.png)](https://xrs0.github.io/typewit/)

## See it in four rows

The demo includes two conflicts, one nested-style pointer escape and a missing field.

```text
typewit  ·  4 records  ·  2 paths  ·  2 conflicts

POINTER   OBSERVED TYPES             NULLS   FIRST LINES
/a~1b     string × 1  |  boolean × 1   1       1, 2
/price    number × 2  |  string × 1    1       1, 3
```

The first occurrence of each type determines the order. The first number for `/price` is on line 1, the first string on line 3. Nulls get their own count. Missing keys contribute only to the missing count.

## Extract a tiny example

```sh
typewit --demo --repro /price > pair.jsonl
```

In plain text mode, the report goes to stderr. Only the following records go to stdout.

```jsonl
{"price":0}
{"price":"x"}
```

The example keeps the requested path and the first two distinct non-null types. All values are invented. The result illustrates that type mismatch, without reproducing the entire dataset or guaranteeing the same failure in another tool.

**Key names are preserved.** They can contain identifying information. Review reports and examples before sharing them.

## Work with your data

```sh
typewit events.jsonl
gzip -dc events.jsonl.gz | typewit -
typewit --repro /order/total events.jsonl > example.jsonl
typewit --repro '/a~1b' events.jsonl
```

Flags come before the filename. Paths use JSON Pointer syntax. Use `~1` for a literal slash, `~0` for a tilde and `/` for an empty key at the root.

| Exit | Meaning |
| --- | --- |
| 0 | No conflicts, successful reproduction, help or demo |
| 1 | At least one conflict in scope, including JSON or HTML report mode |
| 2 | Invalid input, I/O error, size limit, bad pointer or requested path without a conflict |

## Scope and limits

- Input is UTF-8 JSON Lines. Blank lines, non-object roots and extra values on a line are errors. LF, CRLF and an unterminated final line work. Empty input contains zero records.
- Strings, numbers, booleans, objects and arrays are distinct. JSON numbers keep their original precision during decoding. Arrays are opaque. Two non-null types at a path constitute a conflict, even if both are intentional.
- Objects use Go's standard JSON decoder. For duplicate keys in the same object, later values take precedence. Counts represent the decoded object.
- Each physical line is limited to 8 MiB excluding LF or CRLF. Nested object fields are limited to 128 levels. At most 100,000 distinct pointers, 4 KiB per pointer and 32 MiB total pointer text are retained.
- Output is sorted by pointer. A malformed record stops processing before a reproduction is written.
