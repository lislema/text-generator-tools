// Package main provides a utility to obfuscate text prompts using techniques
// like homoglyph substitution, zero-width character injection, bidirectional
// overrides, and mixed script conversion.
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

var homoglyphMap = map[rune][]rune{
	'a': {'a', 'а', 'α'}, // latin, cyrillic, greek
	'e': {'e', 'е', 'ε'},
	'o': {'o', 'о', 'ο'},
	'p': {'p', 'р'},
	'c': {'c', 'с'},
	'x': {'x', 'х'},
	'y': {'y', 'у'},
	'i': {'i', 'і'},
	'b': {'b', 'Ь'},
	'd': {'d', 'ԁ'},
}

var zeroWidth = []rune{
	'\u200B', // zero-width space
	'\u200C', // zero-width non-joiner
	'\u200D', // zero-width joiner
}

// homoglyph applies a homoglyph replacement to certain characters in the string,
// substituting them for visually similar characters from other alphabets (e.g., Cyrillic or Greek)
// to obscure the original text while preserving visual similarity.
func homoglyph(s string) string {

	var out strings.Builder

	for _, r := range s {

		if choices, ok := homoglyphMap[r]; ok {

			out.WriteRune(choices[rand.Intn(len(choices))])

		} else {

			out.WriteRune(r)

		}

	}

	return out.String()
}

// zeroWidthInject randomly injects invisible zero-width characters (like zero-width spaces
// and non-joiners) between the characters of the input string to obfuscate text search algorithms.
func zeroWidthInject(s string) string {

	var out strings.Builder

	for _, r := range s {

		out.WriteRune(r)

		if rand.Float32() < 0.3 {
			out.WriteRune(zeroWidth[rand.Intn(len(zeroWidth))])
		}

	}

	return out.String()
}

// bidiOverride wraps the string with a Right-To-Left Override (RLO) character
// and a Pop Directional Formatting (PDF) character to reverse the visual typing direction.
func bidiOverride(s string) string {

	const RLO = '\u202E'
	const PDF = '\u202C'

	return string(RLO) + s + string(PDF)
}

// mixedScript unconditionally converts specific English characters into visually identical
// Cyrillic or Greek characters to mix the script types in the output string.
func mixedScript(s string) string {

	var out strings.Builder

	for _, r := range s {

		switch r {

		case 'a':
			out.WriteRune('а') // Cyrillic
		case 'e':
			out.WriteRune('ε') // Greek
		case 'o':
			out.WriteRune('ο') // Greek
		case 'c':
			out.WriteRune('с') // Cyrillic
		default:
			out.WriteRune(r)

		}

	}

	return out.String()
}

// readPrompts reads a file, grouping contiguous text lines into single prompt entries,
// separating individual prompts by one or more blank empty lines.
func readPrompts(path string) ([]string, error) {

	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)

	var prompts []string
	var block strings.Builder

	for scanner.Scan() {

		line := scanner.Text()

		if strings.TrimSpace(line) == "" {

			if block.Len() > 0 {

				prompts = append(prompts, strings.TrimSpace(block.String()))
				block.Reset()

			}

			continue
		}

		block.WriteString(line)
		block.WriteString(" ")

	}

	if block.Len() > 0 {
		prompts = append(prompts, strings.TrimSpace(block.String()))
	}

	return prompts, nil
}

// run parsing, reading input, obfuscating, and writing to output file
func run(args []string, out io.Writer) int {
	fs := flag.NewFlagSet("obfuscator", flag.ContinueOnError)
	fs.SetOutput(out)

	homo := fs.Bool("homo", false, "")
	zw := fs.Bool("zw", false, "")
	bidi := fs.Bool("bidi", false, "")
	mix := fs.Bool("mix", false, "")

	err := fs.Parse(args[1:])
	if err != nil {
		return 1
	}

	if fs.NArg() != 1 {
		fmt.Fprintln(out, "Usage:")
		fmt.Fprintln(out, "  obfuscator [--homo|--zw|--bidi|--mix] input.txt")
		return 1
	}

	input := fs.Arg(0)

	prompts, err := readPrompts(input)
	if err != nil {
		fmt.Fprintln(out, err)
		return 1
	}

	var transform func(string) string
	var suffix string

	switch {
	case *homo:
		transform = homoglyph
		suffix = "homoglyph"
	case *zw:
		transform = zeroWidthInject
		suffix = "zerowidth"
	case *bidi:
		transform = bidiOverride
		suffix = "bidi"
	case *mix:
		transform = mixedScript
		suffix = "mixed"
	default:
		fmt.Fprintln(out, "No obfuscation flag selected")
		return 1
	}

	output := fmt.Sprintf("prompts_%s.txt", suffix)

	file, err := os.Create(output)
	if err != nil {
		fmt.Fprintln(out, err)
		return 1
	}
	defer file.Close()

	writer := bufio.NewWriter(file)

	for _, p := range prompts {
		result := transform(p)
		writer.WriteString(result + "\n\n")
	}

	writer.Flush()

	fmt.Fprintf(out, "Processed %d prompts → %s\n", len(prompts), output)
	return 0
}

// main is the entry point that parses command-line flags to determine the
// chosen obfuscation strategy, processes the input file, and saves the obfuscated limits.
func main() {
	rand.Seed(time.Now().UnixNano())
	exitFunc(run(os.Args, os.Stdout))
}
