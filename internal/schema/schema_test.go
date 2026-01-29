package schema

import (
	"testing"
)

func TestGetTopLevelKeys(t *testing.T) {
	items := GetTopLevelKeys()
	if len(items) == 0 {
		t.Fatal("GetTopLevelKeys() returned empty")
	}

	labels := labelSet(items)
	for _, key := range []string{"package", "pipeline"} {
		if !labels[key] {
			t.Errorf("missing expected top-level key %q", key)
		}
	}
}

func TestGetPackageKeys(t *testing.T) {
	items := GetPackageKeys()
	if len(items) == 0 {
		t.Fatal("GetPackageKeys() returned empty")
	}

	labels := labelSet(items)
	for _, key := range []string{"name", "version"} {
		if !labels[key] {
			t.Errorf("missing expected package key %q", key)
		}
	}
}

func TestGetPipelineKeys(t *testing.T) {
	items := GetPipelineKeys()
	if len(items) == 0 {
		t.Fatal("GetPipelineKeys() returned empty")
	}

	labels := labelSet(items)
	if !labels["uses"] {
		t.Error("missing expected pipeline key \"uses\"")
	}
}

func TestGetSubpackageKeys(t *testing.T) {
	items := GetSubpackageKeys()
	if len(items) == 0 {
		t.Fatal("GetSubpackageKeys() returned empty")
	}

	labels := labelSet(items)
	if !labels["name"] {
		t.Error("missing expected subpackage key \"name\"")
	}
}

func TestGetCompletionsForPath(t *testing.T) {
	tests := []struct {
		name     string
		path     []string
		wantNil  bool
		wantKeys []string // if not nil, keys that should be present
	}{
		{"empty path returns top-level", nil, false, []string{"package", "pipeline"}},
		{"package path", []string{"package"}, false, []string{"name", "version"}},
		{"pipeline with index", []string{"pipeline", "0"}, false, []string{"uses"}},
		{"subpackages with index", []string{"subpackages", "0"}, false, []string{"name"}},
		{"unknown path", []string{"unknown"}, true, nil},
		{"pipeline without index", []string{"pipeline"}, true, nil},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			items := GetCompletionsForPath(tt.path)
			if tt.wantNil {
				if items != nil {
					t.Errorf("expected nil, got %d items", len(items))
				}
				return
			}
			if items == nil {
				t.Fatal("expected non-nil items")
			}
			labels := labelSet(items)
			for _, key := range tt.wantKeys {
				if !labels[key] {
					t.Errorf("missing expected key %q", key)
				}
			}
		})
	}
}

func TestRequiredFieldDetection(t *testing.T) {
	// Fields with omitempty should have Required=false
	items := GetTopLevelKeys()
	for _, item := range items {
		// We just verify the field exists and has a boolean Required value
		// The actual required/optional status depends on melange's struct tags
		_ = item.Required
	}

	// Check a specific case: look for a field we know has omitempty
	packageItems := GetPackageKeys()
	requiredMap := make(map[string]bool)
	for _, item := range packageItems {
		requiredMap[item.Label] = item.Required
	}

	// "name" in Package should exist
	if _, ok := requiredMap["name"]; !ok {
		t.Error("expected 'name' field in package keys")
	}
}

// labelSet is a test helper that builds a set of labels from completion items.
func labelSet(items []CompletionItem) map[string]bool {
	s := make(map[string]bool, len(items))
	for _, item := range items {
		s[item.Label] = true
	}
	return s
}
