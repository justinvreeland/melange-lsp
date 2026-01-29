package lsp

import (
	"testing"

	"go.lsp.dev/protocol"
)

func TestParseDocumentSymbols(t *testing.T) {
	tests := []struct {
		name       string
		content    string
		wantCount  int
		wantFirst  string // expected name of first symbol
		wantKind   protocol.SymbolKind
	}{
		{
			name: "package symbol",
			content: `package:
  name: test-package
  version: 1.0.0
  epoch: 0`,
			wantCount: 1,
			wantFirst: "test-package",
			wantKind:  protocol.SymbolKindPackage,
		},
		{
			name: "pipeline with named step",
			content: `package:
  name: foo
  version: 1.0.0
  epoch: 0
pipeline:
  - name: build step
    runs: make`,
			wantCount: 2, // package + pipeline step
			wantFirst: "foo",
		},
		{
			name: "pipeline with uses-only step",
			content: `package:
  name: foo
  version: 1.0.0
  epoch: 0
pipeline:
  - uses: fetch`,
			wantCount: 2,
		},
		{
			name: "pipeline with anonymous step",
			content: `package:
  name: foo
  version: 1.0.0
  epoch: 0
pipeline:
  - runs: echo hello`,
			wantCount: 2,
		},
		{
			name: "subpackages",
			content: `package:
  name: foo
  version: 1.0.0
  epoch: 0
subpackages:
  - name: foo-dev`,
			wantCount: 2, // package + subpackage
		},
		{
			name:      "invalid YAML",
			content:   ":\n  :\n[invalid",
			wantCount: 0,
		},
		{
			name:      "empty document",
			content:   "",
			wantCount: 0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			symbols := parseDocumentSymbols(tt.content)
			if len(symbols) != tt.wantCount {
				t.Errorf("got %d symbols, want %d", len(symbols), tt.wantCount)
			}

			if tt.wantFirst != "" && len(symbols) > 0 {
				ds, ok := symbols[0].(protocol.DocumentSymbol)
				if !ok {
					t.Fatal("first symbol is not a DocumentSymbol")
				}
				if ds.Name != tt.wantFirst {
					t.Errorf("first symbol name = %q, want %q", ds.Name, tt.wantFirst)
				}
			}

			if tt.wantKind != 0 && len(symbols) > 0 {
				ds := symbols[0].(protocol.DocumentSymbol)
				if ds.Kind != tt.wantKind {
					t.Errorf("first symbol kind = %v, want %v", ds.Kind, tt.wantKind)
				}
			}
		})
	}
}
