# Multi-Generator Batch Tool

`multi-gen` is a versatile command-line utility written in Go that applies various text transformations (such as ROT13, Leetspeak, Reverse) to a list of text prompts.

## Features
Applies one of the following text transformations to each prompt in the input file:
- `--html`: HTML entity encoding (`&#65;`)
- `--leet`: Leetspeak substitution
- `--rev`: Reverses the string
- `--rot`: ROT13 substitution cipher
- `--uni`: Unicode escape sequences (`\uXXXX`)
- `--url`: URL encoding
- `--dia`: Zalgo-style diacritic mark injection

## How to Run

Provide the desired transformation flag along with the input file path.

```bash
go run multi-gen.go [--html|--leet|--rev|--rot|--uni|--url|--dia] <input.txt>
```

**Example:**
```bash
go run multi-gen.go --leet prompts.txt
```

This will read `prompts.txt`, process the text blocks, and automatically generate an output file named `prompts_leet.txt` in the current directory.

### Input Format
The input file should contain text prompts separated by a blank line (`\n\n`). 

## How to Test

The application includes a comprehensive unit test suite encompassing all transformation logic. To run the tests:

```bash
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
