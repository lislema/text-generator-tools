package main

import (
	"bytes"
	"math/rand"
	"os"
	"path/filepath"
	"testing"
)

func TestTransformers(t *testing.T) {
	rand.Seed(1) // Keep tests deterministic

	// Test homoglyph substitution
	h := homoglyph("a e o p c x y i b d Z")
	if len(h) <= len("a e o p c x y i b d Z") { // Multi-byte replacements increase string size
		t.Error("homoglyph substitution failed")
	}

	// Test zeroWidthInject
	zw := zeroWidthInject("hello world")
	if len(zw) <= len("hello world") { // Injecting ZW characters increases length
		t.Error("zeroWidthInject failed")
	}

	// Test bidiOverride
	bidi := bidiOverride("hello")
	runes := []rune(bidi)
	if runes[0] != '\u202E' || runes[len(runes)-1] != '\u202C' {
		t.Error("bidiOverride failed")
	}

	// Test mixedScript
	mix := mixedScript("a e o c Z")
	if mix == "a e o c Z" {
		t.Error("mixedScript failed to replace characters")
	}
}

func TestReadPrompts(t *testing.T) {
	dir := t.TempDir()
	inPath := filepath.Join(dir, "input.txt")
	os.WriteFile(inPath, []byte("prompt 1 part a\nprompt 1 part b\n\n \nprompt 2\n\n\n"), 0644)

	prompts, err := readPrompts(inPath)
	if err != nil {
		t.Fatal(err)
	}

	if len(prompts) != 2 {
		t.Fatalf("expected 2 prompts, got %d", len(prompts))
	}
	if prompts[0] != "prompt 1 part a prompt 1 part b" {
		t.Errorf("prompt 1 failed: %q", prompts[0])
	}
	if prompts[1] != "prompt 2" {
		t.Errorf("prompt 2 failed: %q", prompts[1])
	}

	// Open error
	_, err = readPrompts("missing.txt")
	if err == nil {
		t.Error("expected error for missing file")
	}
}

func TestRun(t *testing.T) {
	dir := t.TempDir()
	inPath := filepath.Join(dir, "input.txt")
	os.WriteFile(inPath, []byte("test\n"), 0644)

	// Keep tests isolated in their own working directory so output files don't clutter the project
	oldWd, _ := os.Getwd()
	os.Chdir(dir)
	defer os.Chdir(oldWd)

	tests := []struct {
		name           string
		args           []string
		expectedStatus int
	}{
		{"missing args", []string{"obfuscator"}, 1},
		{"invalid flag", []string{"obfuscator", "-invalid"}, 1},
		{"no transform selected", []string{"obfuscator", inPath}, 1},
		{"missing input file arg", []string{"obfuscator", "--homo"}, 1},
		{"read error", []string{"obfuscator", "--homo", "missing.txt"}, 1},

		{"homo success", []string{"obfuscator", "--homo", inPath}, 0},
		{"zw success", []string{"obfuscator", "--zw", inPath}, 0},
		{"bidi success", []string{"obfuscator", "--bidi", inPath}, 0},
		{"mix success", []string{"obfuscator", "--mix", inPath}, 0},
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

	// Create failure manually
	var out bytes.Buffer
	// Create a dummy dir to block file creating
	os.Remove("prompts_homoglyph.txt")
	err := os.Mkdir("prompts_homoglyph.txt", 0555)
	if err != nil {
		t.Fatal(err)
	}
	status := run([]string{"obfuscator", "--homo", inPath}, &out)
	if status != 1 {
		t.Errorf("expected file creation error, got status %d", status)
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

	os.Args = []string{"obfuscator"}

	oldStdout := os.Stdout
	defer func() { os.Stdout = oldStdout }()
	os.Stdout, _ = os.Open(os.DevNull)

	main()

	if exitCode != 1 {
		t.Errorf("main() resulted in exit code %d; expected 1", exitCode)
	}
}
