package crd

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"

	"gopkg.in/yaml.v3"
)

// ProviderEntry defines a single provider's repo, domain, and families.
type ProviderEntry struct {
	Repo     string   `yaml:"repo"`
	Domain   string   `yaml:"domain"`
	Families []string `yaml:"families"`
}

// LoadProvidersConfig reads the providers config file (a YAML list of ProviderEntry).
func LoadProvidersConfig(path string) ([]ProviderEntry, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("reading provider config: %w", err)
	}
	var providers []ProviderEntry
	if err := yaml.Unmarshal(data, &providers); err != nil {
		return nil, fmt.Errorf("parsing provider config: %w", err)
	}
	return providers, nil
}

// CRDFile represents a discovered CRD file path in the GitHub repo.
type CRDFile struct {
	APIGroup string // e.g. "rds.aws.upbound.io"
	Plural   string // e.g. "instances"
	Path     string // e.g. "package/crds/rds.aws.upbound.io_instances.yaml"
}

// gitTreeResponse is the minimal GitHub tree API response we need.
type gitTreeResponse struct {
	Tree []struct {
		Path string `json:"path"`
	} `json:"tree"`
}

// DiscoverCRDs uses the GitHub tree API to find all CRD files for the given provider entry.
func DiscoverCRDs(entry ProviderEntry) ([]CRDFile, error) {
	url := fmt.Sprintf("https://api.github.com/repos/%s/git/trees/main?recursive=1", entry.Repo)
	resp, err := http.Get(url)
	if err != nil {
		return nil, fmt.Errorf("fetching repo tree: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("fetching repo tree: status %d", resp.StatusCode)
	}

	var tree gitTreeResponse
	if err := json.NewDecoder(resp.Body).Decode(&tree); err != nil {
		return nil, fmt.Errorf("decoding repo tree: %w", err)
	}

	paths := make([]string, len(tree.Tree))
	for i, e := range tree.Tree {
		paths[i] = e.Path
	}

	return filterCRDFiles(paths, entry.Domain, entry.Families), nil
}

// filterCRDFiles filters file paths to find CRDs matching the given domain and families.
func filterCRDFiles(paths []string, domain string, families []string) []CRDFile {
	prefixes := make(map[string]bool, len(families))
	for _, f := range families {
		prefixes[f+"."+domain+"_"] = true
	}

	var files []CRDFile
	for _, path := range paths {
		if !strings.HasPrefix(path, "package/crds/") {
			continue
		}
		filename := strings.TrimPrefix(path, "package/crds/")
		if strings.Contains(filename, ".m.") {
			continue
		}
		if !strings.HasSuffix(filename, ".yaml") {
			continue
		}
		for prefix := range prefixes {
			if strings.HasPrefix(filename, prefix) {
				plural := strings.TrimSuffix(strings.TrimPrefix(filename, prefix), ".yaml")
				apiGroup := strings.TrimSuffix(prefix, "_")
				files = append(files, CRDFile{
					APIGroup: apiGroup,
					Plural:   plural,
					Path:     path,
				})
				break
			}
		}
	}
	return files
}

// RawURL returns the GitHub raw content URL for a CRD file.
func RawURL(repo, path string) string {
	return fmt.Sprintf("https://raw.githubusercontent.com/%s/main/%s", repo, path)
}

// FetchCRD fetches a CRD YAML from the given URL.
func FetchCRD(url string) ([]byte, error) {
	resp, err := http.Get(url)
	if err != nil {
		return nil, fmt.Errorf("fetching CRD from %s: %w", url, err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("fetching CRD from %s: status %d", url, resp.StatusCode)
	}
	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("reading CRD response from %s: %w", url, err)
	}
	return data, nil
}
