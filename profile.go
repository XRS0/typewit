package main

import (
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"sort"
	"strings"
	"unicode/utf8"
)

const (
	maxLine         = 8 << 20
	maxDepth        = 128
	maxPaths        = 100000
	maxPointerBytes = 4096
	maxPathStorage  = 32 << 20
)

type kind uint8

const (
	number kind = iota
	text
	boolean
	object
	array
	null
)

var kinds = [...]string{"number", "string", "boolean", "object", "array", "null"}

type count struct{ total, first int }
type field [null + 1]count

type profile struct {
	rows      int
	pathBytes int
	fields    map[string]*field
}

// Order by first appearance so the report and --repro agree on the pair.
func (f *field) types() []kind {
	var list []kind
	for k := number; k < null; k++ {
		if f[k].total > 0 {
			list = append(list, k)
		}
	}
	sort.Slice(list, func(i, j int) bool { return f[list[i]].first < f[list[j]].first })
	return list
}

func (p *profile) conflicts() []string {
	var result []string
	for path, f := range p.fields {
		if len(f.types()) >= 2 {
			result = append(result, path)
		}
	}
	sort.Strings(result)
	return result
}

func classify(v any) kind {
	switch v.(type) {
	case json.Number:
		return number
	case string:
		return text
	case bool:
		return boolean
	case map[string]any:
		return object
	case []any:
		return array
	default:
		return null
	}
}

func escape(s string) string {
	return strings.ReplaceAll(strings.ReplaceAll(s, "~", "~0"), "/", "~1")
}

func (p *profile) add(obj map[string]any, prefix string, depth int) error {
	for key, value := range obj {
		if depth > maxDepth {
			return fmt.Errorf("object depth exceeds %d", maxDepth)
		}
		path := prefix + "/" + escape(key)
		if len(path) > maxPointerBytes {
			return fmt.Errorf("pointer exceeds %d bytes", maxPointerBytes)
		}
		f := p.fields[path]
		if f == nil {
			if len(p.fields) >= maxPaths {
				return fmt.Errorf("more than %d distinct paths", maxPaths)
			}
			p.pathBytes += len(path)
			if p.pathBytes > maxPathStorage {
				return fmt.Errorf("distinct pointers exceed 32 MiB")
			}
			f = &field{}
			p.fields[path] = f
		}
		c := &f[classify(value)]
		if c.total == 0 {
			c.first = p.rows
		}
		c.total++
		if nested, ok := value.(map[string]any); ok {
			if err := p.add(nested, path, depth+1); err != nil {
				return err
			}
		}
	}
	return nil
}

func (p *profile) readObject(line []byte) error {
	if !utf8.Valid(line) {
		return fmt.Errorf("invalid UTF-8")
	}
	d := json.NewDecoder(bytes.NewReader(line))
	d.UseNumber()
	var v any
	if err := d.Decode(&v); err != nil {
		return fmt.Errorf("invalid JSON near byte %d", errorOffset(err, len(line)))
	}
	if len(bytes.Trim(line[d.InputOffset():], " \t\r\n")) != 0 {
		return fmt.Errorf("expected exactly one JSON value")
	}
	root, ok := v.(map[string]any)
	if !ok {
		return fmt.Errorf("expected a JSON object")
	}
	return p.add(root, "", 1)
}

func errorOffset(err error, n int) int {
	if se, ok := err.(*json.SyntaxError); ok {
		return int(se.Offset)
	}
	return n + 1
}

func analyze(src io.Reader) (*profile, error) {
	p := &profile{fields: make(map[string]*field)}
	// Two spare bytes allow an exactly 8 MiB payload followed by CRLF.
	r := bufio.NewReaderSize(src, maxLine+2)
	for {
		line, err := r.ReadSlice('\n')
		if err == io.EOF && len(line) == 0 {
			break
		}
		p.rows++
		if len(line) > 0 && line[len(line)-1] == '\n' {
			line = bytes.TrimSuffix(line[:len(line)-1], []byte{'\r'})
		}
		if err == bufio.ErrBufferFull || len(line) > maxLine {
			return nil, fmt.Errorf("line %d: exceeds 8 MiB", p.rows)
		}
		if err != nil && err != io.EOF {
			return nil, fmt.Errorf("line %d: %w", p.rows, err)
		}
		if problem := p.readObject(line); problem != nil {
			return nil, fmt.Errorf("line %d: %w", p.rows, problem)
		}
		if err == io.EOF {
			break
		}
	}
	return p, nil
}
