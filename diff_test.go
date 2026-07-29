package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestParseEnvSkipsCommentsAndBlanks(t *testing.T) {
	input := "# dns capture\n\nA=1\nexport B=2\nC = 3 \n"
	got, err := ParseEnv(strings.NewReader(input))
	if err != nil {
		t.Fatalf("ParseEnv: %v", err)
	}
	want := map[string]string{"A": "1", "B": "2", "C": "3"}
	if len(got) != len(want) {
		t.Fatalf("got %d keys, want %d", len(got), len(want))
	}
	for k, v := range want {
		if got[k] != v {
			t.Errorf("%s = %q, want %q", k, got[k], v)
		}
	}
}

func TestParseEnvStripsQuotes(t *testing.T) {
	got, err := ParseEnv(strings.NewReader("A=\"one\"\nB='two'\nC=three\n"))
	if err != nil {
		t.Fatalf("ParseEnv: %v", err)
	}
	if got["A"] != "one" || got["B"] != "two" || got["C"] != "three" {
		t.Fatalf("unexpected values: %#v", got)
	}
}

func TestParseEnvRejectsMalformedLine(t *testing.T) {
	if _, err := ParseEnv(strings.NewReader("A=1\nBROKEN\n")); err == nil {
		t.Fatal("expected error for line without '='")
	}
}

func TestCompareCategories(t *testing.T) {
	left := map[string]string{"A": "1", "B": "2", "C": "3"}
	right := map[string]string{"B": "2", "C": "9", "D": "4"}
	res := Compare(left, right)
	if len(res.OnlyLeft) != 1 || res.OnlyLeft[0].Key != "A" {
		t.Fatalf("only left = %#v", res.OnlyLeft)
	}
	if len(res.OnlyRight) != 1 || res.OnlyRight[0].Key != "D" {
		t.Fatalf("only right = %#v", res.OnlyRight)
	}
	if len(res.Changed) != 1 || res.Changed[0].Key != "C" || res.Changed[0].Left != "3" || res.Changed[0].Right != "9" {
		t.Fatalf("changed = %#v", res.Changed)
	}
}

func TestCompareEmpty(t *testing.T) {
	res := Compare(map[string]string{"A": "1"}, map[string]string{"A": "1"})
	if !res.Empty() {
		t.Fatalf("expected empty result, got %#v", res)
	}
}

func TestWriteText(t *testing.T) {
	var buf bytes.Buffer
	res := Compare(map[string]string{"A": "1"}, map[string]string{"B": "2"})
	if err := WriteText(&buf, res); err != nil {
		t.Fatalf("WriteText: %v", err)
	}
	out := buf.String()
	for _, want := range []string{"only in left (1)", "- A=1", "only in right (1)", "+ B=2", "0 changed, 1 removed, 1 added"} {
		if !strings.Contains(out, want) {
			t.Errorf("output missing %q:\n%s", want, out)
		}
	}
}

func TestWriteJSON(t *testing.T) {
	var buf bytes.Buffer
	res := Compare(map[string]string{"A": "1"}, map[string]string{"B": "2"})
	if err := WriteJSON(&buf, res); err != nil {
		t.Fatalf("WriteJSON: %v", err)
	}
	var decoded Result
	if err := json.Unmarshal(buf.Bytes(), &decoded); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if len(decoded.OnlyLeft) != 1 || len(decoded.OnlyRight) != 1 {
		t.Fatalf("decoded = %#v", decoded)
	}
}

func TestRunComparesFiles(t *testing.T) {
	dir := t.TempDir()
	left := writeCapture(t, dir, "a.env", "A=1\nB=2\n")
	right := writeCapture(t, dir, "b.env", "B=3\nC=4\n")
	var out, errBuf bytes.Buffer
	code := run([]string{"--left", left, "--right", right, "--format", "json"}, &out, &errBuf)
	if code != 0 {
		t.Fatalf("exit = %d, stderr = %s", code, errBuf.String())
	}
	var res Result
	if err := json.Unmarshal(out.Bytes(), &res); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if len(res.OnlyLeft) != 1 || res.OnlyLeft[0].Key != "A" {
		t.Fatalf("only left = %#v", res.OnlyLeft)
	}
	if len(res.OnlyRight) != 1 || res.OnlyRight[0].Key != "C" {
		t.Fatalf("only right = %#v", res.OnlyRight)
	}
	if len(res.Changed) != 1 || res.Changed[0].Key != "B" {
		t.Fatalf("changed = %#v", res.Changed)
	}
}

func TestRunRequiresBothFiles(t *testing.T) {
	var out, errBuf bytes.Buffer
	if code := run([]string{"--left", "a.env"}, &out, &errBuf); code != 2 {
		t.Fatalf("exit = %d, want 2", code)
	}
}

func TestRunRejectsUnknownFormat(t *testing.T) {
	dir := t.TempDir()
	left := writeCapture(t, dir, "a.env", "A=1\n")
	right := writeCapture(t, dir, "b.env", "A=1\n")
	var out, errBuf bytes.Buffer
	if code := run([]string{"--left", left, "--right", right, "--format", "xml"}, &out, &errBuf); code != 2 {
		t.Fatalf("exit = %d, want 2", code)
	}
}

func TestRunFailOnDiff(t *testing.T) {
	dir := t.TempDir()
	left := writeCapture(t, dir, "a.env", "A=1\n")
	right := writeCapture(t, dir, "b.env", "A=2\n")
	var out, errBuf bytes.Buffer
	if code := run([]string{"--left", left, "--right", right, "--fail-on-diff"}, &out, &errBuf); code != 1 {
		t.Fatalf("exit = %d, want 1", code)
	}
}

func writeCapture(t *testing.T, dir, name, body string) string {
	t.Helper()
	path := filepath.Join(dir, name)
	if err := os.WriteFile(path, []byte(body), 0o600); err != nil {
		t.Fatalf("write %s: %v", name, err)
	}
	return path
}
