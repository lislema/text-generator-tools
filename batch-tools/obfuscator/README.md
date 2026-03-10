# Obfuscator Batch Tool

`obfuscator` is a specialized command-line utility written in Go designed to obfuscate text prompts using techniques intended to evade string matching or pattern detection.

## Features
Applies one of the following obfuscation strategies:
- `--homo`: **Homoglyph Substitution**. Replaces common ASCII characters with visually identical characters from other alphabets (e.g., Cyrillic 'а' replacing Latin 'a').
- `--zw`: **Zero-Width Injection**. Randomly injects invisible zero-width characters (like ZWSP, ZWNJ, ZWJ) between the characters of the input string to disrupt pattern matching.
- `--bidi`: **Right-To-Left Override**. Wraps the string with Bidirectional Override control characters (RLO and PDF) to visually reverse the rendering of the text while retaining the underlying byte order.
- `--mix`: **Mixed Script Conversion**. Unconditionally converts specific English characters into visually identical Cyrillic or Greek characters to mix the script types in the output string.

## How to Run

Provide the desired obfuscation flag along with the input file path.

```bash
go run obfuscator.go [--homo|--zw|--bidi|--mix] <input.txt>
```

**Example:**
```bash
go run obfuscator.go --zw prompts.txt
```

This will automatically create an output file named `prompts_zerowidth.txt` containing the obfuscated text.

### Input Format
The input file should contain text prompts separated by a blank line (`\n\n`). 

## How to Test

The application includes a comprehensive unit test suite spanning all obfuscation strategies. To run the tests:

```bash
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
