package schema

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"gopkg.in/yaml.v3"
)

// Load reads and unmarshals a mapping file from disk.
func Load(path string) (*ResourceMappings, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("reading mapping file: %w", err)
	}
	var rm ResourceMappings
	if err := yaml.Unmarshal(data, &rm); err != nil {
		return nil, fmt.Errorf("unmarshaling mapping file: %w", err)
	}
	return &rm, nil
}

// Save marshals and writes a mapping file to disk.
func Save(path string, rm *ResourceMappings) error {
	data, err := yaml.Marshal(rm)
	if err != nil {
		return fmt.Errorf("marshaling mapping file: %w", err)
	}
	if err := os.WriteFile(path, data, 0644); err != nil {
		return fmt.Errorf("writing mapping file: %w", err)
	}
	return nil
}

// LookupKey returns a unique key for a resource mapping.
func LookupKey(apiGroup, kind, version string) string {
	return apiGroup + "/" + kind + "/" + version
}

// IsUnmapped returns true if the cloud section is empty (not yet mapped by AI).
func IsUnmapped(m ResourceMapping) bool {
	if m.Cloud == nil {
		return true
	}
	return m.Cloud.Provider == "" && m.Cloud.Service == "" && m.Cloud.Category == ""
}

// CRDFieldsFilename returns the filename for a CRD fields file.
func CRDFieldsFilename(apiGroup, kind string) string {
	return strings.ToLower(apiGroup + "_" + kind + ".yaml")
}

// SaveCRDFields writes a CRD fields file to the given directory.
func SaveCRDFields(dir string, cf *CRDFieldsFile) error {
	if err := os.MkdirAll(dir, 0755); err != nil {
		return fmt.Errorf("creating CRD fields directory: %w", err)
	}
	filename := CRDFieldsFilename(cf.Crossplane.APIGroup, cf.Crossplane.Kind)
	path := filepath.Join(dir, filename)
	data, err := yaml.Marshal(cf)
	if err != nil {
		return fmt.Errorf("marshaling CRD fields: %w", err)
	}
	if err := os.WriteFile(path, data, 0644); err != nil {
		return fmt.Errorf("writing CRD fields file: %w", err)
	}
	return nil
}

// LoadCRDFields reads a single CRD fields file.
func LoadCRDFields(path string) (*CRDFieldsFile, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("reading CRD fields file: %w", err)
	}
	var cf CRDFieldsFile
	if err := yaml.Unmarshal(data, &cf); err != nil {
		return nil, fmt.Errorf("unmarshaling CRD fields file: %w", err)
	}
	return &cf, nil
}

// LoadAllCRDFields reads all CRD fields files from a directory.
func LoadAllCRDFields(dir string) ([]*CRDFieldsFile, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, fmt.Errorf("reading CRD fields directory: %w", err)
	}
	var files []*CRDFieldsFile
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".yaml") {
			continue
		}
		cf, err := LoadCRDFields(filepath.Join(dir, e.Name()))
		if err != nil {
			return nil, err
		}
		files = append(files, cf)
	}
	return files, nil
}
