// Package main provides a utility to apply the ROT13 substitution cipher to a string.
package main

import (
	"flag"
	"fmt"
	"io"
	"os"
)

var exitFunc = os.Exit

// rot13 takes a string as input and applies the ROT13 cipher to all
// alphabetic characters, leaving non-alphabetic characters unchanged.
func rot13(s string) string {
	runes := []rune(s)

	for i, r := range runes {
		switch {
		case r >= 'a' && r <= 'z':
			runes[i] = 'a' + (r-'a'+13)%26
		case r >= 'A' && r <= 'Z':
			runes[i] = 'A' + (r-'A'+13)%26
		}
	}

	return string(runes)
}

// run executes the core parsing and outputs the ROT13 encoding.
func run(args []string, out io.Writer) int {
	fs := flag.NewFlagSet("rot13", flag.ContinueOnError)
	fs.SetOutput(out)

	input := fs.String("s", "", "string to encode/decode using ROT13")
	err := fs.Parse(args[1:])
	if err != nil {
		return 1
	}

	if *input == "" {
		fmt.Fprintln(out, "Usage:")
		fmt.Fprintln(out, "  ./rot13 -s \"text\"")
		return 1
	}

	output := rot13(*input)

	fmt.Fprintln(out, "Input:")
	fmt.Fprintln(out, *input)
	fmt.Fprintln(out)

	fmt.Fprintln(out, "ROT13:")
	fmt.Fprintln(out, output)
	return 0
}

// main is the entry point of the application. It parses the "-s" command-line
// flag to retrieve the input text and prints the ROT13 encoded/decoded output.
func main() {
	exitFunc(run(os.Args, os.Stdout))
}
