package crd

import (
	"testing"
)

const minimalCRD = `
apiVersion: apiextensions.k8s.io/v1
kind: CustomResourceDefinition
metadata:
  name: instances.rds.aws.upbound.io
spec:
  group: rds.aws.upbound.io
  names:
    kind: Instance
  versions:
    - name: v1beta2
      schema:
        openAPIV3Schema:
          type: object
          properties:
            spec:
              type: object
              properties:
                forProvider:
                  type: object
                  properties:
                    instanceClass:
                      type: string
                    allocatedStorage:
                      type: number
                    engine:
                      type: string
                    region:
                      type: string
                    tags:
                      type: object
            status:
              type: object
              properties:
                atProvider:
                  type: object
                  properties:
                    arn:
                      type: string
                    id:
                      type: string
                    endpoint:
                      type: string
`

func TestParseCRD(t *testing.T) {
	info, err := ParseCRD([]byte(minimalCRD))
	if err != nil {
		t.Fatalf("ParseCRD: %v", err)
	}

	if info.APIGroup != "rds.aws.upbound.io" {
		t.Errorf("APIGroup: got %q", info.APIGroup)
	}
	if info.Kind != "Instance" {
		t.Errorf("Kind: got %q", info.Kind)
	}
	if info.Version != "v1beta2" {
		t.Errorf("Version: got %q", info.Version)
	}

	// Check spec fields.
	wantSpec := map[string]bool{
		"spec.forProvider.instanceClass":    true,
		"spec.forProvider.allocatedStorage": true,
		"spec.forProvider.engine":           true,
		"spec.forProvider.region":           true,
		"spec.forProvider.tags":             true,
	}
	if len(info.SpecFields) != len(wantSpec) {
		t.Errorf("SpecFields: got %d fields %v, want %d", len(info.SpecFields), info.SpecFields, len(wantSpec))
	}
	for _, f := range info.SpecFields {
		if !wantSpec[f] {
			t.Errorf("unexpected spec field: %q", f)
		}
	}

	// Check status fields.
	wantStatus := map[string]bool{
		"status.atProvider.arn":      true,
		"status.atProvider.id":       true,
		"status.atProvider.endpoint": true,
	}
	if len(info.StatusFields) != len(wantStatus) {
		t.Errorf("StatusFields: got %d fields %v, want %d", len(info.StatusFields), info.StatusFields, len(wantStatus))
	}
	for _, f := range info.StatusFields {
		if !wantStatus[f] {
			t.Errorf("unexpected status field: %q", f)
		}
	}
}

const nestedCRD = `
apiVersion: apiextensions.k8s.io/v1
kind: CustomResourceDefinition
metadata:
  name: tables.dynamodb.aws.upbound.io
spec:
  group: dynamodb.aws.upbound.io
  names:
    kind: Table
  versions:
    - name: v1beta2
      schema:
        openAPIV3Schema:
          type: object
          properties:
            spec:
              type: object
              properties:
                forProvider:
                  type: object
                  properties:
                    billingMode:
                      type: string
                    hashKey:
                      type: string
                    attribute:
                      type: array
                      items:
                        type: object
                    globalSecondaryIndex:
                      type: array
                      items:
                        type: object
                    ttl:
                      type: object
                      properties:
                        enabled:
                          type: boolean
                        attributeName:
                          type: string
            status:
              type: object
              properties:
                atProvider:
                  type: object
                  properties:
                    arn:
                      type: string
                    id:
                      type: string
`

func TestParseCRDNested(t *testing.T) {
	info, err := ParseCRD([]byte(nestedCRD))
	if err != nil {
		t.Fatalf("ParseCRD: %v", err)
	}

	// ttl should be expanded into its leaf fields.
	wantSpec := map[string]bool{
		"spec.forProvider.billingMode":          true,
		"spec.forProvider.hashKey":              true,
		"spec.forProvider.attribute":            true,
		"spec.forProvider.globalSecondaryIndex": true,
		"spec.forProvider.ttl.enabled":          true,
		"spec.forProvider.ttl.attributeName":    true,
	}
	if len(info.SpecFields) != len(wantSpec) {
		t.Errorf("SpecFields: got %d fields %v, want %d", len(info.SpecFields), info.SpecFields, len(wantSpec))
	}
	for _, f := range info.SpecFields {
		if !wantSpec[f] {
			t.Errorf("unexpected spec field: %q", f)
		}
	}
}

func TestParseCRDNoVersions(t *testing.T) {
	raw := `
apiVersion: apiextensions.k8s.io/v1
kind: CustomResourceDefinition
spec:
  group: test.example.com
  names:
    kind: Test
  versions: []
`
	_, err := ParseCRD([]byte(raw))
	if err == nil {
		t.Fatal("expected error for CRD with no versions")
	}
}

const crdWithRefs = `
apiVersion: apiextensions.k8s.io/v1
kind: CustomResourceDefinition
metadata:
  name: instances.rds.aws.upbound.io
spec:
  group: rds.aws.upbound.io
  names:
    kind: Instance
  versions:
    - name: v1beta2
      schema:
        openAPIV3Schema:
          type: object
          properties:
            spec:
              type: object
              properties:
                forProvider:
                  type: object
                  properties:
                    instanceClass:
                      type: string
                    region:
                      type: string
                    kmsKeyId:
                      type: string
                    kmsKeyIdRef:
                      type: object
                      properties:
                        name:
                          type: string
                        policy:
                          type: object
                    kmsKeyIdSelector:
                      type: object
                      properties:
                        matchLabels:
                          type: object
                    subnetGroupNameRefs:
                      type: array
                    subnetGroupNameSelector:
                      type: object
            status:
              type: object
              properties:
                atProvider:
                  type: object
                  properties:
                    arn:
                      type: string
`

func TestParseCRDFiltersRefs(t *testing.T) {
	info, err := ParseCRD([]byte(crdWithRefs))
	if err != nil {
		t.Fatalf("ParseCRD: %v", err)
	}

	// Should only have instanceClass, region, kmsKeyId — not Ref/Refs/Selector fields.
	wantSpec := map[string]bool{
		"spec.forProvider.instanceClass": true,
		"spec.forProvider.region":        true,
		"spec.forProvider.kmsKeyId":      true,
	}
	if len(info.SpecFields) != len(wantSpec) {
		t.Errorf("SpecFields: got %d fields %v, want %d", len(info.SpecFields), info.SpecFields, len(wantSpec))
	}
	for _, f := range info.SpecFields {
		if !wantSpec[f] {
			t.Errorf("unexpected spec field: %q (should have been filtered)", f)
		}
	}
}

func TestParseCRDInvalidYAML(t *testing.T) {
	_, err := ParseCRD([]byte("not valid yaml: [[["))
	if err == nil {
		t.Fatal("expected error for invalid YAML")
	}
}
