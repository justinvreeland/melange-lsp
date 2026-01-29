package parser

import (
	"testing"
)

func TestParse(t *testing.T) {
	tests := []struct {
		name      string
		content   string
		wantErr   bool
		wantName  string
		wantSteps int
	}{
		{
			name: "valid config",
			content: `package:
  name: test-pkg
  version: 1.0.0
  epoch: 0
pipeline:
  - uses: fetch
  - name: build
    runs: make`,
			wantErr:   false,
			wantName:  "test-pkg",
			wantSteps: 2,
		},
		{
			name:    "invalid YAML",
			content: ":\n[invalid",
			wantErr: true,
		},
		{
			name:      "empty string",
			content:   "",
			wantErr:   false,
			wantName:  "",
			wantSteps: 0,
		},
		{
			name: "partial config",
			content: `package:
  name: partial-pkg`,
			wantErr:   false,
			wantName:  "partial-pkg",
			wantSteps: 0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg, err := Parse(tt.content)
			if (err != nil) != tt.wantErr {
				t.Fatalf("Parse() error = %v, wantErr %v", err, tt.wantErr)
			}
			if tt.wantErr {
				return
			}
			if cfg.Package.Name != tt.wantName {
				t.Errorf("Package.Name = %q, want %q", cfg.Package.Name, tt.wantName)
			}
			if len(cfg.Pipeline) != tt.wantSteps {
				t.Errorf("Pipeline has %d steps, want %d", len(cfg.Pipeline), tt.wantSteps)
			}
		})
	}
}
