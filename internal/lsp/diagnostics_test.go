package lsp

import (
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

func TestValidateDocument(t *testing.T) {
	tests := []struct {
		name        string
		content     string
		wantMinDiag int // minimum expected diagnostics
		wantMaxDiag int // maximum expected diagnostics (-1 = no upper bound)
	}{
		{
			name: "valid minimal config",
			content: `package:
  name: test-package
  version: 1.0.0
  epoch: 0`,
			wantMinDiag: 0,
			wantMaxDiag: 0,
		},
		{
			name:        "invalid YAML",
			content:     ":\n  :\n[invalid",
			wantMinDiag: 1,
			wantMaxDiag: -1,
		},
		{
			name:        "empty content",
			content:     "",
			wantMinDiag: 0,
			wantMaxDiag: -1, // just verify no panic
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			diags := ValidateDocument("file:///test.yaml", tt.content)
			count := len(diags)

			if count < tt.wantMinDiag {
				t.Errorf("got %d diagnostics, want at least %d", count, tt.wantMinDiag)
			}
			if tt.wantMaxDiag >= 0 && count > tt.wantMaxDiag {
				t.Errorf("got %d diagnostics, want at most %d", count, tt.wantMaxDiag)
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

func TestDiagnosticForError(t *testing.T) {
	// Feed invalid melange YAML to get diagnostics
	content := `package:
  name: test
  version: 1.0.0
  epoch: not-a-number`

	diags := ValidateDocument("file:///test.yaml", content)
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

	// Current behavior: all ranges are {0,0}→{0,0} (line extraction not yet implemented)
	zeroPos := protocol.Position{Line: 0, Character: 0}
	if d.Range.Start != zeroPos || d.Range.End != zeroPos {
		t.Errorf("expected zero range {0,0}→{0,0}, got {%d,%d}→{%d,%d}",
			d.Range.Start.Line, d.Range.Start.Character,
			d.Range.End.Line, d.Range.End.Character)
	}
}
