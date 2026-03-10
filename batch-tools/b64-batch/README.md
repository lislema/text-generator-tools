# Base64 Batch Encoder

`b64-batch` is a command-line utility written in Go that reads text prompts from an input file, encodes each prompt into a Base64 string, and writes the results to an output file. 

## Features
- Reads multiple text prompts separated by empty lines.
- Safe handling of different line endings (`\r\n` and `\n`).
- Encodes each individual block of text into standard Base64.
- Outputs the encoded strings separated by empty lines.

## How to Run

To run the program, use the `go run` command and provide the path to the input text file and the desired output text file.

```bash
go run b64-batch.go <input_file.txt> <output_file.txt>
```

**Example:**
```bash
go run b64-batch.go prompts.txt encoded_prompts.txt
```

### Input Format
The input file should contain text prompts separated by a blank line (`\n\n`). For example:

```text
First prompt to encode

Second prompt to encode

Third prompt to encode
```

## How to Test

The application includes a comprehensive unit test suite with 100% code coverage. To run the tests:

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
