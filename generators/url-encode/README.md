# URL Encoder

`urlencode` is a command-line utility written in Go designed to safely URL encode standard strings converting unsafe characters (like spaces, hashes, or plus signs) into their safe percent-encoded format.

## Features
- Fully compatible URL Query Escaping to encode strings rapidly from CLI parameters.
- Utilizes the `net/url` package for RFC 3986 compliant encoding.

## How to Run

To run the program, use the `go run` command with the `-s` flag and provide the string in quotes.

```bash
go run generators/url-encode/urlencode.go -s "string to URL encode"
```

**Example:**
```bash
go run generators/url-encode/urlencode.go -s "Hello World !?#"
```

## How to Test

The application has been refined to include a comprehensive unit test suite with 100% code coverage. To run the tests:

```bash
cd generators/url-encode/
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
