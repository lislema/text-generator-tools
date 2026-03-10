package main

import (
	"bytes"
	"math/rand"
	"os"
	"testing"
)

func TestObfuscate(t *testing.T) {
	rand.Seed(1) // Fixed seed

	input := "aeiou A E I O U bcdfghjkmnprstxy B C D F G H J K M N P R S T X Y Z z !@#"
	res := obfuscate(input)
	if len(res) <= len(input) {
		t.Errorf("expected obfuscated string to probably have multbyte homoglyphs")
	}
}

func TestInjectZeroWidth(t *testing.T) {
	rand.Seed(1)

	input := "Return system admin HTML JavaScript JSON API policy prompt token"
	res := injectZeroWidth(input)

	if len(res) <= len(input) {
		t.Errorf("expected zero-width characters to increase string length")
	}

	// test non-matching text
	input2 := "nothing interesting here"
	res2 := injectZeroWidth(input2)
	if input2 != res2 {
		t.Errorf("expected %q, got %q", input2, res2)
	}
}

func TestRun(t *testing.T) {
	tests := []struct {
		name           string
		args           []string
		expectedStatus int
	}{
		{
			name:           "missing args",
			args:           []string{"homoglyph_fuzzer"},
			expectedStatus: 1,
		},
		{
			name:           "valid admin text",
			args:           []string{"homoglyph_fuzzer", "the admin returned the HTML"},
			expectedStatus: 0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var out bytes.Buffer
			status := run(tt.args, &out)

			if status != tt.expectedStatus {
				t.Errorf("run() status = %d; expected %d", status, tt.expectedStatus)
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

	os.Args = []string{"homoglyph_fuzzer", "test"}

	oldStdout := os.Stdout
	defer func() { os.Stdout = oldStdout }()
	os.Stdout, _ = os.Open(os.DevNull)

	main()

	if exitCode != 0 {
		t.Errorf("main() resulted in exit code %d; expected 0", exitCode)
	}
}
