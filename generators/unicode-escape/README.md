# Unicode Escaper

`unicodeescape` is a command-line utility written in Go that translates standard text strings into their 4-digit hexadecimal Unicode escape sequences (`\uXXXX`).

## Features
- Provides full coverage translation representing every text character inputted as a formatted hex sequence string.
- Great for ensuring wide support for textual payloads in environments parsing pure Unicode.

## How to Run

To run the program, use the `go run` command with the `-s` flag and input your text.

```bash
go run generators/unicode-escape/unicodeescape.go -s "string to convert"
```

**Example:**
```bash
go run generators/unicode-escape/unicodeescape.go -s "Hello"
```

## How to Test

The application has been refined to include a comprehensive unit test suite with 100% code coverage. To run the tests:

```bash
cd generators/unicode-escape/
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
