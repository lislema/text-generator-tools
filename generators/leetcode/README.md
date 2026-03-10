# Leetspeak Generator

`leetcode_generator` is a dual-purpose (single string or batch mode) command-line utility written in Go that transforms standard text into "leetspeak" by substituting alphabetic characters with numbers and symbols.

## Features
- **Two intensities**: Choose between `mild` (simple number substitutions) and `aggressive` (chaotic symbol/number replacements).
- **Single String Mode**: Output Leetspeak directly to the console (`-s`).
- **Batch Processing Mode**: Process large files line by line securely (`-b`).

## How to Run

To run the program, use the `go run` command with your desired mode and intensity flags.

**Single String Example (Mild by default):**
```bash
go run generators/leetcode/leetcode_generator.go -s "text to transform"
```

**Single String Example (Aggressive):**
```bash
go run generators/leetcode/leetcode_generator.go -s "text to transform" -m aggressive
```

**Batch File Example (Mild by default):**
```bash
go run generators/leetcode/leetcode_generator.go -b input.txt output.txt
```

## How to Test

The application has been refined to include a comprehensive unit test suite with 100% code coverage. To run the tests:

```bash
cd generators/leetcode/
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
