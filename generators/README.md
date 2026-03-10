# Text Generator Tools

This repository contains a collection of Go-based command-line utilities designed for encoding, obfuscating, transforming, and formatting text strings. 

Each tool is located within its own dedicated sub-directory and acts as a standalone application. They are all designed to be simple, fast, and easy to integrate into larger pipelines or batch processes. All applications feature **100% unit test coverage**.

## Available Generators

Below is a summary of all the available utilities within this directory:

### 1. Base32 Encoder (`b32-encoder`)
Encodes a given standard string into its standard Base32 representation.
- **Run:** `go run generators/b32-encoder/b32-encode.go "string"`

### 2. Base64 Encoder (`base64encoder`)
Encodes a given structural string into its standard Base64 representation.
- **Run:** `go run generators/base64encoder/b64-encode.go "string"`

### 3. Multi-Format Encoder (`encoding`)
Converts inline text strings accurately to Binary (`-bin`), Octal (`-oct`), or Hexadecimal (`-hex`).
- **Run:** `go run generators/encoding/encoder.go -hex "string"`

### 4. LaTeX JSON Escaper (`escape-Latex`)
Safely escapes raw LaTeX mathematical expressions into a JSON-safe string format by properly encoding backslashes and special characters.
- **Run:** `go run generators/escape-Latex/escape-latex.go -latex "\exists p"`

### 5. Homoglyph Fuzzer (`fuzzer`)
A security and obfuscation utility that obscures input using homoglyph substitution (swapping Latin characters for visually identical Cyrillic/Greek ones) and zero-width character injection to break pattern matching algorithms.
- **Run:** `go run generators/fuzzer/homoglyph_fuzzer.go "admin"`

### 6. HTML Entities Encoder (`html-entities`)
Converts standard text strings into their secure decimal HTML entity equivalents (`&#<value>;`).
- **Run:** `go run generators/html-entities/htmlentities.go -s "<h1>Hello</h1>"`

### 7. Leetspeak Generator (`leetcode`)
Transforms standard text into "leetspeak" by substituting alphabetic characters with numbers and symbols. Supports both `mild` and `aggressive` intensities, as well as a batch file processing mode (`-b`).
- **Run:** `go run generators/leetcode/leetcode_generator.go -s "text"`

### 8. Text Reverser (`reverser`)
Reverses the character order of strings, properly handling complex Unicode and multibyte characters. Supports batch mode (`-b`) for reversing entire files.
- **Run:** `go run generators/reverser/reverser.go -s "hello"`

### 9. ROT13 Cipher (`rot13`)
A simple cryptography utility that encodes and decodes strings using the standard ROT13 substitution cipher, leaving non-alphabetical characters intact.
- **Run:** `go run generators/rot13/rot13.go -s "Hello"`

### 10. Unicode Escaper (`unicode-escape`)
Translates standard text strings into their 4-digit hexadecimal Unicode escape sequences (`\uXXXX`).
- **Run:** `go run generators/unicode-escape/unicodeescape.go -s "Hello"`

### 11. URL Encoder (`url-encode`)
Safely URL encodes standard strings, converting unsafe characters (like spaces or hashes) into their safe percent-encoded format.
- **Run:** `go run generators/url-encode/urlencode.go -s "path / to / resource"`

## Running Tests

All tools in this directory have been built with testability in mind and achieve exactly **100% test coverage**. 

You can test any individual tool by navigating to its sub-directory and executing `go test -v`. For exact coverage reports, you can run:
```bash
go test -coverprofile=coverage.out
go tool cover -func=coverage.out
```

## License

Licensed under the Apache License, Version 2.0 (the "License"). You may not use this software except in compliance with the License.
You may obtain a copy of the License at: http://www.apache.org/licenses/LICENSE-2.0

**Created by Mark Antony Lisle - 2026**
