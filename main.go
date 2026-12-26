// Command typewit finds mixed JSON field types and makes synthetic witnesses.
package main

import (
	"flag"
	"fmt"
	"io"
	"os"
	"strings"
)

const usage = `typewit — find mixed field types in JSON Lines

Usage:
  typewit events.jsonl
  typewit -                         Read stdin
  typewit --repro /price events.jsonl
  typewit --demo [--repro /a~1b]
  typewit --demo --html --repro /price > report.html

Flags precede the input. --repro writes two synthetic JSON objects to
stdout, keeping only the requested key path. The report goes to stderr.
--html sends the report and any requested sample to stdout as one HTML file.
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
	conflicts := stats.conflicts()
	if *html {
		report := stats.web(conflicts, *demo)
		if path != "" {
			var sample strings.Builder
			if err := stats.reproduce(&sample, path); err != nil {
				return fail(err)
			}
			report.Sample = strings.TrimSuffix(sample.String(), "\n")
		}
		if err := writeHTML(out, report); err != nil {
			return fail(err)
		}
	} else {
		dest := out
		if path != "" {
			dest = errOut
		}
		if err := stats.render(dest, conflicts); err != nil {
			return fail(err)
		}
		if path != "" {
			if err := stats.reproduce(out, path); err != nil {
				return fail(err)
			}
		}
	}
	if path != "" {
		return 0
	}
	if len(conflicts) > 0 && !*demo {
		return 1
	}
	return 0
}

func main() { os.Exit(run(os.Args[1:], os.Stdin, os.Stdout, os.Stderr)) }
