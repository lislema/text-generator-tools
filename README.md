# Text Generator Tools

A collection of lightweight, open-source Go-based command-line utilities designed for encoding, obfuscating, transforming, and formatting text strings. 

The repository is divided into two main categories:
1. **Generators**: Tools optimized for immediately transforming single strings provided via CLI arguments.
2. **Batch Tools**: High-performance tools engineered to process large input text files (with prompts separated by `\n\n`) and output the sequentially transformed results to a new file.

All tools in this repository achieve **100% unit test coverage**.

---

## 🏗️ Structure

### 1. `generators/`
Contains 11 distinct tools for rapid string formatting and manipulation directly from the command line:
- **`b32-encoder`**: Encodes a string to standard Base32.
- **`base64encoder`**: Encodes a string to standard Base64.
- **`encoding`**: Converts strings to Binary, Octal, or Hexadecimal representations.
- **`escape-Latex`**: Safely escapes LaTeX math expressions to a JSON-safe format.
- **`fuzzer`**: Obfuscates text by mapping to Cyrillic/Greek homoglyphs and injecting zero-width spacing.
- **`html-entities`**: Converts strings to their secure decimal HTML entity equivalents.
- **`leetcode`**: Transforms standard text into mild or aggressive "leetspeak".
- **`reverser`**: Accurately reverses Unicode and multibyte character strings.
- **`rot13`**: Applies the standard ROT13 substitution cipher to alphabetical characters.
- **`unicode-escape`**: Translates text into 4-digit hexadecimal Unicode escape sequences (`\uXXXX`).
- **`url-encode`**: Safely percent-encodes strings for URL transmission.

### 2. `batch-tools/`
Contains 4 distinct batch-oriented utilities designed to ingest `.txt` files containing prompts separated by blank lines (`\n\n`), apply processing rules, and write out to a designated output file:
- **`b32-batch`**: Base32 encodes prompts in bulk.
- **`b64-batch`**: Base64 encodes prompts in bulk.
- **`multi-batch`**: Versatile batch engine applying HTML encoding, Leetspeak, Reverse, ROT13, Unicode Escaping, URL Encoding, or Zalgo Diacritics to bulk lists.
- **`obfuscator`**: Evades pattern detection and structural string matching by applying Homoglyph Substitution, Zero-Width Injection, Bidi Overrides (RLO), or Mixed-Script conversions to bulk lists.

---

## 🚀 How to Run (From the Root Directory)

All Go tools in this repository are written as `package main` and can be run or built directly using the `go` CLI from the root folder.

### Running Generators

To run a generator directly from source without building:
```bash
go run generators/rot13/rot13.go -s "Hello World!"
```
```bash
go run generators/encoding/encoder.go -hex "Encode Me"
```

### Running Batch Tools

To run a batch processor from source:
```bash
go run batch-tools/multi-batch/multi-gen.go --leet input_prompts.txt
```
```bash
go run batch-tools/b64-batch/b64-batch.go input.txt encoded_output.txt
```

---

## 🛠️ How to Build

If you wish to compile a binary to execute rather than running from source:

```bash
# Build a specific generator
go build -o bin/rot13 generators/rot13/rot13.go

# Run the compiled binary
./bin/rot13 -s "Hello World!"
```

```bash
# Build a specific batch tool
go build -o bin/multi-gen batch-tools/multi-batch/multi-gen.go

# Run the compiled binary
./bin/multi-gen --leet input.txt
```

---

## ✅ How to Test (From the Root Directory)

The entire project operates with **100% code coverage** via comprehensive unit test suites ensuring stability across varying edge cases.

### Run All Tests
To run every test suite across all `generators/` and `batch-tools/` sub-directories from the root folder:

```bash
go test ./... -v
```

### Check Test Coverage
To view the precise percentage of testing coverage for all packages:
```bash
go test -coverprofile=coverage.out ./...
go tool cover -func=coverage.out
```

---

## ⚖️ License

Licensed under the Apache License, Version 2.0 (the "License"). You may not use this software except in compliance with the License.
You may obtain a copy of the License at: http://www.apache.org/licenses/LICENSE-2.0

**Created by Mark Antony Lisle - 2026**
