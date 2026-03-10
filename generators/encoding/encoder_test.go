package main

import (
	"bytes"
	"os"
	"testing"
)

func TestEncoders(t *testing.T) {
	if toBinary("A") != "01000001 " {
		t.Errorf("toBinary failed")
	}
	if toOctal("A") != "101 " {
		t.Errorf("toOctal failed")
	}
	if toHex("A") != "41 " {
		t.Errorf("toHex failed")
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
			args:           []string{"encoder"},
			expectedStatus: 1,
			expectedOutput: "Usage:\n  encoder -bin \"string\"\n  encoder -oct \"string\"\n  encoder -hex \"string\"\n",
		},
		{
			name:           "missing flag",
			args:           []string{"encoder", "hello"},
			expectedStatus: 1,
			expectedOutput: "Specify one of: -bin -oct -hex\n",
		},
		{
			name:           "bin flag",
			args:           []string{"encoder", "-bin", "A"},
			expectedStatus: 0,
			expectedOutput: "01000001 \n",
		},
		{
			name:           "oct flag",
			args:           []string{"encoder", "-oct", "A"},
			expectedStatus: 0,
			expectedOutput: "101 \n",
		},
		{
			name:           "hex flag",
			args:           []string{"encoder", "-hex", "A"},
			expectedStatus: 0,
			expectedOutput: "41 \n",
		},
		{
			name:           "invalid flag",
			args:           []string{"encoder", "-invalid"},
			expectedStatus: 1,
			expectedOutput: "flag provided but not defined: -invalid\nUsage of encoder:\n  -bin\n    \tencode to binary\n  -hex\n    \tencode to hexadecimal\n  -oct\n    \tencode to octal\n",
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

	os.Args = []string{"encoder", "-bin", "A"}

	oldStdout := os.Stdout
	defer func() { os.Stdout = oldStdout }()
	os.Stdout, _ = os.Open(os.DevNull)

	main()

	if exitCode != 0 {
		t.Errorf("main() resulted in exit code %d; expected 0", exitCode)
	}
}
