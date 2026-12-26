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

func (p *profile) render(out io.Writer, paths []string) error {
	report := bufio.NewWriter(out)
	fmt.Fprintf(report, "typewit  ·  %d records  ·  %d paths  ·  %d conflicts\n", p.rows, len(p.fields), len(paths))
	if len(paths) > 0 {
		tab := tabwriter.NewWriter(report, 0, 0, 3, ' ', 0)
		fmt.Fprintln(tab, "\nPOINTER\tOBSERVED TYPES\tNULLS\tFIRST LINES")
		for _, path := range paths {
			f := p.fields[path]
			var counts, lines []string
			for _, k := range f.types() {
				counts = append(counts, fmt.Sprintf("%s × %d", kinds[k], f[k].total))
				lines = append(lines, strconv.Itoa(f[k].first))
			}
			fmt.Fprintf(tab, "%s\t%s\t%d\t%s\n", printable(path), strings.Join(counts, "  |  "), f[null].total, strings.Join(lines, ", "))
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
