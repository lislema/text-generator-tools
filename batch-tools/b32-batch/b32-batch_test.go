package main

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
)

func TestRun(t *testing.T) {
	dir := t.TempDir()
	inPath := filepath.Join(dir, "input.txt")
	outPath := filepath.Join(dir, "output.txt")
	os.WriteFile(inPath, []byte("hello\n\nworld\n"), 0644)

	inPathEmptyLines := filepath.Join(dir, "input_empty.txt")
	os.WriteFile(inPathEmptyLines, []byte("\n\n \n\n"), 0644)

	tests := []struct {
		name           string
		args           []string
		expectedStatus int
	}{
		{"missing args", []string{"b32-batch"}, 1},
		{"missing output file", []string{"b32-batch", "in.txt"}, 1},
		{"input file not found", []string{"b32-batch", "missing.txt", outPath}, 1},
		{"write error", []string{"b32-batch", inPath, "/invalid/dir/path/out.txt"}, 1},
		{"valid args", []string{"b32-batch", inPath, outPath}, 0},
		{"empty prompts skipping", []string{"b32-batch", inPathEmptyLines, outPath}, 0},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var out bytes.Buffer
			status := run(tt.args, &out)

			if status != tt.expectedStatus {
				t.Errorf("run(%v) status = %d; expected %d. output: %s", tt.args, status, tt.expectedStatus, out.String())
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

	os.Args = []string{"b32-batch"}

	oldStdout := os.Stdout
	defer func() { os.Stdout = oldStdout }()
	os.Stdout, _ = os.Open(os.DevNull)

	main()

	if exitCode != 1 { // Should exit 1 because missing args
		t.Errorf("main() resulted in exit code %d; expected 1", exitCode)
	}
}
