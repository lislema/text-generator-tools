// Package main provides a utility to safely escape LaTeX expressions into JSON
// format by appropriately encoding backslashes and other special characters.
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
)

var exitFunc = os.Exit

// main is the entry point of the application. It parses the "-latex" flag
// to get the input expression, marshals it securely into a JSON string,
// and outputs both the original string and the JSON-safe result to the console.
// run executes the main logic, parsing flags and outputting to the provided writer.
// It returns an exit code.
func run(args []string, out io.Writer) int {
	fs := flag.NewFlagSet("latexjson", flag.ContinueOnError)
	fs.SetOutput(out)
	latex := fs.String("latex", "", "LaTeX expression to encode for JSON")

	err := fs.Parse(args[1:])
	if err != nil {
		return 1
	}

	if *latex == "" {
		fmt.Fprintln(out, "Usage:")
		fmt.Fprintln(out, "  ./latexjson -latex \"\\\\exists p \\\\; (P(p) \\\\land R(p))\"")
		return 1
	}

	encoded, _ := json.Marshal(*latex)

	fmt.Fprintln(out, "Original:")
	fmt.Fprintln(out, *latex)
	fmt.Fprintln(out)

	fmt.Fprintln(out, "JSON Safe:")
	fmt.Fprintln(out, string(encoded))
	return 0
}

// main is the entry point of the application. It parses the "-latex" flag
// to get the input expression, marshals it securely into a JSON string,
// and outputs both the original string and the JSON-safe result to the console.
func main() {
	exitFunc(run(os.Args, os.Stdout))
}
