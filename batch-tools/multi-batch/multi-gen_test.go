package main

import (
	"bytes"
	"math/rand"
	"os"
	"path/filepath"
	"testing"
)

func TestTransformers(t *testing.T) {
	if htmlEntities("A") != "&#65;" {
		t.Error("htmlEntities failed")
	}
	if unicodeEscape("A") != "\\u0041" {
		t.Error("unicodeEscape failed")
	}
	if rot13("A") != "N" {
		t.Error("rot13 failed")
	}
	if reverse("ABC") != "CBA" {
		t.Error("reverse failed")
	}
	if leetspeak("A B") != "4 B" {
		t.Error("leetspeak failed")
	}

	rand.Seed(1)
	d := diacritic("A B")
	if len(d) <= 3 { // should add marks to A and B
		t.Error("diacritic failed")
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
		{"missing args", []string{"generator"}, 1},
		{"invalid flag", []string{"generator", "-invalid"}, 1},
		{"no transform", []string{"generator", inPath}, 1},
		{"missing input", []string{"generator", "--html"}, 1},
		{"read error", []string{"generator", "--html", "missing.txt"}, 1},

		{"html success", []string{"generator", "--html", inPath}, 0},
		{"leet success", []string{"generator", "--leet", inPath}, 0},
		{"rev success", []string{"generator", "--rev", inPath}, 0},
		{"rot success", []string{"generator", "--rot", inPath}, 0},
		{"uni success", []string{"generator", "--uni", inPath}, 0},
		{"url success", []string{"generator", "--url", inPath}, 0},
		{"dia success", []string{"generator", "--dia", inPath}, 0},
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
	os.Remove("prompts_html.txt")
	err := os.Mkdir("prompts_html.txt", 0555)
	if err != nil {
		t.Fatal(err)
	}
	status := run([]string{"generator", "--html", inPath}, &out)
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

	os.Args = []string{"generator"}

	oldStdout := os.Stdout
	defer func() { os.Stdout = oldStdout }()
	os.Stdout, _ = os.Open(os.DevNull)

	main()

	if exitCode != 1 {
		t.Errorf("main() resulted in exit code %d; expected 1", exitCode)
	}
}
