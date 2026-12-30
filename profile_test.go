package main

import (
	"bytes"
	"fmt"
	"io"
	"reflect"
	"strings"
	"testing"
)

func TestCountsAndPointers(t *testing.T) {
	data := `{"price":1.25,"a/b":{"~k":false},"items":[0,"a"]}
{"price":null,"a/b":{"~k":0},"items":[]}
{"price":"free","nullable":null}
{"price":1e999,"nullable":true}`
	p, err := analyze(strings.NewReader(data))
	if err != nil {
		t.Fatal(err)
	}
	selection, err := p.selectFields("", false)
	if err != nil {
		t.Fatal(err)
	}
	if got := selection.paths; !reflect.DeepEqual(got, []string{"/a~1b/~0k", "/price"}) {
		t.Fatal(got)
	}
	f := p.fields["/price"]
	if f[number] != (count{2, 1}) || f[text] != (count{1, 3}) || f[null] != (count{1, 2}) {
		t.Fatalf("incorrect frequencies: %v", *f)
	}
	if p.fields["/nullable"][null].total != 1 {
		t.Fatal("missing keys counted as null")
	}
	if len(p.fields) != 5 {
		t.Fatalf("expected 5 pointers, got %d", len(p.fields))
	}
}

func TestRepro(t *testing.T) {
	cases := []struct{ input, path, want string }{
		{`{"price":12,"private":"secret"}
{"price":"secret"}`, "/price", "{\"price\":0}\n{\"price\":\"x\"}\n"},
		{`{"a/b":{"~1":null}}
{"a/b":{"~1":[1]}}
{"a/b":{"~1":{"name":1}}}`, "/a~1b/~01", "{\"a/b\":{\"~1\":[]}}\n{\"a/b\":{\"~1\":{}}}\n"},
		{`{"":true}
{"":7}`, "/", "{\"\":true}\n{\"\":0}\n"},
	}
	for _, c := range cases {
		var stdout, stderr bytes.Buffer
		rc := run([]string{"--repro", c.path, "-"}, strings.NewReader(c.input), &stdout, &stderr)
		if rc != 0 || stdout.String() != c.want || !strings.Contains(stderr.String(), "FIRST LINES") {
			t.Fatalf("%s exit %d: %s %s", c.path, rc, stdout.String(), stderr.String())
		}
	}
}

func TestInvalidInputs(t *testing.T) {
	for _, line := range []string{"{", "{} {}", "{}x", "[]", "null", "1", "\t", string([]byte{0xff})} {
		_, err := analyze(strings.NewReader("{}\r\n" + line + "\n"))
		if err == nil || !strings.Contains(err.Error(), "line 2:") {
			t.Errorf("%q: %v", line, err)
		}
	}
	for _, pointer := range []string{"", "x", "/a~2", "/trailing~"} {
		if _, err := parsePointer(pointer); err == nil {
			t.Errorf("accepted %q", pointer)
		}
	}
}

func TestExitCodesAndNoPartialOutput(t *testing.T) {
	for _, c := range []struct {
		args []string
		data string
		rc   int
	}{
		{[]string{"-"}, "{}\n", 0},
		{[]string{"-"}, demoData, 1},
		{[]string{"--demo"}, "", 0},
		{[]string{"--repro", "/price", "-"}, demoData + "broken", 2},
		{[]string{"--repro", "/other", "-"}, demoData, 2},
		{[]string{"--repro", "/x", "-"}, `{"x":true}`, 2},
	} {
		var out bytes.Buffer
		got := run(c.args, strings.NewReader(c.data), &out, io.Discard)
		if got != c.rc || (got == 2 && out.Len() != 0) {
			t.Errorf("%s: got %d %q", fmt.Sprint(c.args), got, out.String())
		}
	}
}

func TestLineLimit(t *testing.T) {
	line := "{}" + strings.Repeat(" ", maxLine-2)
	for _, suffix := range []string{"", "\n", "\r\n"} {
		if _, err := analyze(strings.NewReader(line + suffix)); err != nil {
			t.Error(err)
		}
	}
	if _, err := analyze(strings.NewReader(line + " ")); err == nil || !strings.Contains(err.Error(), "8 MiB") {
		t.Error(err)
	}
}

func TestConflictReportRows(t *testing.T) {
	p, err := analyze(strings.NewReader(demoData))
	if err != nil {
		t.Fatal(err)
	}
	selection, err := p.selectFields("", false)
	if err != nil {
		t.Fatal(err)
	}
	report := selection.web(true)
	if !report.Demo || len(report.Rows) != 2 || report.Sample != "" {
		t.Fatalf("unexpected report %+v", report)
	}
	if got := report.Rows[1]; !reflect.DeepEqual(got, []string{"/price", "number × 2  |  string × 1", "1", "1, 3"}) {
		t.Errorf("wrong price details: %q", got)
	}
}

func TestReproHTMLIsOneDocument(t *testing.T) {
	t.Setenv("TERM", "xterm-256color")
	var out, diagnostics bytes.Buffer
	rc := run([]string{"--html", "--repro", "/price", "-"}, strings.NewReader(strings.ReplaceAll(demoData, "free", "never-include-this-record-value")), &out, &diagnostics)
	if rc != 0 || diagnostics.Len() != 0 {
		t.Fatalf("exit %d: %s", rc, diagnostics.String())
	}
	doc := strings.ToLower(out.String())
	if !strings.Contains(doc, "<html") || !strings.HasSuffix(strings.TrimSpace(doc), "</html>") || strings.Contains(doc, "\x1b") || strings.Contains(doc, "never-include-this-record-value") {
		t.Fatal("expected a single plain HTML report without original values")
	}
}
