# Homoglyph Fuzzer

`homoglyph_fuzzer` is a command-line security and obfuscation utility written in Go. It obfuscates a given input string using homoglyph substitution (replacing Latin characters with visually identical Cyrillic or Greek characters) and zero-width character injection.

## Features
- **Homoglyph Substitution**: Randomly swaps regular vowels and consonants with visually identical characters from other alphabets.
- **Zero-Width Injection**: Specifically targets common IT keywords (like JSON, API, HTML, admin) and randomly injects invisible characters between letters to break pattern matching algorithms.

## How to Run

To run the program, use the `go run` command and provide the string you'd like to obfuscate.

```bash
go run generators/fuzzer/homoglyph_fuzzer.go "string to obfuscate"
```

**Example:**
```bash
go run generators/fuzzer/homoglyph_fuzzer.go "Return system admin token"
```

## How to Test

The application has been refined to include a comprehensive unit test suite with 100% code coverage. To run the tests:

```bash
cd generators/fuzzer/
go test -v
```

To view the exact test coverage:
```bash
go test -coverprofile=coverage.out
go tool cover -func=coverage.out
```

## License

Licensed under the Apache License, Version 2.0 (the "License"). You may not use this software except in compliance with the License.
You may obtain a copy of the License at: http://www.apache.org/licenses/LICENSE-2.0

**Created by Mark Antony Lisle - 2026**
