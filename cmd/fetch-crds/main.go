package main

import (
	"flag"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/vfarcic/crossplane-cost/pkg/crd"
	"github.com/vfarcic/crossplane-cost/pkg/schema"
)

func main() {
	mappingPath := flag.String("mapping", "mappings/resources.yaml", "path to the mapping file")
	crdsDir := flag.String("crds-dir", "mappings/crds", "directory for CRD field files")
	configPath := flag.String("config", "config/providers.yaml", "path to the provider config file")
	flag.Parse()

	if err := run(*mappingPath, *crdsDir, *configPath); err != nil {
		log.Fatal(err)
	}
}

func run(mappingPath, crdsDir, configPath string) error {
	providers, err := crd.LoadProvidersConfig(configPath)
	if err != nil {
		return err
	}

	// Load existing mappings or create empty.
	rm, err := loadOrCreate(mappingPath)
	if err != nil {
		return err
	}

	// Build lookup of existing entries.
	existing := make(map[string]bool, len(rm.Mappings))
	for _, m := range rm.Mappings {
		key := schema.LookupKey(m.Crossplane.APIGroup, m.Crossplane.Kind, m.Crossplane.Version)
		existing[key] = true
	}

	added := 0
	for _, provider := range providers {
		fmt.Printf("Discovering CRDs for %s (domain: %s, families: %v)...\n", provider.Repo, provider.Domain, provider.Families)
		crdFiles, err := crd.DiscoverCRDs(provider)
		if err != nil {
			return fmt.Errorf("discovering CRDs for %s: %w", provider.Repo, err)
		}
		fmt.Printf("Found %d CRDs\n", len(crdFiles))

		for _, cf := range crdFiles {
			url := crd.RawURL(provider.Repo, cf.Path)
			fmt.Printf("  fetch %s/%s ...\n", cf.APIGroup, cf.Plural)
			raw, err := crd.FetchCRD(url)
			if err != nil {
				fmt.Printf("  WARN: skipping %s/%s: %v\n", cf.APIGroup, cf.Plural, err)
				continue
			}

			info, err := crd.ParseCRD(raw)
			if err != nil {
				fmt.Printf("  WARN: skipping %s/%s: %v\n", cf.APIGroup, cf.Plural, err)
				continue
			}

			key := schema.LookupKey(info.APIGroup, info.Kind, info.Version)
			if existing[key] {
				fmt.Printf("  skip %s (already exists)\n", key)
				continue
			}

			// Write CRD fields to separate file.
			crdFile := &schema.CRDFieldsFile{
				Crossplane: schema.CrossplaneRef{
					APIGroup: info.APIGroup,
					Kind:     info.Kind,
					Version:  info.Version,
				},
				SpecFields:   info.SpecFields,
				StatusFields: info.StatusFields,
			}
			if err := schema.SaveCRDFields(crdsDir, crdFile); err != nil {
				return fmt.Errorf("saving CRD fields for %s: %w", key, err)
			}

			// Add lean entry to mapping file (no CRD data).
			entry := schema.ResourceMapping{
				Crossplane: schema.CrossplaneRef{
					APIGroup: info.APIGroup,
					Kind:     info.Kind,
					Version:  info.Version,
				},
				Cloud:       &schema.CloudRef{},
				Correlation: &schema.Correlation{},
				Pricing:     &schema.PricingConfig{},
			}

			rm.Mappings = append(rm.Mappings, entry)
			existing[key] = true
			added++
		}
	}

	rm.Metadata.GeneratedAt = time.Now().UTC().Format(time.RFC3339)

	if err := os.MkdirAll("mappings", 0755); err != nil {
		return fmt.Errorf("creating mappings directory: %w", err)
	}
	if err := schema.Save(mappingPath, rm); err != nil {
		return err
	}

	fmt.Printf("Done: %d new entries added, %d total entries\n", added, len(rm.Mappings))
	return nil
}

func loadOrCreate(path string) (*schema.ResourceMappings, error) {
	rm, err := schema.Load(path)
	if err == nil {
		return rm, nil
	}

	if _, statErr := os.Stat(path); statErr == nil {
		// File exists but can't be parsed.
		return nil, err
	}

	return &schema.ResourceMappings{
		APIVersion: "cost.crossplane-cost/v1alpha1",
		Kind:       "ResourceMappings",
		Metadata:   schema.MappingsMetadata{},
		Mappings:   []schema.ResourceMapping{},
	}, nil
}
