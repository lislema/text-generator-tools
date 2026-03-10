// Package main provides a utility to convert a given string into its HTML entity representation.
package main

import (
	"flag"
	"fmt"
	"io"
	"os"
)

var exitFunc = os.Exit

// htmlEntities converts each character of the input string to its corresponding
// HTML entity format (&#<decimal_value>;).
func htmlEntities(s string) string {
	out := ""
	for _, r := range s {
		out += fmt.Sprintf("&#%d;", r)
	}
	return out
}

// run parses args and flags, executing the main HTML entities conversion.
func run(args []string, out io.Writer) int {
	fs := flag.NewFlagSet("htmlentities", flag.ContinueOnError)
	fs.SetOutput(out)

	input := fs.String("s", "", "string to convert to HTML entities")
	err := fs.Parse(args[1:])
	if err != nil {
		return 1
	}

	if *input == "" {
		fmt.Fprintln(out, "Usage:")
		fmt.Fprintln(out, "  ./htmlentities -s \"text to encode\"")
		return 1
	}

	fmt.Fprintln(out, "Input:")
	fmt.Fprintln(out, *input)
	fmt.Fprintln(out)

	fmt.Fprintln(out, "HTML Entities:")
	fmt.Fprintln(out, htmlEntities(*input))
	return 0
}

// main is the entry point of the application. It parses the "-s" command-line flag
// to retrieve the input string and outputs its HTML-escaped equivalent.
func main() {
	exitFunc(run(os.Args, os.Stdout))
}
