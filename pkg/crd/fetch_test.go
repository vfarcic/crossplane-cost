package crd

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
)

func TestFetchCRD(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("apiVersion: apiextensions.k8s.io/v1\nkind: CustomResourceDefinition\n"))
	}))
	defer server.Close()

	data, err := FetchCRD(server.URL)
	if err != nil {
		t.Fatalf("FetchCRD: %v", err)
	}
	if len(data) == 0 {
		t.Fatal("expected non-empty response")
	}
}

func TestFetchCRD404(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNotFound)
	}))
	defer server.Close()

	_, err := FetchCRD(server.URL)
	if err == nil {
		t.Fatal("expected error for 404 response")
	}
}

func TestRawURL(t *testing.T) {
	url := RawURL("upbound/provider-aws", "package/crds/rds.aws.upbound.io_instances.yaml")
	want := "https://raw.githubusercontent.com/upbound/provider-aws/main/package/crds/rds.aws.upbound.io_instances.yaml"
	if url != want {
		t.Errorf("got %q, want %q", url, want)
	}
}

func TestLoadProvidersConfig(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "providers.yaml")
	os.WriteFile(path, []byte(`- repo: upbound/provider-aws
  domain: aws.upbound.io
  families:
    - rds
    - s3
- repo: upbound/provider-azure
  domain: azure.upbound.io
  families:
    - compute
`), 0644)

	providers, err := LoadProvidersConfig(path)
	if err != nil {
		t.Fatalf("LoadProvidersConfig: %v", err)
	}
	if len(providers) != 2 {
		t.Fatalf("Providers: got %d, want 2", len(providers))
	}
	if providers[0].Repo != "upbound/provider-aws" {
		t.Errorf("[0].Repo: got %q", providers[0].Repo)
	}
	if providers[0].Domain != "aws.upbound.io" {
		t.Errorf("[0].Domain: got %q", providers[0].Domain)
	}
	if len(providers[0].Families) != 2 {
		t.Errorf("[0].Families: got %d, want 2", len(providers[0].Families))
	}
	if providers[1].Repo != "upbound/provider-azure" {
		t.Errorf("[1].Repo: got %q", providers[1].Repo)
	}
}

func TestFilterCRDFilesAWS(t *testing.T) {
	files := filterCRDFiles([]string{
		"package/crds/rds.aws.upbound.io_instances.yaml",
		"package/crds/rds.aws.upbound.io_clusters.yaml",
		"package/crds/rds.aws.m.upbound.io_instances.yaml",
		"package/crds/s3.aws.upbound.io_buckets.yaml",
		"package/crds/ec2.aws.upbound.io_vpcs.yaml",
		"package/crds/lambda.aws.upbound.io_functions.yaml",
		"README.md",
	}, "aws.upbound.io", []string{"rds", "s3"})

	if len(files) != 3 {
		t.Fatalf("expected 3 CRD files, got %d: %v", len(files), files)
	}

	found := make(map[string]bool)
	for _, f := range files {
		found[f.APIGroup+"/"+f.Plural] = true
	}
	for _, want := range []string{
		"rds.aws.upbound.io/instances",
		"rds.aws.upbound.io/clusters",
		"s3.aws.upbound.io/buckets",
	} {
		if !found[want] {
			t.Errorf("missing expected CRD file: %s", want)
		}
	}
}

func TestFilterCRDFilesAzure(t *testing.T) {
	files := filterCRDFiles([]string{
		"package/crds/compute.azure.upbound.io_virtualmachines.yaml",
		"package/crds/compute.azure.upbound.io_disks.yaml",
		"package/crds/network.azure.upbound.io_vnets.yaml",
		"package/crds/rds.aws.upbound.io_instances.yaml",
	}, "azure.upbound.io", []string{"compute"})

	if len(files) != 2 {
		t.Fatalf("expected 2 CRD files, got %d: %v", len(files), files)
	}

	found := make(map[string]bool)
	for _, f := range files {
		found[f.APIGroup+"/"+f.Plural] = true
	}
	for _, want := range []string{
		"compute.azure.upbound.io/virtualmachines",
		"compute.azure.upbound.io/disks",
	} {
		if !found[want] {
			t.Errorf("missing expected CRD file: %s", want)
		}
	}
}
