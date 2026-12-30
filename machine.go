package main

import (
	"encoding/json"
	"io"
	"strings"
)

// Keep numeric counts typed and pointer text intact for programmatic use.
// Examples come exclusively from the synthetic encoder in report.go.
type fieldInfo struct {
	Pointer   string     `json:"pointer"`
	Present   int        `json:"present"`
	Missing   int        `json:"missing"`
	Nulls     int        `json:"nulls"`
	FirstNull int        `json:"first_null,omitempty"`
	Conflict  bool       `json:"conflict"`
	Types     []observed `json:"types"`
}

type observed struct {
	Kind  string `json:"type"`
	Total int    `json:"count"`
	First int    `json:"first_line"`
}

type jsonReport struct {
	Schema    string            `json:"schema"`
	Demo      bool              `json:"demo"`
	All       bool              `json:"all"`
	Scope     string            `json:"scope,omitempty"`
	Records   int               `json:"records"`
	Paths     int               `json:"paths"`
	Conflicts int               `json:"conflicts"`
	Fields    []fieldInfo       `json:"fields"`
	Example   []json.RawMessage `json:"example,omitempty"`
}

func (v fieldSelection) json(out io.Writer, demo bool, sample string) error {
	doc := jsonReport{Schema: "typewit/v1", Demo: demo, All: v.all, Scope: v.scope, Records: v.rows, Paths: v.matched, Conflicts: v.conflicts, Fields: make([]fieldInfo, 0, len(v.paths))}
	for _, path := range v.paths {
		f := v.fields[path]
		present := f.present()
		list := f.types()
		item := fieldInfo{Pointer: path, Present: present, Missing: v.rows - present, Nulls: f[null].total, FirstNull: f[null].first, Conflict: len(list) > 1, Types: make([]observed, 0, len(list))}
		for _, k := range list {
			item.Types = append(item.Types, observed{Kind: kinds[k], Total: f[k].total, First: f[k].first})
		}
		doc.Fields = append(doc.Fields, item)
	}
	if sample != "" {
		for _, record := range strings.Split(strings.TrimSuffix(sample, "\n"), "\n") {
			doc.Example = append(doc.Example, json.RawMessage(record))
		}
	}
	return json.NewEncoder(out).Encode(doc)
}
