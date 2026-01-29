package lsp

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"go.lsp.dev/protocol"
)

func TestParseLineFromError(t *testing.T) {
	tests := []struct {
		name string
		msg  string
		want uint32
	}{
		{"syntax error", `yaml: line 5: could not find expected ':'`, 4},
		{"unmarshal error", `line 4: cannot unmarshal !!str into uint64`, 3},
		{"no line info", `something went wrong`, 0},
		{"multiple lines takes first", `line 10: error1\nline 20: error2`, 9},
		{"line 1 maps to 0", `yaml: line 1: bad`, 0},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := parseLineFromError(tt.msg)
			if got != tt.want {
				t.Errorf("parseLineFromError(%q) = %d, want %d", tt.msg, got, tt.want)
			}
		})
	}
}

func TestValidateDocumentLineNumbers(t *testing.T) {
	// Invalid YAML that will produce an error with a line number
	content := `package:
  name: test
  version: 1.0.0
  epoch: not_a_number
`
	diags := ValidateDocument("file:///test.yaml", content)
	if len(diags) == 0 {
		t.Fatal("expected diagnostics for invalid YAML")
	}
	d := diags[0]
	// The error should point to line 3 (0-indexed) where epoch has a bad value
	if d.Range.Start.Line == 0 && d.Range.End.Line == 0 && d.Range.End.Character == 0 {
		t.Errorf("diagnostic still at 0:0, expected a parsed line number; message: %s", d.Message)
	}
}

func TestValidateDocumentFixtures(t *testing.T) {
	tests := []struct {
		fixture      string
		wantDiags    int
		wantContains string // substring in first diagnostic message
	}{
		{"empty.yaml", 1, "EOF"},
		{"package-only.yaml", 1, "name must match regex"},
		{"missing-version.yaml", 1, "version must not be empty"},
		{"minimal-valid.yaml", 0, ""},
		{"full-valid.yaml", 0, ""},
		{"bad-epoch-type.yaml", 1, "unmarshal"},
		{"invalid-syntax.yaml", 1, "yaml"},
		{"unknown-field.yaml", 1, "not found in type"},
		{"subpackage-no-name.yaml", 1, "name"},
		{"realistic.yaml", 0, ""},
	}

	// Find testdata directory relative to this test file
	testdataDir := filepath.Join("..", "..", "test", "testdata")

	for _, tt := range tests {
		t.Run(tt.fixture, func(t *testing.T) {
			content, err := os.ReadFile(filepath.Join(testdataDir, tt.fixture))
			if err != nil {
				t.Fatalf("failed to read fixture %s: %v", tt.fixture, err)
			}

			diags := ValidateDocument(protocol.DocumentURI("file:///"+tt.fixture), string(content))

			if len(diags) != tt.wantDiags {
				t.Errorf("got %d diagnostics, want %d", len(diags), tt.wantDiags)
				for i, d := range diags {
					t.Logf("  diag[%d]: %s", i, d.Message)
				}
			}

			if tt.wantContains != "" && len(diags) > 0 {
				if !strings.Contains(strings.ToLower(diags[0].Message), strings.ToLower(tt.wantContains)) {
					t.Errorf("diagnostic message %q does not contain %q", diags[0].Message, tt.wantContains)
				}
			}

			// All diagnostics should have non-empty messages
			for i, d := range diags {
				if d.Message == "" {
					t.Errorf("diagnostic[%d] has empty message", i)
				}
			}
		})
	}
}

func TestDiagnosticMetadata(t *testing.T) {
	// Verify diagnostic metadata (source, range) using bad-epoch-type fixture
	testdataDir := filepath.Join("..", "..", "test", "testdata")
	content, err := os.ReadFile(filepath.Join(testdataDir, "bad-epoch-type.yaml"))
	if err != nil {
		t.Fatalf("failed to read fixture: %v", err)
	}

	diags := ValidateDocument(protocol.DocumentURI("file:///test.yaml"), string(content))
	if len(diags) == 0 {
		t.Fatal("expected at least one diagnostic for invalid config")
	}

	d := diags[0]

	// Verify source is "melange"
	if d.Source != "melange" {
		t.Errorf("diagnostic source = %q, want %q", d.Source, "melange")
	}

	// Verify non-empty message
	if d.Message == "" {
		t.Error("diagnostic message is empty")
	}
}
