# HTML Entities Encoder

`htmlentities` is a simple command-line utility written in Go that converts standard text strings into their decimal HTML entity equivalents (`&#<value>;`).

## Features
- Translates every character in the string to its secure decimal HTML entity representation.
- Accepts strings quickly through the command line via the `-s` flag.

## How to Run

To run the program, use the `go run` command with the `-s` flag and provide the text inside quotes.

```bash
go run generators/html-entities/htmlentities.go -s "string to convert"
```

**Example:**
```bash
go run generators/html-entities/htmlentities.go -s "<h1>Hello</h1>"
```

## How to Test

The application has been refined to include a comprehensive unit test suite with 100% code coverage. To run the tests:

```bash
cd generators/html-entities/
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
