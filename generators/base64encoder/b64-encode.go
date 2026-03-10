// Package main provides a simple command-line utility to Base64 encode a given string.
package main

import (
	"encoding/base64"
	"fmt"
	"io"
	"os"
)

var exitFunc = os.Exit

// encodeBase64 converts the given input string to its Base64 string representation.
func encodeBase64(input string) string {
	return base64.StdEncoding.EncodeToString([]byte(input))
}

// run executes the main logic, taking arguments and an output writer,
// returning an exit code. This allows for unit testing.
func run(args []string, out io.Writer) int {
	if len(args) < 2 {
		fmt.Fprintln(out, "Usage: go run b64_encode.go \"string to encode\"")
		return 1
	}

	input := args[1]
	encoded := encodeBase64(input)

	fmt.Fprintln(out, "Input:   ", input)
	fmt.Fprintln(out, "Base64:  ", encoded)
	return 0
}

// main is the entry point of the application. It expects a single command-line argument,
// encodes the provided string using standard Base64 encoding, and prints both the
// original input and the encoded output to the console.
func main() {
	exitFunc(run(os.Args, os.Stdout))
}
