// Package main provides a simple command-line utility to Base32 encode a given string.
package main

import (
	"encoding/base32"
	"fmt"
	"io"
	"os"
)

var exitFunc = os.Exit

// encodeBase32 converts the given input string to its Base32 string representation.
func encodeBase32(input string) string {
	encoder := base32.StdEncoding
	return encoder.EncodeToString([]byte(input))
}

// run executes the main logic, taking arguments and an output writer,
// returning an exit code. This allows for unit testing.
func run(args []string, out io.Writer) int {
	if len(args) < 2 {
		fmt.Fprintln(out, "Usage: ./base32_encode \"string to encode\"")
		return 1
	}

	input := args[1]
	encoded := encodeBase32(input)

	fmt.Fprintln(out, "Input:  ", input)
	fmt.Fprintln(out, "Base32: ", encoded)
	return 0
}

// main is the entry point of the application. It takes a single command-line argument,
// encodes the provided string using standard Base32 encoding, and prints both the
// original input and the encoded output to the console.
func main() {
	exitFunc(run(os.Args, os.Stdout))
}
