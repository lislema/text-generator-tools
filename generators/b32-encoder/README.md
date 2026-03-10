# Base32 Encoder

`b32-encode` is a simple command-line utility written in Go that encodes a given string into its Base32 string representation.

## Features
- Direct, inline Base32 encoding from command-line arguments.
- Simple and easy-to-use output that clearly separates the inputted string with the generated Base32 outcome.

## How to Run

To run the program, use the `go run` command and provide the string you'd like to encode as an argument in quotes. 

```bash
go run generators/b32-encoder/b32-encode.go "string to encode"
```

**Example:**
```bash
go run generators/b32-encoder/b32-encode.go "hello world"
```

## How to Test

The application has been refined to include a comprehensive unit test suite with 100% code coverage. To run the tests:

```bash
cd generators/b32-encoder/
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
