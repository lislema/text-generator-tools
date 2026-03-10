# ROT13 Cipher

`rot13` is a simple command-line cryptography utility written in Go that encodes and decodes strings using the standard ROT13 substitution cipher. 

## Features
- Applies the ROT13 cipher to all sequential alphabetical characters.
- Non-alphabetical characters (numbers, symbols, spaces) are completely preserved.
- Can be used interchangeably to both encode and decode.

## How to Run

To run the program, use the `go run` command, specify the `-s` flag, and input your text. 

```bash
go run generators/rot13/rot13.go -s "text to encode or decode"
```

**Example:**
```bash
go run generators/rot13/rot13.go -s "Hello World!"
```

## How to Test

The application has been refined to include a comprehensive unit test suite with 100% code coverage. To run the tests:

```bash
cd generators/rot13/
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
