// Package main provides a utility to convert strings into their Unicode escape sequences.
package main

import (
	"flag"
	"fmt"
	"io"
	"os"
)

var exitFunc = os.Exit

// unicodeEscape takes a string and converts every character into a Unicode
// escape sequence format (\uXXXX).
func unicodeEscape(s string) string {
	out := ""
	for _, r := range s {
		out += fmt.Sprintf("\\u%04x", r)
	}
	return out
}

// run parsing and unicode escape encoding
func run(args []string, out io.Writer) int {
	fs := flag.NewFlagSet("unicodeescape", flag.ContinueOnError)
	fs.SetOutput(out)

	input := fs.String("s", "", "string to convert to Unicode escapes")
	err := fs.Parse(args[1:])
	if err != nil {
		return 1
	}

	if *input == "" {
		fmt.Fprintln(out, "Usage:")
		fmt.Fprintln(out, "  ./unicodeescape -s \"text to encode\"")
		return 1
	}

	fmt.Fprintln(out, "Input:")
	fmt.Fprintln(out, *input)
	fmt.Fprintln(out)

	fmt.Fprintln(out, "Unicode Escaped:")
	fmt.Fprintln(out, unicodeEscape(*input))
	return 0
}

// main is the entry point of the application. It reads the "-s" command-line
// flag and outputs the Unicode escaped equivalent of the provided text.
func main() {
	exitFunc(run(os.Args, os.Stdout))
}
