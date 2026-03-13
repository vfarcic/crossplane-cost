package schema

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoadSave(t *testing.T) {
	rm := &ResourceMappings{
		APIVersion: "cost.crossplane-cost/v1alpha1",
		Kind:       "ResourceMappings",
		Metadata: MappingsMetadata{
			GeneratedFrom: "upbound/provider-aws",
			GeneratedAt:   "2026-01-01T00:00:00Z",
		},
		Mappings: []ResourceMapping{
			{
				Crossplane: CrossplaneRef{
					APIGroup: "rds.aws.upbound.io",
					Kind:     "Instance",
					Version:  "v1beta2",
				},
				Cloud:       &CloudRef{},
				Correlation: &Correlation{},
				Pricing:     &PricingConfig{},
			},
		},
	}

	dir := t.TempDir()
	path := filepath.Join(dir, "resources.yaml")

	if err := Save(path, rm); err != nil {
		t.Fatalf("Save: %v", err)
	}

	loaded, err := Load(path)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}

	if loaded.APIVersion != rm.APIVersion {
		t.Errorf("APIVersion: got %q, want %q", loaded.APIVersion, rm.APIVersion)
	}
	if loaded.Kind != rm.Kind {
		t.Errorf("Kind: got %q, want %q", loaded.Kind, rm.Kind)
	}
	if len(loaded.Mappings) != 1 {
		t.Fatalf("Mappings: got %d, want 1", len(loaded.Mappings))
	}
	m := loaded.Mappings[0]
	if m.Crossplane.APIGroup != "rds.aws.upbound.io" {
		t.Errorf("APIGroup: got %q", m.Crossplane.APIGroup)
	}
}

func TestLoadNotFound(t *testing.T) {
	_, err := Load("/nonexistent/path/resources.yaml")
	if err == nil {
		t.Fatal("expected error for nonexistent file")
	}
}

func TestLoadInvalidYAML(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "bad.yaml")
	os.WriteFile(path, []byte("not: [valid: yaml: {{"), 0644)
	_, err := Load(path)
	if err == nil {
		t.Fatal("expected error for invalid YAML")
	}
}

func TestIsUnmapped(t *testing.T) {
	tests := []struct {
		name string
		m    ResourceMapping
		want bool
	}{
		{
			name: "nil cloud",
			m:    ResourceMapping{Cloud: nil},
			want: true,
		},
		{
			name: "empty cloud",
			m:    ResourceMapping{Cloud: &CloudRef{}},
			want: true,
		},
		{
			name: "mapped",
			m: ResourceMapping{Cloud: &CloudRef{
				Provider: "AWS",
				Service:  "AmazonRDS",
				Category: "Other",
			}},
			want: false,
		},
		{
			name: "partial cloud",
			m:    ResourceMapping{Cloud: &CloudRef{Provider: "AWS"}},
			want: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := IsUnmapped(tt.m)
			if got != tt.want {
				t.Errorf("IsUnmapped: got %v, want %v", got, tt.want)
			}
		})
	}
}

func TestLookupKey(t *testing.T) {
	key := LookupKey("rds.aws.upbound.io", "Instance", "v1beta2")
	want := "rds.aws.upbound.io/Instance/v1beta2"
	if key != want {
		t.Errorf("LookupKey: got %q, want %q", key, want)
	}
}

func TestSaveLoadCRDFields(t *testing.T) {
	dir := t.TempDir()

	cf := &CRDFieldsFile{
		Crossplane: CrossplaneRef{
			APIGroup: "rds.aws.upbound.io",
			Kind:     "Instance",
			Version:  "v1beta2",
		},
		SpecFields:   []string{"spec.forProvider.instanceClass", "spec.forProvider.engine"},
		StatusFields: []string{"status.atProvider.arn", "status.atProvider.id"},
	}

	if err := SaveCRDFields(dir, cf); err != nil {
		t.Fatalf("SaveCRDFields: %v", err)
	}

	// Verify file exists with expected name.
	expectedPath := filepath.Join(dir, "rds.aws.upbound.io_instance.yaml")
	if _, err := os.Stat(expectedPath); err != nil {
		t.Fatalf("expected file at %s: %v", expectedPath, err)
	}

	// Load it back.
	loaded, err := LoadCRDFields(expectedPath)
	if err != nil {
		t.Fatalf("LoadCRDFields: %v", err)
	}
	if loaded.Crossplane.Kind != "Instance" {
		t.Errorf("Kind: got %q", loaded.Crossplane.Kind)
	}
	if len(loaded.SpecFields) != 2 {
		t.Errorf("SpecFields: got %d, want 2", len(loaded.SpecFields))
	}
	if len(loaded.StatusFields) != 2 {
		t.Errorf("StatusFields: got %d, want 2", len(loaded.StatusFields))
	}
}

func TestLoadAllCRDFields(t *testing.T) {
	dir := t.TempDir()

	for _, kind := range []string{"Instance", "Cluster"} {
		cf := &CRDFieldsFile{
			Crossplane: CrossplaneRef{
				APIGroup: "rds.aws.upbound.io",
				Kind:     kind,
				Version:  "v1beta2",
			},
			SpecFields: []string{"spec.forProvider.region"},
		}
		if err := SaveCRDFields(dir, cf); err != nil {
			t.Fatalf("SaveCRDFields(%s): %v", kind, err)
		}
	}

	files, err := LoadAllCRDFields(dir)
	if err != nil {
		t.Fatalf("LoadAllCRDFields: %v", err)
	}
	if len(files) != 2 {
		t.Errorf("got %d files, want 2", len(files))
	}
}

func TestCRDFieldsFilename(t *testing.T) {
	got := CRDFieldsFilename("rds.aws.upbound.io", "Instance")
	want := "rds.aws.upbound.io_instance.yaml"
	if got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}
