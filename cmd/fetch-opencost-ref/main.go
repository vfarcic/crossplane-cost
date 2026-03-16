package main

import (
	"flag"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/vfarcic/crossplane-cost/pkg/opencost"
	"gopkg.in/yaml.v3"
)

func main() {
	output := flag.String("output", "mappings/opencost-ref.yaml", "path to the output file")
	flag.Parse()

	if err := run(*output); err != nil {
		log.Fatal(err)
	}
}

func run(outputPath string) error {
	fmt.Println("Fetching OpenCost source files...")
	sources, err := opencost.FetchAllSources()
	if err != nil {
		return fmt.Errorf("fetching sources: %w", err)
	}

	fmt.Println("Parsing category mappings...")

	ref := &opencost.OpenCostReference{
		APIVersion: "cost.crossplane-cost/v1alpha1",
		Kind:       "OpenCostReference",
		Metadata: opencost.OpenCostRefMetadata{
			Source:      "opencost/opencost",
			GeneratedAt: time.Now().UTC().Format(time.RFC3339),
		},
	}

	// Parse AWS mappings.
	if awsSource, ok := sources["AWS"]; ok {
		mappings := opencost.ParseAWSMappings(awsSource)
		fmt.Printf("  AWS: %d service mappings\n", len(mappings))
		ref.Providers = append(ref.Providers, opencost.ProviderRef{
			Name:            "AWS",
			DomainSuffix:    "aws.upbound.io",
			ServiceMappings: mappings,
			DefaultCategory: "Other",
		})
	}

	// Parse GCP mappings.
	if gcpSource, ok := sources["GCP"]; ok {
		mappings := opencost.ParseGCPMappings(gcpSource)
		fmt.Printf("  GCP: %d service mappings\n", len(mappings))
		ref.Providers = append(ref.Providers, opencost.ProviderRef{
			Name:            "GCP",
			DomainSuffix:    "gcp.upbound.io",
			ServiceMappings: mappings,
			DefaultCategory: "Other",
		})
	}

	// Parse Azure mappings.
	if azureSource, ok := sources["Azure"]; ok {
		mappings := opencost.ParseAzureMappings(azureSource)
		fmt.Printf("  Azure: %d service mappings\n", len(mappings))
		ref.Providers = append(ref.Providers, opencost.ProviderRef{
			Name:            "Azure",
			DomainSuffix:    "azure.upbound.io",
			ServiceMappings: mappings,
			DefaultCategory: "Other",
		})
	}

	// Write output.
	data, err := yaml.Marshal(ref)
	if err != nil {
		return fmt.Errorf("marshaling reference: %w", err)
	}
	if err := os.MkdirAll("mappings", 0755); err != nil {
		return fmt.Errorf("creating mappings directory: %w", err)
	}
	if err := os.WriteFile(outputPath, data, 0644); err != nil {
		return fmt.Errorf("writing output: %w", err)
	}

	fmt.Printf("Done: wrote %s\n", outputPath)
	return nil
}
