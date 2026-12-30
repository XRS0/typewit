// Command typewit finds mixed JSON field types and makes synthetic witnesses.
package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"strings"
)

const usage = `typewit — find mixed field types in JSON Lines

Usage:
  typewit events.jsonl
  typewit --all [--under /order] events.jsonl
  typewit --json events.jsonl
  typewit -                         Read stdin
  typewit --repro /price events.jsonl
  typewit --demo [--repro /a~1b]
  typewit --demo --html --repro /price > report.html

Flags precede the input. --repro writes two synthetic JSON objects to
stdout, keeping only the requested key path. The report goes to stderr.
--html sends the report and any requested sample to stdout as one HTML file.
--all includes stable and null-only fields, with missing counts.
--under selects one JSON Pointer and its descendants, including for exit codes.
--json writes one structured report with any requested example included.
Use --html and --json separately.
Exit: 0 clean or successful demo/repro, 1 conflicts, 2 error.
`

const demoData = `{"price":19,"a/b":"A"}
{"price":null,"a/b":true}
{"price":"free","a/b":null}
{"price":26}
`

func run(args []string, stdin io.Reader, out, errOut io.Writer) int {
	fs := flag.NewFlagSet("typewit", flag.ContinueOnError)
	fs.SetOutput(errOut)
	fs.Usage = func() { fmt.Fprint(errOut, usage) }
	html := fs.Bool("html", false, "write a standalone HTML report to stdout")
	demo := fs.Bool("demo", false, "use four built-in records")
	machine := fs.Bool("json", false, "write one structured JSON report")
	all := fs.Bool("all", false, "include stable fields and absence counts")
	var scope string
	fs.Func("under", "restrict the report to a pointer and descendants", func(s string) error {
		if scope != "" {
			return errors.New("provide only one scope")
		}
		if _, err := parsePointer(s); err != nil {
			return err
		}
		scope = s
		return nil
	})
	var path string
	fs.Func("repro", "JSON Pointer for the synthetic records", func(s string) error {
		if path != "" {
			return fmt.Errorf("provide only one pointer")
		}
		if _, err := parsePointer(s); err != nil {
			return err
		}
		path = s
		return nil
	})
	if err := fs.Parse(args); err != nil {
		if err == flag.ErrHelp {
			return 0
		}
		return 2
	}
	if (*demo && fs.NArg() != 0) || (!*demo && fs.NArg() != 1) {
		fs.Usage()
		return 2
	}
	fail := func(err error) int { fmt.Fprintln(errOut, "typewit:", err); return 2 }
	if *machine && *html {
		return fail(errors.New("--json and --html require separate invocations"))
	}
	if path != "" && !inScope(path, scope) {
		return fail(errors.New("the --repro pointer must be inside --under"))
	}
	src := stdin
	if *demo {
		src = strings.NewReader(demoData)
	} else if fs.Arg(0) != "-" {
		f, err := os.Open(fs.Arg(0))
		if err != nil {
			return fail(err)
		}
		defer f.Close()
		src = f
	}

	stats, err := analyze(src)
	if err != nil {
		return fail(err)
	}
	selection, err := stats.selectFields(scope, *all)
	if err != nil {
		return fail(err)
	}
	var sample strings.Builder
	if path != "" {
		if err := stats.reproduce(&sample, path); err != nil {
			return fail(err)
		}
	}
	switch {
	case *html:
		report := selection.web(*demo)
		report.Sample = strings.TrimSuffix(sample.String(), "\n")
		err = writeHTML(out, report)
	case *machine:
		err = selection.json(out, *demo, sample.String())
	default:
		dest := out
		if path != "" {
			dest = errOut
		}
		err = selection.render(dest)
		if err == nil && path != "" {
			_, err = io.WriteString(out, sample.String())
		}
	}
	if err != nil {
		return fail(err)
	}
	if selection.conflicts > 0 && !*demo && path == "" {
		return 1
	}
	return 0
}

func main() { os.Exit(run(os.Args[1:], os.Stdin, os.Stdout, os.Stderr)) }
