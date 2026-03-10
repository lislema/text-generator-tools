# LaTeX JSON Escaper

`latexjson` is a utility tool written in Go to safely escape raw LaTeX mathematical expressions into a JSON-safe string format by properly encoding backslashes and special characters.

## Features
- Escapes LaTeX characters seamlessly to prepare them for embedding directly into JSON fields.
- Accessible and easy-to-use via a simple command-line flag (`-latex`).

## How to Run

To run the program, use the `go run` command with the `-latex` flag and provide the expression in quotes.

```bash
go run generators/escape-Latex/escape-latex.go -latex "expression"
```

**Example:**
```bash
go run generators/escape-Latex/escape-latex.go -latex "\exists p \; (P(p) \land R(p))"
```

## How to Test

The application has been refined to include a comprehensive unit test suite with 100% code coverage. To run the tests:

```bash
cd generators/escape-Latex/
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
