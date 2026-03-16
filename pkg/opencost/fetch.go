package opencost

import (
	"fmt"
	"io"
	"net/http"
)

// sourceFile defines a file to fetch from the OpenCost repo.
type sourceFile struct {
	Provider string
	Path     string
}

// sourceFiles lists the OpenCost source files containing category mappings.
var sourceFiles = []sourceFile{
	{Provider: "AWS", Path: "pkg/cloud/aws/athenaquerier.go"},
	{Provider: "GCP", Path: "pkg/cloud/gcp/cloudcost.go"},
	{Provider: "Azure", Path: "pkg/cloud/azure/billingexportparser.go"},
}

const (
	openCostRepo   = "opencost/opencost"
	openCostBranch = "develop"
)

// FetchSourceFile downloads a single file from the OpenCost GitHub repo.
func FetchSourceFile(path string) ([]byte, error) {
	url := fmt.Sprintf("https://raw.githubusercontent.com/%s/%s/%s", openCostRepo, openCostBranch, path)
	resp, err := http.Get(url)
	if err != nil {
		return nil, fmt.Errorf("fetching %s: %w", path, err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("fetching %s: status %d", path, resp.StatusCode)
	}
	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("reading %s: %w", path, err)
	}
	return data, nil
}

// FetchAllSources fetches all OpenCost source files and returns them keyed by provider.
func FetchAllSources() (map[string][]byte, error) {
	result := make(map[string][]byte, len(sourceFiles))
	for _, sf := range sourceFiles {
		fmt.Printf("  fetching %s (%s)...\n", sf.Path, sf.Provider)
		data, err := FetchSourceFile(sf.Path)
		if err != nil {
			return nil, err
		}
		result[sf.Provider] = data
	}
	return result, nil
}
