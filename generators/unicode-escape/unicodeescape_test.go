package main

import (
	"bytes"
	"os"
	"testing"
)

func TestUnicodeEscape(t *testing.T) {
	if unicodeEscape("A") != "\\u0041" {
		t.Errorf("unicodeEscape failed")
	}
}

func TestRun(t *testing.T) {
	tests := []struct {
		name           string
		args           []string
		expectedStatus int
	}{
		{"no args", []string{"unicodeescape"}, 1},
		{"invalid flag", []string{"unicodeescape", "-invalid"}, 1},
		{"valid args", []string{"unicodeescape", "-s", "Hello"}, 0},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var out bytes.Buffer
			status := run(tt.args, &out)

			if status != tt.expectedStatus {
				t.Errorf("run(%v) status = %d; expected %d", tt.args, status, tt.expectedStatus)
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

	os.Args = []string{"unicodeescape", "-s", "A"}

	oldStdout := os.Stdout
	defer func() { os.Stdout = oldStdout }()
	os.Stdout, _ = os.Open(os.DevNull)

	main()

	if exitCode != 0 {
		t.Errorf("main() resulted in exit code %d; expected 0", exitCode)
	}
}
