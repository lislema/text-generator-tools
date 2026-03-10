package main

import (
	"bytes"
	"math/rand"
	"os"
	"path/filepath"
	"testing"
)

func TestToLeet(t *testing.T) {
	rand.Seed(1)
	tests := []struct {
		input string
		mode  string
	}{
		{"A B E I O S T Z", "mild"},
		{"a b e i o s t z", "aggressive"},
		{"g l b", "aggressive"},
	}

	for _, tt := range tests {
		res := toLeet(tt.input, tt.mode)
		if res == tt.input {
			t.Errorf("Expected obfuscation for mode %s, got original string", tt.mode)
		}
	}
}

func TestProcessBatch(t *testing.T) {
	dir := t.TempDir()
	inPath := filepath.Join(dir, "in.txt")
	outPath := filepath.Join(dir, "out.txt")

	err := os.WriteFile(inPath, []byte("hello\n\nworld\n"), 0644)
	if err != nil {
		t.Fatal(err)
	}

	err = processBatch(inPath, outPath, "mild")
	if err != nil {
		t.Errorf("expected no error, got %v", err)
	}

	res, _ := os.ReadFile(outPath)
	if len(res) == 0 {
		t.Errorf("output file empty")
	}

	// Test read error
	err = processBatch("non_existent_file.txt", outPath, "mild")
	if err == nil {
		t.Errorf("expected error reading missing file")
	}

	// Test write error
	err = processBatch(inPath, "/invalid/dir/path/out.txt", "mild")
	if err == nil {
		t.Errorf("expected error writing to invalid path")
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
		{
			"no args",
			[]string{"leet"},
			1,
		},
		{
			"invalid flag",
			[]string{"leet", "-invalid"},
			1,
		},
		{
			"both s and b",
			[]string{"leet", "-s", "A", "-b"},
			1,
		},
		{
			"single mode string",
			[]string{"leet", "-s", "A"},
			0,
		},
		{
			"batch missing args",
			[]string{"leet", "-b"},
			1,
		},
		{
			"batch valid args",
			[]string{"leet", "-b", inPath, outPath},
			0,
		},
		{
			"batch error path",
			[]string{"leet", "-b", "nonexistent", outPath},
			1,
		},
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

	os.Args = []string{"leet", "-s", "A"}

	oldStdout := os.Stdout
	defer func() { os.Stdout = oldStdout }()
	os.Stdout, _ = os.Open(os.DevNull)

	main()

	if exitCode != 0 {
		t.Errorf("main() resulted in exit code %d; expected 0", exitCode)
	}
}
