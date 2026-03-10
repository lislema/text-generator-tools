package main

import (
	"bytes"
	"os"
	"testing"
)

func TestEncodeBase32(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{
			name:     "basic lowercase",
			input:    "hello",
			expected: "NBSWY3DP",
		},
		{
			name:     "empty string",
			input:    "",
			expected: "",
		},
		{
			name:     "with_spaces",
			input:    "hello world",
			expected: "NBSWY3DPEB3W64TMMQ======", // padded
		},
		{
			name:     "numbers_and_symbols",
			input:    "123!@#",
			expected: "GEZDGIKAEM======",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := encodeBase32(tt.input)
			if result != tt.expected {
				t.Errorf("encodeBase32(%q) = %q; expected %q", tt.input, result, tt.expected)
			}
		})
	}
}

func TestRun(t *testing.T) {
	tests := []struct {
		name           string
		args           []string
		expectedStatus int
		expectedOutput string
	}{
		{
			name:           "missing arguments",
			args:           []string{"./base32_encode"},
			expectedStatus: 1,
			expectedOutput: "Usage: ./base32_encode \"string to encode\"\n",
		},
		{
			name:           "valid argument",
			args:           []string{"./base32_encode", "hello"},
			expectedStatus: 0,
			expectedOutput: "Input:   hello\nBase32:  NBSWY3DP\n",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var out bytes.Buffer
			status := run(tt.args, &out)

			if status != tt.expectedStatus {
				t.Errorf("run() returned status %d; expected %d", status, tt.expectedStatus)
			}

			if out.String() != tt.expectedOutput {
				t.Errorf("run() output = %q; expected %q", out.String(), tt.expectedOutput)
			}
		})
	}
}

func TestMainFunction(t *testing.T) {
	oldArgs := os.Args
	oldExit := exitFunc

	defer func() {
		os.Args = oldArgs
		exitFunc = oldExit
	}()

	var exitCode int
	exitFunc = func(code int) {
		exitCode = code
	}

	// Test case covering main() directly
	os.Args = []string{"./base32_encode", "demo"}

	// Suppress regular stdout for main()
	oldStdout := os.Stdout
	defer func() { os.Stdout = oldStdout }()
	os.Stdout, _ = os.Open(os.DevNull)

	main()

	if exitCode != 0 {
		t.Errorf("main() resulted in exit code %d; expected 0", exitCode)
	}
}
