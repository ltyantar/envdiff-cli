package main

import (
	"flag"
	"fmt"
	"io"
	"os"
)

const usageText = `usage: envdiff --left FILE --right FILE [--format text|json] [--fail-on-diff]

Compare two captured environment files and report added, removed, and changed keys.
`

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("envdiff", flag.ContinueOnError)
	fs.SetOutput(stderr)
	left := fs.String("left", "", "path to the left environment file")
	right := fs.String("right", "", "path to the right environment file")
	format := fs.String("format", "text", "output format: text or json")
	failOnDiff := fs.Bool("fail-on-diff", false, "exit 1 when the captures differ")
	fs.Usage = func() { fmt.Fprint(stderr, usageText) }

	if err := fs.Parse(args); err != nil {
		return 2
	}
	if *left == "" || *right == "" {
		fmt.Fprintln(stderr, "envdiff: --left and --right are required")
		fs.Usage()
		return 2
	}
	if *format != "text" && *format != "json" {
		fmt.Fprintf(stderr, "envdiff: unknown format %q\n", *format)
		return 2
	}

	leftValues, err := loadEnv(*left)
	if err != nil {
		fmt.Fprintf(stderr, "envdiff: %v\n", err)
		return 2
	}
	rightValues, err := loadEnv(*right)
	if err != nil {
		fmt.Fprintf(stderr, "envdiff: %v\n", err)
		return 2
	}

	res := Compare(leftValues, rightValues)
	if *format == "json" {
		err = WriteJSON(stdout, res)
	} else {
		err = WriteText(stdout, res)
	}
	if err != nil {
		fmt.Fprintf(stderr, "envdiff: %v\n", err)
		return 2
	}
	if *failOnDiff && !res.Empty() {
		return 1
	}
	return 0
}

func loadEnv(path string) (map[string]string, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	return ParseEnv(f)
}
