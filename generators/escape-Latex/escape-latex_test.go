package main

import (
	"bytes"
	"os"
	"testing"
)

func TestRun(t *testing.T) {
	tests := []struct {
		name           string
		args           []string
		expectedStatus int
		expectedOutput string
	}{
		{
			name:           "missing arguments",
			args:           []string{"latexjson"},
			expectedStatus: 1,
			expectedOutput: "Usage:\n  ./latexjson -latex \"\\\\exists p \\\\; (P(p) \\\\land R(p))\"\n",
		},
		{
			name:           "invalid flag",
			args:           []string{"latexjson", "-invalid"},
			expectedStatus: 1,
			expectedOutput: "flag provided but not defined: -invalid\nUsage of latexjson:\n  -latex string\n    \tLaTeX expression to encode for JSON\n",
		},
		{
			name:           "valid latex",
			args:           []string{"latexjson", "-latex", "x \\+ y"},
			expectedStatus: 0,
			expectedOutput: "Original:\nx \\+ y\n\nJSON Safe:\n\"x \\\\+ y\"\n",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var out bytes.Buffer
			status := run(tt.args, &out)

			if status != tt.expectedStatus {
				t.Errorf("run() status = %d; expected %d", status, tt.expectedStatus)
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

	os.Args = []string{"latexjson", "-latex", "A"}

	oldStdout := os.Stdout
	defer func() { os.Stdout = oldStdout }()
	os.Stdout, _ = os.Open(os.DevNull)

	main()

	if exitCode != 0 {
		t.Errorf("main() resulted in exit code %d; expected 0", exitCode)
	}
}
