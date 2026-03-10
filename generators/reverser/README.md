# Text Reverser

`reverser` is a dual-purpose (single string or batch mode) command-line utility written in Go that reverses the character order of strings. It properly supports Unicode, correctly reversing multibyte characters and preserving their structure.

## Features
- **Single String Mode**: Instantly reverse strings directly to the console (`-s`).
- **Batch Processing Mode**: Reverse strings in bulk safely from an input file to an output file (`-b`).
- Handles complex multi-byte characters (like emojis or foreign scripts) smoothly.

## How to Run

To run the program, use the `go run` command with the appropriate arguments.

**Single String Example:**
```bash
go run generators/reverser/reverser.go -s "hello world"
```

**Batch File Example:**
```bash
go run generators/reverser/reverser.go -b input.txt output.txt
```

## How to Test

The application has been refined to include a comprehensive unit test suite with 100% code coverage. To run the tests:

```bash
cd generators/reverser/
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
