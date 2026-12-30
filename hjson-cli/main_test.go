package main

import (
	"encoding/json"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/hjson/hjson-go/v4"
)

func TestCLIPreservesNumberPrecision(t *testing.T) {
	binary := filepath.Join(t.TempDir(), "hjson-cli")
	if runtime.GOOS == "windows" {
		binary += ".exe"
	}
	if output, err := exec.Command("go", "build", "-o", binary, ".").CombinedOutput(); err != nil {
		t.Fatalf("build CLI: %v\n%s", err, output)
	}

	const input = `{"large":9007199254740993,"negative":-9007199254740993,"fraction":0.123456789012345678901,"text":"9007199254740993"}`
	for _, test := range []struct {
		name string
		args []string
	}{
		{"hjson", nil},
		{"formatted JSON", []string{"-j"}},
		{"compact JSON", []string{"-c"}},
		{"preserve key order", []string{"-preserveKeyOrder"}},
		{"preserve comments", []string{"-preserveComments"}},
		{"ordered JSON", []string{"-c", "-preserveKeyOrder"}},
	} {
		t.Run(test.name, func(t *testing.T) {
			cmd := exec.Command(binary, test.args...)
			cmd.Stdin = strings.NewReader(input)
			output, err := cmd.CombinedOutput()
			if err != nil {
				t.Fatalf("convert input: %v\n%s", err, output)
			}
			var values map[string]interface{}
			options := hjson.DefaultDecoderOptions()
			options.UseJSONNumber = true
			if err := hjson.UnmarshalWithOptions(output, &values, options); err != nil {
				t.Fatalf("decode output: %v\n%s", err, output)
			}
			want := map[string]interface{}{
				"large":    json.Number("9007199254740993"),
				"negative": json.Number("-9007199254740993"),
				"fraction": json.Number("0.123456789012345678901"),
				"text":     "9007199254740993",
			}
			for key, expected := range want {
				if got := values[key]; got != expected {
					t.Errorf("%s = %v (%T), want %v (%T)", key, got, got, expected, expected)
				}
			}
		})
	}
}
