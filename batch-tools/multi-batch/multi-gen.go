// Package main provides a CLI tool to apply various text transformations
// (such as rot13, leetspeak, reversal) to a list of prompts.
package main

import (
	"bufio"
	"flag"
	"fmt"
	"io"
	"math/rand"
	"net/url"
	"os"
	"strings"
	"time"
)

var exitFunc = os.Exit

// htmlEntities converts each character in the string to its HTML entity representation.
func htmlEntities(s string) string {
	var out strings.Builder
	for _, r := range s {
		out.WriteString(fmt.Sprintf("&#%d;", r))
	}
	return out.String()
}

// unicodeEscape converts each character in the string to its Unicode escape sequence (\uXXXX).
func unicodeEscape(s string) string {
	var out strings.Builder
	for _, r := range s {
		out.WriteString(fmt.Sprintf("\\u%04x", r))
	}
	return out.String()
}

// rot13 applies the ROT13 substitution cipher to alphabetical characters in the string.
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

// reverse reverses the order of runes in the string.
func reverse(s string) string {

	runes := []rune(s)

	for i, j := 0, len(runes)-1; i < j; i, j = i+1, j-1 {
		runes[i], runes[j] = runes[j], runes[i]
	}

	return string(runes)
}

// leetspeak replaces specific alphabetical characters with visually similar numbers.
func leetspeak(s string) string {

	replacements := map[rune]string{
		'a': "4", 'A': "4",
		'e': "3", 'E': "3",
		'i': "1", 'I': "1",
		'o': "0", 'O': "0",
		's': "5", 'S': "5",
		't': "7", 'T': "7",
	}

	var out strings.Builder

	for _, r := range s {

		if v, ok := replacements[r]; ok {
			out.WriteString(v)
		} else {
			out.WriteRune(r)
		}

	}

	return out.String()
}

// diacritic adds random diacritic marks to each character (except spaces) for a "Zalgo" text effect.
func diacritic(s string) string {

	marks := []rune{
		'\u0301', // acute
		'\u030C', // caron
		'\u0328', // ogonek
		'\u0307', // dot above
		'\u030B', // double acute
		'\u0304', // macron
	}

	var out strings.Builder

	for _, r := range s {

		if r == ' ' {
			out.WriteRune(r)
			continue
		}

		out.WriteRune(r)

		count := rand.Intn(2) + 1

		for i := 0; i < count; i++ {
			out.WriteRune(marks[rand.Intn(len(marks))])
		}
	}

	return out.String()
}

// readPrompts reads a file and groups contiguous non-empty lines into single prompt strings,
// separating different prompts by blank lines.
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

// run parses command-line flags, reads the input file,
// applies the selected text transformation, and writes the results.
func run(args []string, out io.Writer) int {
	fs := flag.NewFlagSet("generator", flag.ContinueOnError)
	fs.SetOutput(out)

	html := fs.Bool("html", false, "")
	leet := fs.Bool("leet", false, "")
	rev := fs.Bool("rev", false, "")
	rot := fs.Bool("rot", false, "")
	uni := fs.Bool("uni", false, "")
	urlEnc := fs.Bool("url", false, "")
	dia := fs.Bool("dia", false, "")

	err := fs.Parse(args[1:])
	if err != nil {
		return 1
	}

	if fs.NArg() != 1 {
		fmt.Fprintln(out, "Usage:")
		fmt.Fprintln(out, "  generator [--html|--leet|--rev|--rot|--uni|--url|--dia] input.txt")
		return 1
	}

	inputFile := fs.Arg(0)

	prompts, err := readPrompts(inputFile)
	if err != nil {
		fmt.Fprintln(out, "Error:", err)
		return 1
	}

	var transform func(string) string
	var suffix string

	switch {
	case *html:
		transform = htmlEntities
		suffix = "html"
	case *leet:
		transform = leetspeak
		suffix = "leet"
	case *rev:
		transform = reverse
		suffix = "rev"
	case *rot:
		transform = rot13
		suffix = "rot"
	case *uni:
		transform = unicodeEscape
		suffix = "uni"
	case *urlEnc:
		transform = url.QueryEscape
		suffix = "url"
	case *dia:
		transform = diacritic
		suffix = "dia"
	default:
		fmt.Fprintln(out, "No transform selected")
		return 1
	}

	outputFile := fmt.Sprintf("prompts_%s.txt", suffix)

	outFile, err := os.Create(outputFile)
	if err != nil {
		fmt.Fprintln(out, "Error:", err)
		return 1
	}
	defer outFile.Close()

	writer := bufio.NewWriter(outFile)

	for _, p := range prompts {
		result := transform(p)
		writer.WriteString(result + "\n\n")
	}

	writer.Flush()

	fmt.Fprintf(out, "Processed %d prompts → %s\n", len(prompts), outputFile)
	return 0
}

// main is the entry point that parses command-line flags, reads the input file,
// applies the selected text transformation, and writes the results to an output file.
func main() {
	rand.Seed(time.Now().UnixNano())
	exitFunc(run(os.Args, os.Stdout))
}
