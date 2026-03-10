// Package main provides a utility to reverse the characters of a string.
// It supports both a single string command-line argument and a batch file mode.
package main

import (
	"bufio"
	"flag"
	"fmt"
	"io"
	"os"
	"unicode/utf8"
)

var exitFunc = os.Exit

// run executes the core parsing and routing logic logic.
func run(args []string, out io.Writer) int {
	fs := flag.NewFlagSet("reverser", flag.ContinueOnError)
	fs.SetOutput(out)

	single := fs.String("s", "", "Reverse a single string")
	batch := fs.Bool("b", false, "Batch mode (requires input and output files)")

	err := fs.Parse(args[1:])
	if err != nil {
		return 1
	}

	if *single != "" && *batch {
		fmt.Fprintln(out, "Error: Use either -s or -b, not both.")
		return 1
	}

	// ----- SINGLE STRING MODE -----
	if *single != "" {
		fmt.Fprintln(out, reverse(*single))
		return 0
	}

	// ----- BATCH MODE -----
	if *batch {
		if fs.NArg() != 2 {
			fmt.Fprintln(out, "Usage for batch: -b input.txt output.txt")
			return 1
		}

		inputPath := fs.Arg(0)
		outputPath := fs.Arg(1)

		err := processBatch(inputPath, outputPath)
		if err != nil {
			fmt.Fprintln(out, "Error:", err)
			return 1
		}

		fmt.Fprintln(out, "Batch processing complete.")
		return 0
	}

	fmt.Fprintln(out, "Usage:")
	fmt.Fprintln(out, "  -s \"text\"                  Reverse a single string")
	fmt.Fprintln(out, "  -b input.txt output.txt     Reverse batch file")
	return 1
}

// main is the entry point of the application. It parses command-line flags
// to choose between reversing a single string inline (-s) or processing entire files (-b).
func main() {
	exitFunc(run(os.Args, os.Stdout))
}

// reverse takes a string as input, converts it to a slice of runes correctly
// handling multibyte UTF-8 characters, and returns the reversed string.
func reverse(s string) string {
	runes := make([]rune, 0, utf8.RuneCountInString(s))
	for _, r := range s {
		runes = append(runes, r)
	}

	for i, j := 0, len(runes)-1; i < j; i, j = i+1, j-1 {
		runes[i], runes[j] = runes[j], runes[i]
	}

	return string(runes)
}

// processBatch reads from an input file line by line, reverses each line,
// and saves the results to the specified output file.
func processBatch(inputPath, outputPath string) error {
	inFile, err := os.Open(inputPath)
	if err != nil {
		return err
	}
	defer inFile.Close()

	outFile, err := os.Create(outputPath)
	if err != nil {
		return err
	}
	defer outFile.Close()

	scanner := bufio.NewScanner(inFile)
	writer := bufio.NewWriter(outFile)

	for scanner.Scan() {
		line := scanner.Text()
		writer.WriteString(reverse(line) + "\n")
	}

	writer.Flush()

	return scanner.Err()
}
