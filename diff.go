package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"sort"
	"strings"
)

// Entry is a single key/value pair from an environment capture.
type Entry struct {
	Key   string `json:"key"`
	Value string `json:"value"`
}

// Change records a key present in both captures with different values.
type Change struct {
	Key   string `json:"key"`
	Left  string `json:"left"`
	Right string `json:"right"`
}

// Result holds the three categories of difference between two captures.
type Result struct {
	OnlyLeft  []Entry  `json:"only_left"`
	OnlyRight []Entry  `json:"only_right"`
	Changed   []Change `json:"changed"`
}

// Empty reports whether the two captures are identical.
func (r Result) Empty() bool {
	return len(r.OnlyLeft) == 0 && len(r.OnlyRight) == 0 && len(r.Changed) == 0
}

// ParseEnv reads KEY=VALUE lines, skipping blanks and # comments.
func ParseEnv(r io.Reader) (map[string]string, error) {
	values := make(map[string]string)
	scanner := bufio.NewScanner(r)
	scanner.Buffer(make([]byte, 0, 64*1024), 1024*1024)
	line := 0
	for scanner.Scan() {
		line++
		text := strings.TrimSpace(scanner.Text())
		if text == "" || strings.HasPrefix(text, "#") {
			continue
		}
		text = strings.TrimPrefix(text, "export ")
		key, value, ok := strings.Cut(text, "=")
		if !ok {
			return nil, fmt.Errorf("line %d: missing '=' in %q", line, text)
		}
		key = strings.TrimSpace(key)
		if key == "" {
			return nil, fmt.Errorf("line %d: empty key", line)
		}
		values[key] = unquote(strings.TrimSpace(value))
	}
	if err := scanner.Err(); err != nil {
		return nil, err
	}
	return values, nil
}

func unquote(v string) string {
	if len(v) >= 2 {
		first, last := v[0], v[len(v)-1]
		if (first == '"' && last == '"') || (first == '\'' && last == '\'') {
			return v[1 : len(v)-1]
		}
	}
	return v
}

// Compare builds a Result from two parsed captures.
func Compare(left, right map[string]string) Result {
	res := Result{OnlyLeft: []Entry{}, OnlyRight: []Entry{}, Changed: []Change{}}
	for key, value := range left {
		other, ok := right[key]
		switch {
		case !ok:
			res.OnlyLeft = append(res.OnlyLeft, Entry{Key: key, Value: value})
		case other != value:
			res.Changed = append(res.Changed, Change{Key: key, Left: value, Right: other})
		}
	}
	for key, value := range right {
		if _, ok := left[key]; !ok {
			res.OnlyRight = append(res.OnlyRight, Entry{Key: key, Value: value})
		}
	}
	sortEntries(res.OnlyLeft)
	sortEntries(res.OnlyRight)
	sort.Slice(res.Changed, func(i, j int) bool { return res.Changed[i].Key < res.Changed[j].Key })
	return res
}

func sortEntries(entries []Entry) {
	sort.Slice(entries, func(i, j int) bool { return entries[i].Key < entries[j].Key })
}

// WriteText renders a Result in the human readable format.
func WriteText(w io.Writer, res Result) error {
	if res.Empty() {
		_, err := fmt.Fprintln(w, "no differences")
		return err
	}
	if len(res.OnlyLeft) > 0 {
		fmt.Fprintf(w, "only in left (%d)\n", len(res.OnlyLeft))
		for _, e := range res.OnlyLeft {
			fmt.Fprintf(w, "  - %s=%s\n", e.Key, e.Value)
		}
	}
	if len(res.OnlyRight) > 0 {
		fmt.Fprintf(w, "only in right (%d)\n", len(res.OnlyRight))
		for _, e := range res.OnlyRight {
			fmt.Fprintf(w, "  + %s=%s\n", e.Key, e.Value)
		}
	}
	if len(res.Changed) > 0 {
		fmt.Fprintf(w, "changed (%d)\n", len(res.Changed))
		for _, c := range res.Changed {
			fmt.Fprintf(w, "  ~ %s: %s -> %s\n", c.Key, c.Left, c.Right)
		}
	}
	_, err := fmt.Fprintf(w, "%d changed, %d removed, %d added\n", len(res.Changed), len(res.OnlyLeft), len(res.OnlyRight))
	return err
}

// WriteJSON renders a Result as indented JSON.
func WriteJSON(w io.Writer, res Result) error {
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	return enc.Encode(res)
}
