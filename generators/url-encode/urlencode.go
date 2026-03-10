// Package main provides a utility to apply URL encoding to a given string.
package main

import (
	"flag"
	"fmt"
	"io"
	"net/url"
	"os"
)

var exitFunc = os.Exit

// run parsing and URL encoding
func run(args []string, out io.Writer) int {
	fs := flag.NewFlagSet("urlencode", flag.ContinueOnError)
	fs.SetOutput(out)

	input := fs.String("s", "", "string to URL encode")
	err := fs.Parse(args[1:])
	if err != nil {
		return 1
	}

	if *input == "" {
		fmt.Fprintln(out, "Usage:")
		fmt.Fprintln(out, "  ./urlencode -s \"text to encode\"")
		return 1
	}

	encoded := url.QueryEscape(*input)

	fmt.Fprintln(out, "Input:")
	fmt.Fprintln(out, *input)
	fmt.Fprintln(out)

	fmt.Fprintln(out, "URL Encoded:")
	fmt.Fprintln(out, encoded)
	return 0
}

// main is the entry point of the application. It parses the "-s" command-line flag
// and prints the appropriately URL-encoded format of the provided string.
func main() {
	exitFunc(run(os.Args, os.Stdout))
}
