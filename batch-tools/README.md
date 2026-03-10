# Batch Generators & Obfuscators

This directory contains a collection of Go-based command-line utilities designed for batch processing large blocks of text.

Instead of operating on single strings provided via command-line arguments, these tools are built to read bulk text from an input `.txt` file—processing individual prompts separated by blank lines—and saving the transformed output into a newly generated output file.

All tools in this folder have been rigorously tested to achieve **100% unit test coverage**.

## Available Batch Tools

Below is a summary of all the available utilities within this directory:

### 1. Base32 Batch Encoder (`b32-batch`)
Reads text prompts from an input file, encodes each prompt into a Base32 string, and writes the results sequentially to an output file.
- **Run:** `go run batch-tools/b32-batch/b32-batch.go <input.txt> <output.txt>`

### 2. Base64 Batch Encoder (`b64-batch`)
Reads text prompts from an input file, encodes each prompt into a Base64 string, and writes the results sequentially to an output file.
- **Run:** `go run batch-tools/b64-batch/b64-batch.go <input.txt> <output.txt>`

### 3. Multi-Generator (`multi-batch`)
A versatile utility that applies one of several text transformations to a list of text prompts. Supported transformations include HTML entity encoding (`--html`), Leetspeak (`--leet`), reversal (`--rev`), ROT13 (`--rot`), Unicode escaping (`--uni`), URL encoding (`--url`), and Zalgo-style diacritics (`--dia`). Automatically generates the output file based on the flag.
- **Run:** `go run batch-tools/multi-batch/multi-gen.go [--html|--leet|--rev|--rot|--uni|--url|--dia] <input.txt>`

### 4. Obfuscator (`obfuscator`)
A specialized utility to obfuscate text prompts using techniques intended to evade structural string matching or pattern detection. Supported features include homoglyph substitution (`--homo`), zero-width injection (`--zw`), right-to-left bidirectional overrides (`--bidi`), and mixed script conversion (`--mix`). Automatically generates the output file based on the selected flag.
- **Run:** `go run batch-tools/obfuscator/obfuscator.go [--homo|--zw|--bidi|--mix] <input.txt>`

## Input Format

All tools in this directory expect the input text file (`.txt`) to contain discrete blocks of text (prompts) separated by a blank empty line (`\n\n`).

```text
First prompt to process

Second prompt to process

Third prompt to process
```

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
