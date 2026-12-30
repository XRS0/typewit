package main

import (
	"bytes"
	"encoding/json"
	"io"
	"strings"
	"testing"
)

const nestedFixture = `{"user":{"x":7,"empty":null},"users":"hidden-example"}
{"user":{"x":null},"users":false}
{"user":{}}
{"user":null}
{}
{"user":{"x":"hidden-example"}}`

func TestFieldCoverage(t *testing.T) {
	p, err := analyze(strings.NewReader(nestedFixture))
	if err != nil {
		t.Fatal(err)
	}
	v, err := p.selectFields("/user", true)
	if err != nil {
		t.Fatal(err)
	}
	if v.matched != 3 || v.conflicts != 1 || len(v.paths) != 3 {
		t.Fatal(v)
	}
	html := v.web(false)
	if len(html.Rows) != 3 || html.Rows[1][1] != "null only" || html.Rows[1][3] != "5" || html.Rows[2][2] != "1" || html.Rows[2][3] != "3" {
		t.Fatal(html.Rows)
	}
	if _, err := p.selectFields("/us", true); err == nil {
		t.Fatal("partial prefix must not match")
	}
}

func TestJSONSampleAndScope(t *testing.T) {
	var out bytes.Buffer
	rc := run([]string{"--json", "--all", "--under", "/user", "--repro", "/user/x", "-"}, strings.NewReader(nestedFixture), &out, io.Discard)
	if rc != 0 || strings.Contains(out.String(), "hidden-example") {
		t.Fatal(rc, out.String())
	}
	var doc jsonReport
	if err := json.Unmarshal(out.Bytes(), &doc); err != nil {
		t.Fatal(err)
	}
	if doc.Schema != "typewit/v1" || doc.Records != 6 || doc.Paths != 3 || doc.Conflicts != 1 || len(doc.Fields) != 3 || len(doc.Example) != 2 {
		t.Fatal(out.String())
	}
	f := doc.Fields[2]
	if f.Pointer != "/user/x" || f.Present != 3 || f.FirstNull != 2 || f.Missing != 3 || f.Nulls != 1 || f.Types[1].First != 6 {
		t.Fatal(f)
	}
}

func TestScopedExit(t *testing.T) {
	for _, c := range []struct {
		args []string
		want int
	}{
		{[]string{"--all", "--under", "/user/empty", "-"}, 0},
		{[]string{"--json", "--under", "/user", "-"}, 1},
		{[]string{"--json", "--html", "-"}, 2},
		{[]string{"--under", "/user", "--repro", "/users", "-"}, 2},
		{[]string{"--under", "/missing", "-"}, 2},
		{[]string{"--under", "/bad~", "-"}, 2},
	} {
		var out bytes.Buffer
		rc := run(c.args, strings.NewReader(nestedFixture), &out, io.Discard)
		if rc != c.want || rc == 2 && out.Len() != 0 {
			t.Fatal(c.args, rc, out.String())
		}
	}
}

func TestEmptyJSONFieldsAreAnArray(t *testing.T) {
	var out bytes.Buffer
	if run([]string{"--json", "-"}, strings.NewReader("{}\n"), &out, io.Discard) != 0 || !strings.Contains(out.String(), `"fields":[]`) {
		t.Fatal(out.String())
	}
}
