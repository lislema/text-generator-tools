package main

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
)

func TestReverse(t *testing.T) {
	if reverse("hello") != "olleh" {
		t.Errorf("reverse failed")
	}
	if reverse("日本語") != "語本日" {
		t.Errorf("reverse failed on multibyte")
	}
}

func TestProcessBatch(t *testing.T) {
	dir := t.TempDir()
	inPath := filepath.Join(dir, "in.txt")
	outPath := filepath.Join(dir, "out.txt")

	os.WriteFile(inPath, []byte("hello\nworld\n"), 0644)

	err := processBatch(inPath, outPath)
	if err != nil {
		t.Errorf("expected no error, got %v", err)
	}

	res, _ := os.ReadFile(outPath)
	if string(res) != "olleh\ndlrow\n" {
		t.Errorf("expected olleh dlrow, got %q", string(res))
	}

	// Read error
	err = processBatch("non_existent.txt", outPath)
	if err == nil {
		t.Errorf("expected error")
	}

	// Write error
	err = processBatch(inPath, "/invalid/dir/out.txt")
	if err == nil {
		t.Errorf("expected error")
	}
}

func TestRun(t *testing.T) {
	dir := t.TempDir()
	inPath := filepath.Join(dir, "in.txt")
	outPath := filepath.Join(dir, "out.txt")
	os.WriteFile(inPath, []byte("hello"), 0644)

	tests := []struct {
		name           string
		args           []string
		expectedStatus int
	}{
		{"no args", []string{"rev"}, 1},
		{"invalid flag", []string{"rev", "-invalid"}, 1},
		{"both s and b", []string{"rev", "-s", "A", "-b"}, 1},
		{"single mode", []string{"rev", "-s", "hello"}, 0},
		{"batch missing docs", []string{"rev", "-b"}, 1},
		{"batch valid args", []string{"rev", "-b", inPath, outPath}, 0},
		{"batch error path", []string{"rev", "-b", "nonexistent", outPath}, 1},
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

	os.Args = []string{"rev", "-s", "A"}

	oldStdout := os.Stdout
	defer func() { os.Stdout = oldStdout }()
	os.Stdout, _ = os.Open(os.DevNull)

	main()

	if exitCode != 0 {
		t.Errorf("main() resulted in exit code %d; expected 0", exitCode)
	}
}
