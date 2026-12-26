![Two tiny records expose a field with competing JSON types](assets/cover.webp)

# typewit

Find the one record where a number became a string. Turn a mixed field into two tiny synthetic records for a bug report.

**typewit** reads one JSON object per line, keeps type counts and reports the first line for each type. It can read a file or a pipe in a single pass.

![Two mixed JSON types reduced to a pair of synthetic records](assets/demo.gif)

[Open the interactive report](https://xrs0.github.io/typewit/) · [Download binaries](https://github.com/XRS0/typewit/releases/latest)

## Install

[Download a release binary](https://github.com/XRS0/typewit/releases/latest) or install with Go 1.23 or later.

```sh
go install github.com/XRS0/typewit@v0.2.0
typewit --demo
```

To build from a checkout, use `go build -o typewit .` and `./typewit --demo`.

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

The first occurrence of each type determines the order. The first number for `/price` is on line 1, the first string on line 3. Nulls get their own count. Missing keys contribute nothing.

## Extract a tiny example

```sh
typewit --demo --repro /price > pair.jsonl
```

The report goes to stderr. Only the following records go to stdout.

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
| 1 | At least one conflict in ordinary report mode |
| 2 | Invalid input, I/O error, size limit, bad pointer or requested path without a conflict |

## Scope and limits

- Input is UTF-8 JSON Lines. Blank lines, non-object roots and extra values on a line are errors. LF, CRLF and an unterminated final line work. Empty input contains zero records.
- Strings, numbers, booleans, objects and arrays are distinct. JSON numbers keep their original precision during decoding. Arrays are opaque. Two non-null types at a path constitute a conflict, even if both are intentional.
- Objects use Go's standard JSON decoder. For duplicate keys in the same object, later values take precedence. Counts represent the decoded object.
- Each physical line is limited to 8 MiB excluding LF or CRLF. Nested object fields are limited to 128 levels. At most 100,000 distinct pointers, 4 KiB per pointer and 32 MiB total pointer text are retained.
- Output is sorted by pointer. A malformed record stops processing before a reproduction is written.
