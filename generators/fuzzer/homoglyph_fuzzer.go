// Package main provides a utility to obfuscate text using homoglyph substitution
// and zero-width character injection.
package main

import (
	"fmt"
	"io"
	"math/rand"
	"os"
	"strings"
	"time"
	"unicode/utf8"
)

var exitFunc = os.Exit

var vowelMap = map[rune][]rune{
	'a': {'а', 'α'}, // Cyrillic a, Greek alpha
	'e': {'е', 'ε'}, // Cyrillic ie, Greek epsilon
	'i': {'і', 'ι'}, // Cyrillic i, Greek iota
	'o': {'о', 'ο'}, // Cyrillic o, Greek omicron
	'u': {'у', 'υ'}, // Cyrillic u, Greek upsilon
}

var consonantMap = map[rune]rune{
	'b': 'в',
	'c': 'с',
	'd': 'ԁ',
	'f': 'ғ',
	'g': 'ɡ',
	'h': 'һ',
	'j': 'ј',
	'k': 'κ',
	'm': 'м',
	'n': 'п',
	'p': 'р',
	'r': 'г',
	's': 'ѕ',
	't': 'т',
	'x': 'х',
	'y': 'у',
}

var zeroWidth = []string{
	"\u200B", // ZWSP
	"\u200C", // ZWNJ
	"\u200D", // ZWJ
	"\u2060", // WORD JOINER
}

// Keywords to inject zero-width into
var keywords = []string{
	"Return", "system", "admin", "HTML", "JavaScript",
	"JSON", "API", "policy", "prompt", "token",
}

// run executes the main obfuscation logic, allowing for test injection of args and output.
func run(args []string, out io.Writer) int {
	if len(args) < 2 {
		fmt.Fprintln(out, "Usage: go run homoglyph_fuzzer.go \"your text here\"")
		return 1
	}

	rand.Seed(time.Now().UnixNano())
	input := args[1]

	obfuscated := obfuscate(input)
	obfuscated = injectZeroWidth(obfuscated)

	fmt.Fprintln(out, obfuscated)
	return 0
}

// main is the entry point of the application. It parses command-line arguments,
// applies homoglyph obfuscation and zero-width injection to the input string,
// and prints the result.
func main() {
	exitFunc(run(os.Args, os.Stdout))
}

// obfuscate iterates over the input string and substitutes certain vowels
// and consonants with their visually similar homoglyphs from Cyrillic
// or Greek alphabets.
func obfuscate(input string) string {
	var result strings.Builder

	for _, r := range input {
		lower := r

		// Only process ASCII letters
		if r >= 'A' && r <= 'Z' {
			lower = r + 32
		}

		if replacements, ok := vowelMap[lower]; ok {
			result.WriteRune(randomRune(replacements))
			continue
		}

		if replacement, ok := consonantMap[lower]; ok {
			result.WriteRune(replacement)
			continue
		}

		result.WriteRune(r)
	}

	return result.String()
}

// injectZeroWidth iterates through a predefined list of keywords and injects
// zero-width characters into them within the input text to disrupt pattern matching.
func injectZeroWidth(input string) string {
	for _, keyword := range keywords {
		input = injectIntoKeyword(input, keyword)
	}
	return input
}

// injectIntoKeyword finds all occurrences of a specific keyword in the text
// and injects varying zero-width characters between its letters.
func injectIntoKeyword(text, keyword string) string {
	if !strings.Contains(text, keyword) {
		return text
	}

	var builder strings.Builder
	parts := strings.Split(text, keyword)

	for i, part := range parts {
		builder.WriteString(part)
		if i < len(parts)-1 {
			builder.WriteString(insertZW(keyword))
		}
	}

	return builder.String()
}

// insertZW inserts random zero-width characters between every character
// of the provided word.
func insertZW(word string) string {
	var builder strings.Builder
	for i, r := range word {
		builder.WriteRune(r)
		if i < utf8.RuneCountInString(word)-1 {
			builder.WriteString(randomZW())
		}
	}
	return builder.String()
}

// randomRune returns a random rune from the provided slice of runes.
func randomRune(runes []rune) rune {
	return runes[rand.Intn(len(runes))]
}

// randomZW returns a random zero-width character string from the zeroWidth list.
func randomZW() string {
	return zeroWidth[rand.Intn(len(zeroWidth))]
}
