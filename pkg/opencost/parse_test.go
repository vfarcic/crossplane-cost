package opencost

import (
	"testing"
)

func TestParseAWSMappings(t *testing.T) {
	// Simplified version of the actual SelectAWSCategory function.
	source := []byte(`package aws

import "strings"

func SelectAWSCategory(providerID, usageType, service string) string {
	if strings.HasSuffix(usageType, "Bytes") {
		return opencost.NetworkCategory
	}
	if strings.HasPrefix(providerID, "i-") {
		if strings.ToUpper(service) == "AMAZONGUARDDUTY" {
			return opencost.OtherCategory
		}
		return opencost.ComputeCategory
	}
	switch strings.ToUpper(service) {
	case "AWSELB", "AWSGLUE", "AMAZONROUTE53":
		return opencost.NetworkCategory
	case "AMAZONEC2", "AWSLAMBDA", "AMAZONELASTICACHE":
		return opencost.ComputeCategory
	case "AMAZONEKS":
		if strings.Contains(providerID, ":pod/") {
			return opencost.ComputeCategory
		}
		return opencost.ManagementCategory
	case "AMAZONS3", "AMAZONATHENA", "AMAZONRDS", "AMAZONDYNAMODB", "AWSSECRETSMANAGER", "AMAZONFSX":
		return opencost.StorageCategory
	default:
		return opencost.OtherCategory
	}
}
`)
	mappings := ParseAWSMappings(source)

	expected := map[string]string{
		"AmazonGuardDuty":   "Other",
		"AWSELB":            "Network",
		"AWSGlue":           "Network",
		"AmazonRoute53":     "Network",
		"AmazonEC2":         "Compute",
		"AWSLambda":         "Compute",
		"AmazonElastiCache": "Compute",
		"AmazonEKS":         "Management",
		"AmazonS3":          "Storage",
		"AmazonAthena":      "Storage",
		"AmazonRDS":         "Storage",
		"AmazonDynamoDB":    "Storage",
		"AWSSecretsManager": "Storage",
		"AmazonFSx":         "Storage",
	}

	got := make(map[string]string, len(mappings))
	for _, m := range mappings {
		got[m.Service] = m.Category
	}

	for svc, wantCat := range expected {
		if gotCat, ok := got[svc]; !ok {
			t.Errorf("missing service %s", svc)
		} else if gotCat != wantCat {
			t.Errorf("service %s: got category %q, want %q", svc, gotCat, wantCat)
		}
	}
}

func TestParseGCPMappings(t *testing.T) {
	source := []byte(`package gcp

import "strings"

func SelectCategory(service, description string) string {
	s := strings.ToLower(service)
	d := strings.ToLower(description)

	if strings.Contains(d, "download") {
		return opencost.NetworkCategory
	}
	if strings.Contains(s, "storage") {
		return opencost.StorageCategory
	}
	if strings.Contains(s, "compute") {
		return opencost.ComputeCategory
	}
	if strings.Contains(s, "sql") {
		return opencost.StorageCategory
	}
	if strings.Contains(s, "bigquery") {
		return opencost.StorageCategory
	}
	if strings.Contains(s, "kubernetes") {
		return opencost.ManagementCategory
	} else if strings.Contains(s, "pub/sub") {
		return opencost.NetworkCategory
	}
	return opencost.OtherCategory
}
`)
	mappings := ParseGCPMappings(source)

	expected := map[string]string{
		"Cloud Storage":    "Storage",
		"Compute Engine":   "Compute",
		"Cloud SQL":        "Storage",
		"BigQuery":         "Storage",
		"Kubernetes Engine": "Management",
		"Pub/Sub":          "Network",
	}

	got := make(map[string]string, len(mappings))
	for _, m := range mappings {
		got[m.Service] = m.Category
	}

	for svc, wantCat := range expected {
		if gotCat, ok := got[svc]; !ok {
			t.Errorf("missing service %s", svc)
		} else if gotCat != wantCat {
			t.Errorf("service %s: got category %q, want %q", svc, gotCat, wantCat)
		}
	}
}

func TestParseAzureMappings(t *testing.T) {
	source := []byte(`package azure

func SelectAzureCategory(meterCategory string) string {
	if meterCategory == "Virtual Machines" || meterCategory == "Virtual Machines Licenses" {
		return opencost.ComputeCategory
	} else if meterCategory == "Storage" {
		return opencost.StorageCategory
	} else if meterCategory == "Load Balancer" || meterCategory == "Bandwidth" || meterCategory == "Virtual Network" {
		return opencost.NetworkCategory
	} else {
		return opencost.OtherCategory
	}
}
`)
	mappings := ParseAzureMappings(source)

	expected := map[string]string{
		"Virtual Machines":          "Compute",
		"Virtual Machines Licenses": "Compute",
		"Storage":                   "Storage",
		"Load Balancer":             "Network",
		"Bandwidth":                 "Network",
		"Virtual Network":           "Network",
	}

	got := make(map[string]string, len(mappings))
	for _, m := range mappings {
		got[m.Service] = m.Category
	}

	for svc, wantCat := range expected {
		if gotCat, ok := got[svc]; !ok {
			t.Errorf("missing service %s", svc)
		} else if gotCat != wantCat {
			t.Errorf("service %s: got category %q, want %q", svc, gotCat, wantCat)
		}
	}
}

func TestExtractFuncBody(t *testing.T) {
	source := `func Foo(x int) string {
	if x > 0 {
		return "positive"
	}
	return "non-positive"
}`
	body := extractFuncBody(source, "Foo")
	if body == "" {
		t.Fatal("extractFuncBody returned empty string")
	}
	if len(body) < 10 {
		t.Fatalf("extractFuncBody returned unexpectedly short body: %q", body)
	}
}
