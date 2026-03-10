// Package main provides a utility to transform text into "leetspeak".
// It supports two intensities (mild and aggressive) and both single string
// and batch file processing modes.
package main

import (
	"bufio"
	"flag"
	"fmt"
	"io"
	"math/rand"
	"os"
	"strings"
	"time"
)

var exitFunc = os.Exit

var mildMap = map[rune]string{
	'a': "4",
	'e': "3",
	'i': "1",
	'o': "0",
	's': "5",
	't': "7",
}

var aggressiveMap = map[rune][]string{
	'a': {"4", "@", "/\\"},
	'e': {"3"},
	'i': {"1", "!"},
	'o': {"0", "()"},
	's': {"5", "$"},
	't': {"7", "+"},
	'b': {"8"},
	'g': {"9"},
	'l': {"1", "|_"},
}

// run executes the core parsing and routing logic logic.
func run(args []string, out io.Writer) int {
	fs := flag.NewFlagSet("leetcode", flag.ContinueOnError)
	fs.SetOutput(out)

	single := fs.String("s", "", "Transform a single string into leetspeak")
	batch := fs.Bool("b", false, "Batch mode (requires input and output files)")
	mode := fs.String("m", "mild", "Mode: mild or aggressive")

	err := fs.Parse(args[1:])
	if err != nil {
		return 1
	}

	if *single != "" && *batch {
		fmt.Fprintln(out, "Error: Use either -s or -b, not both.")
		return 1
	}

	if *single != "" {
		fmt.Fprintln(out, toLeet(*single, *mode))
		return 0
	}

	if *batch {
		if fs.NArg() != 2 {
			fmt.Fprintln(out, "Usage for batch: -b input.txt output.txt")
			return 1
		}

		inputPath := fs.Arg(0)
		outputPath := fs.Arg(1)

		err := processBatch(inputPath, outputPath, *mode)
		if err != nil {
			fmt.Fprintln(out, "Error:", err)
			return 1
		}

		fmt.Fprintln(out, "Batch processing complete.")
		return 0
	}

	fmt.Fprintln(out, "Usage:")
	fmt.Fprintln(out, "  -s \"text\"                    Single string mode")
	fmt.Fprintln(out, "  -b input.txt output.txt      Batch mode")
	fmt.Fprintln(out, "  -m mild|aggressive           Leet intensity")
	return 1
}

// main is the entry point of the application. It parses command line flags
// (-s for single string, -b for batch mode, -m for mode) and executes the corresponding logic.
func main() {
	rand.Seed(time.Now().UnixNano())
	exitFunc(run(os.Args, os.Stdout))
}

// toLeet converts the given string into leetspeak based on the specified mode.
// "aggressive" mode uses a wider and more chaotic set of substitutions, while
// the default "mild" mode applies simple number-for-letter swaps.
func toLeet(input string, mode string) string {
	var result strings.Builder

	for _, r := range input {
		lower := r
		if r >= 'A' && r <= 'Z' {
			lower = r + 32
		}

		switch mode {
		case "aggressive":
			if replacements, ok := aggressiveMap[lower]; ok {
				result.WriteString(replacements[rand.Intn(len(replacements))])
				continue
			}
		default: // mild
			if replacement, ok := mildMap[lower]; ok {
				result.WriteString(replacement)
				continue
			}
		}

		result.WriteRune(r)
	}

	return result.String()
}

// processBatch reads each line from the input file, applies the leetspeak
// transformation, and writes the line to the output file.
func processBatch(inputPath, outputPath, mode string) error {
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

		if strings.TrimSpace(line) == "" {
			writer.WriteString("\n")
			continue
		}

		writer.WriteString(toLeet(line, mode) + "\n")
	}

	writer.Flush()
	return scanner.Err()
}
