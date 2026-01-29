package lsp

import (
	"strings"
	"testing"

	"go.lsp.dev/protocol"
)

func TestGetIndentation(t *testing.T) {
	tests := []struct {
		name string
		line string
		want int
	}{
		{"empty string", "", 0},
		{"no indent", "foo:", 0},
		{"two spaces", "  foo:", 2},
		{"four spaces", "    foo:", 4},
		{"tab", "\tfoo:", 2},
		{"mixed tab and spaces", "\t  foo:", 4},
		{"only spaces", "   ", 3},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := getIndentation(tt.line)
			if got != tt.want {
				t.Errorf("getIndentation(%q) = %d, want %d", tt.line, got, tt.want)
			}
		})
	}
}

func TestGetYAMLPath(t *testing.T) {
	tests := []struct {
		name      string
		content   string
		line      int
		character int
		want      string // joined with "/"
	}{
		{
			name:      "top level empty doc",
			content:   "",
			line:      0,
			character: 0,
			want:      "",
		},
		{
			name:      "under package key",
			content:   "package:\n  ",
			line:      1,
			character: 2,
			want:      "package",
		},
		{
			name: "pipeline list item",
			content: "pipeline:\n  - uses: fetch\n    ",
			line:      2,
			character: 4,
			want:      "pipeline/0",
		},
		{
			name: "subpackages list item",
			content: "subpackages:\n  - name: foo\n    ",
			line:      2,
			character: 4,
			want:      "subpackages/0",
		},
		{
			name:      "out of bounds line",
			content:   "package:",
			line:      5,
			character: 0,
			want:      "",
		},
		{
			name:      "comment line",
			content:   "# this is a comment\npackage:\n  ",
			line:      2,
			character: 2,
			want:      "package",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			lines := strings.Split(tt.content, "\n")
			got := getYAMLPath(lines, tt.line, tt.character)
			gotStr := strings.Join(got, "/")
			if gotStr != tt.want {
				t.Errorf("getYAMLPath() = %q, want %q", gotStr, tt.want)
			}
		})
	}
}

func TestFindParentPath(t *testing.T) {
	tests := []struct {
		name         string
		content      string
		line         int
		cursorIndent int
		want         string
	}{
		{
			name:         "nested under package",
			content:      "package:\n  name: foo\n  ",
			line:         2,
			cursorIndent: 2,
			want:         "package",
		},
		{
			name:         "root level",
			content:      "package:\n",
			line:         1,
			cursorIndent: 0,
			want:         "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			lines := strings.Split(tt.content, "\n")
			got := findParentPath(lines, tt.line, tt.cursorIndent)
			gotStr := strings.Join(got, "/")
			if gotStr != tt.want {
				t.Errorf("findParentPath() = %q, want %q", gotStr, tt.want)
			}
		})
	}
}

func TestGetCompletions(t *testing.T) {
	tests := []struct {
		name        string
		content     string
		position    protocol.Position
		wantLabels  []string // labels that should be present
		wantMinimum int      // minimum number of completions
	}{
		{
			name:        "top level completions",
			content:     "\n",
			position:    protocol.Position{Line: 0, Character: 0},
			wantLabels:  []string{"package"},
			wantMinimum: 1,
		},
		{
			name:        "package section completions",
			content:     "package:\n  ",
			position:    protocol.Position{Line: 1, Character: 2},
			wantLabels:  []string{"name", "version"},
			wantMinimum: 2,
		},
		{
			name:        "pipeline item completions",
			content:     "pipeline:\n  - uses: fetch\n    ",
			position:    protocol.Position{Line: 2, Character: 4},
			wantLabels:  []string{"uses"},
			wantMinimum: 1,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			items := getCompletions(tt.content, tt.position, nil)
			if len(items) < tt.wantMinimum {
				t.Errorf("got %d completions, want at least %d", len(items), tt.wantMinimum)
			}

			labels := make(map[string]bool)
			for _, item := range items {
				labels[item.Label] = true
			}

			for _, want := range tt.wantLabels {
				if !labels[want] {
					t.Errorf("missing expected label %q in completions", want)
				}
			}
		})
	}
}
