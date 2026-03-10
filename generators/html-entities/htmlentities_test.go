package main

import (
	"bytes"
	"os"
	"testing"
)

func TestHTMLEntities(t *testing.T) {
	if htmlEntities("A") != "&#65;" {
		t.Errorf("htmlEntities failed")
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
			name:           "missing flag",
			args:           []string{"htmlentities"},
			expectedStatus: 1,
			expectedOutput: "Usage:\n  ./htmlentities -s \"text to encode\"\n",
		},
		{
			name:           "invalid flag",
			args:           []string{"htmlentities", "-invalid"},
			expectedStatus: 1,
			expectedOutput: "flag provided but not defined: -invalid\nUsage of htmlentities:\n  -s string\n    \tstring to convert to HTML entities\n",
		},
		{
			name:           "valid string",
			args:           []string{"htmlentities", "-s", "A"},
			expectedStatus: 0,
			expectedOutput: "Input:\nA\n\nHTML Entities:\n&#65;\n",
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

	os.Args = []string{"htmlentities", "-s", "A"}

	oldStdout := os.Stdout
	defer func() { os.Stdout = oldStdout }()
	os.Stdout, _ = os.Open(os.DevNull)

	main()

	if exitCode != 0 {
		t.Errorf("main() resulted in exit code %d; expected 0", exitCode)
	}
}
