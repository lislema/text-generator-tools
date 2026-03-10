// Package main provides a simple command-line utility to encode a given string
// into its binary, octal, or hexadecimal representation.
package main

import (
	"flag"
	"fmt"
	"io"
	"os"
)

var exitFunc = os.Exit

// toBinary converts each character of the input string to its 8-bit binary
// representation, separated by spaces.
func toBinary(s string) string {
	out := ""
	for i := 0; i < len(s); i++ {
		out += fmt.Sprintf("%08b ", s[i])
	}
	return out
}

// toOctal converts each character of the input string to its 3-digit octal
// representation, separated by spaces.
func toOctal(s string) string {
	out := ""
	for i := 0; i < len(s); i++ {
		out += fmt.Sprintf("%03o ", s[i])
	}
	return out
}

// toHex converts each character of the input string to its 2-digit hexadecimal
// representation, separated by spaces.
func toHex(s string) string {
	out := ""
	for i := 0; i < len(s); i++ {
		out += fmt.Sprintf("%02x ", s[i])
	}
	return out
}

// run executes the main logic, parsing flags from the explicitly provided args and outputting to out.
func run(args []string, out io.Writer) int {
	fs := flag.NewFlagSet("encoder", flag.ContinueOnError)
	fs.SetOutput(out)

	bin := fs.Bool("bin", false, "encode to binary")
	oct := fs.Bool("oct", false, "encode to octal")
	hex := fs.Bool("hex", false, "encode to hexadecimal")

	err := fs.Parse(args[1:])
	if err != nil {
		return 1
	}

	if fs.NArg() < 1 {
		fmt.Fprintln(out, "Usage:")
		fmt.Fprintln(out, "  encoder -bin \"string\"")
		fmt.Fprintln(out, "  encoder -oct \"string\"")
		fmt.Fprintln(out, "  encoder -hex \"string\"")
		return 1
	}

	input := fs.Arg(0)

	switch {
	case *bin:
		fmt.Fprintln(out, toBinary(input))
	case *oct:
		fmt.Fprintln(out, toOctal(input))
	case *hex:
		fmt.Fprintln(out, toHex(input))
	default:
		fmt.Fprintln(out, "Specify one of: -bin -oct -hex")
		return 1
	}
	return 0
}

// main is the entry point of the application. It parses command-line flags
// (-bin, -oct, -hex) to determine the desired encoding format and applies it
// to the provided input string.
func main() {
	exitFunc(run(os.Args, os.Stdout))
}
