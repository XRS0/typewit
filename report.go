package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"strconv"
	"strings"
	"text/tabwriter"
	"unicode"
)

func parsePointer(pointer string) ([]string, error) {
	if !strings.HasPrefix(pointer, "/") {
		return nil, fmt.Errorf("expected a field pointer starting with /")
	}
	parts := strings.Split(pointer[1:], "/")
	for i, s := range parts {
		for j := 0; j < len(s); j++ {
			if s[j] == '~' {
				j++
				if j == len(s) || (s[j] != '0' && s[j] != '1') {
					return nil, fmt.Errorf("invalid JSON Pointer escape, use ~0 or ~1")
				}
			}
		}
		parts[i] = strings.ReplaceAll(strings.ReplaceAll(s, "~1", "/"), "~0", "~")
	}
	return parts, nil
}

func printable(path string) string {
	for _, r := range path {
		if !unicode.IsPrint(r) {
			return strconv.Quote(path)
		}
	}
	return path
}

func (v fieldSelection) columns() []string {
	fields := []string{"Pointer", "Observed types", "Nulls"}
	if v.all {
		fields = append(fields, "Missing")
	}
	return append(fields, "First lines")
}

func (v fieldSelection) cells(path string) []string {
	f := v.fields[path]
	var counts, lines []string
	for _, k := range f.types() {
		counts = append(counts, fmt.Sprintf("%s × %d", kinds[k], f[k].total))
		lines = append(lines, strconv.Itoa(f[k].first))
	}
	if len(counts) == 0 {
		counts = []string{"null only"}
		lines = []string{"—"}
	}
	cells := []string{printable(path), strings.Join(counts, "  |  "), strconv.Itoa(f[null].total)}
	if v.all {
		cells = append(cells, strconv.Itoa(v.rows-f.present()))
	}
	return append(cells, strings.Join(lines, ", "))
}

func label(n int, noun string) string {
	if n != 1 {
		noun += "s"
	}
	return strconv.Itoa(n) + " " + noun
}

func (v fieldSelection) web(demo bool) webReport {
	report := webReport{Tool: "typewit", Title: "Type conflicts", Demo: demo,
		Context: label(v.rows, "record") + "  ·  " + label(v.matched, "path"),
		Summary: label(v.conflicts, "conflicting path"), Columns: v.columns()}
	if v.all {
		report.Title = "Field profile"
	}
	if v.scope != "" {
		report.Context += "  ·  under " + printable(v.scope)
	}

	for _, path := range v.paths {
		report.Rows = append(report.Rows, v.cells(path))
	}
	return report
}

func (v fieldSelection) render(out io.Writer) error {
	style := terminalStyle(out)
	report := bufio.NewWriter(out)
	dot := "  " + style.gray + "·" + style.reset + "  "
	fmt.Fprint(report, style.bold, "typewit", style.reset, dot, label(v.rows, "record"), dot, label(v.matched, "path"), dot, style.bold, label(v.conflicts, "conflict"), style.reset)
	if v.scope != "" {
		fmt.Fprintf(report, "%sunder %s", dot, printable(v.scope))
	}
	fmt.Fprintln(report)
	if len(v.paths) > 0 {
		// Keep ANSI spans outside the measured columns.
		fmt.Fprint(report, "\n", style.gray)
		tab := tabwriter.NewWriter(report, 0, 0, 3, ' ', 0)
		fmt.Fprintln(tab, strings.ToUpper(strings.Join(v.columns(), "\t"))+style.reset)
		for _, path := range v.paths {
			fmt.Fprintln(tab, strings.Join(v.cells(path), "\t"))
		}
		if err := tab.Flush(); err != nil {
			return err
		}
	}
	return report.Flush()
}

func sample(k kind) any {
	switch k {
	case number:
		return 0
	case text:
		return "x"
	case boolean:
		return true
	case object:
		return map[string]any{}
	case array:
		return []any{}
	default:
		return nil
	}
}

func (p *profile) reproduce(out io.Writer, path string) error {
	parts, err := parsePointer(path)
	if err != nil {
		return err
	}
	f := p.fields[path]
	if f == nil {
		return fmt.Errorf("unknown pointer %s", printable(path))
	}
	list := f.types()
	if len(list) < 2 {
		return fmt.Errorf("no type conflict at %s", printable(path))
	}
	enc := json.NewEncoder(out)
	for _, k := range list[:2] {
		v := sample(k)
		for i := len(parts) - 1; i >= 0; i-- {
			v = map[string]any{parts[i]: v}
		}
		if err := enc.Encode(v); err != nil {
			return err
		}
	}
	return nil
}
