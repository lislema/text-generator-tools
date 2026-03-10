// Package main provides a utility to read text prompts from an input file,
// encode each prompt into a Base32 string, and write the results to an output file.
package main

import (
	"encoding/base32"
	"fmt"
	"io"
	"os"
	"strings"
)

var exitFunc = os.Exit

// main is the entry point of the application. It expects an input file and an
// output file path as arguments. It reads the input, normalizes line endings,
// splits the content by empty lines into separate prompts, encodes each to Base32,
// and writes them line-by-line to the output file.
func run(args []string, out io.Writer) int {
	if len(args) < 3 {
		fmt.Fprintln(out, "Usage: go run main.go <input_file.txt> <output_file.txt>")
		return 1
	}

	inputFile := args[1]
	outputFile := args[2]

	content, err := os.ReadFile(inputFile)
	if err != nil {
		fmt.Fprintf(out, "Error reading input file: %v\n", err)
		return 1
	}

	// Normalize line endings
	text := strings.ReplaceAll(string(content), "\r\n", "\n")

	// Split prompts separated by empty line
	prompts := strings.Split(text, "\n\n")

	var outputLines []string

	for _, prompt := range prompts {
		prompt = strings.TrimSpace(prompt)
		if prompt == "" {
			continue
		}

		encoded := base32.StdEncoding.EncodeToString([]byte(prompt))
		outputLines = append(outputLines, encoded)
	}

	outputData := strings.Join(outputLines, "\n\n") + "\n\n"

	err = os.WriteFile(outputFile, []byte(outputData), 0644)
	if err != nil {
		fmt.Fprintf(out, "Error writing output file: %v\n", err)
		return 1
	}

	fmt.Fprintf(out, "Successfully wrote %d Base32 strings to %s\n", len(outputLines), outputFile)
	return 0
}

// main is the entry point of the application. It expects an input file and an
// output file path as arguments. It reads the input, normalizes line endings,
// splits the content by empty lines into separate prompts, encodes each to Base32,
// and writes them line-by-line to the output file.
func main() {
	exitFunc(run(os.Args, os.Stdout))
}
