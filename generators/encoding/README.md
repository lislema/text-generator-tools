# Multi-Format Encoder

`encoder` is a command-line utility written in Go that encodes a given string into its Binary, Octal, or Hexadecimal representation based on a provided flag.

## Features
- Convert inline text strings accurately to Binary (`-bin`).
- Convert inline text strings accurately to Octal (`-oct`).
- Convert inline text strings accurately to Hexadecimal (`-hex`).

## How to Run

To run the program, use the `go run` command, select your desired encoding format flag, and provide the target string in quotes.

```bash
go run generators/encoding/encoder.go [-bin | -oct | -hex] "string to encode"
```

**Example:**
```bash
go run generators/encoding/encoder.go -hex "hello world"
```

## How to Test

The application has been refined to include a comprehensive unit test suite with 100% code coverage. To run the tests:

```bash
cd generators/encoding/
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
