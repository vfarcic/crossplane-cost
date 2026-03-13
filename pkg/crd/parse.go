package crd

import (
	"fmt"
	"sort"
	"strings"

	"gopkg.in/yaml.v3"
)

// CRDInfo holds extracted information from a parsed CRD.
type CRDInfo struct {
	APIGroup     string
	Kind         string
	Version      string
	SpecFields   []string
	StatusFields []string
}

// crdManifest is the minimal CRD structure we need to parse.
type crdManifest struct {
	Spec struct {
		Group string `yaml:"group"`
		Names struct {
			Kind string `yaml:"kind"`
		} `yaml:"names"`
		Versions []crdVersion `yaml:"versions"`
	} `yaml:"spec"`
}

type crdVersion struct {
	Name   string `yaml:"name"`
	Schema struct {
		OpenAPIV3Schema map[string]interface{} `yaml:"openAPIV3Schema"`
	} `yaml:"schema"`
}

// ParseCRD parses a raw CRD YAML and extracts field paths.
func ParseCRD(raw []byte) (*CRDInfo, error) {
	var crd crdManifest
	if err := yaml.Unmarshal(raw, &crd); err != nil {
		return nil, fmt.Errorf("unmarshaling CRD: %w", err)
	}

	if len(crd.Spec.Versions) == 0 {
		return nil, fmt.Errorf("CRD has no versions")
	}

	// Use the last version (typically the latest/most complete).
	ver := crd.Spec.Versions[len(crd.Spec.Versions)-1]

	schema := ver.Schema.OpenAPIV3Schema
	if schema == nil {
		return nil, fmt.Errorf("CRD version %s has no openAPIV3Schema", ver.Name)
	}

	specFields := extractFieldPaths(schema, "spec.forProvider")
	statusFields := extractFieldPaths(schema, "status.atProvider")

	sort.Strings(specFields)
	sort.Strings(statusFields)

	return &CRDInfo{
		APIGroup:     crd.Spec.Group,
		Kind:         crd.Spec.Names.Kind,
		Version:      ver.Name,
		SpecFields:   specFields,
		StatusFields: statusFields,
	}, nil
}

// extractFieldPaths navigates to the given dotted path in the schema
// and collects all leaf field paths from there.
func extractFieldPaths(schema map[string]interface{}, prefix string) []string {
	// Navigate to the target node.
	node := navigateToPath(schema, prefix)
	if node == nil {
		return nil
	}

	var fields []string
	collectLeafPaths(node, prefix, &fields)
	return fields
}

// navigateToPath walks the OpenAPI properties tree to reach a dotted path.
func navigateToPath(schema map[string]interface{}, path string) map[string]interface{} {
	parts := splitDot(path)
	current := schema
	for _, part := range parts {
		props := getProperties(current)
		if props == nil {
			return nil
		}
		next, ok := props[part]
		if !ok {
			return nil
		}
		nextMap, ok := next.(map[string]interface{})
		if !ok {
			return nil
		}
		current = nextMap
	}
	return current
}

// collectLeafPaths recursively collects leaf field paths from an OpenAPI schema node.
func collectLeafPaths(node map[string]interface{}, prefix string, fields *[]string) {
	props := getProperties(node)
	if props == nil {
		// This is a leaf node.
		*fields = append(*fields, prefix)
		return
	}

	for name, val := range props {
		// Skip Crossplane reference/selector plumbing fields.
		if strings.HasSuffix(name, "Ref") || strings.HasSuffix(name, "Refs") || strings.HasSuffix(name, "Selector") {
			continue
		}

		childPath := prefix + "." + name
		childMap, ok := val.(map[string]interface{})
		if !ok {
			*fields = append(*fields, childPath)
			continue
		}

		// Check the type of this field.
		typ, _ := childMap["type"].(string)
		switch typ {
		case "object":
			// If it has properties, recurse; otherwise treat as leaf.
			if getProperties(childMap) != nil {
				collectLeafPaths(childMap, childPath, fields)
			} else {
				*fields = append(*fields, childPath)
			}
		case "array":
			// Arrays are leaf fields for our purposes.
			*fields = append(*fields, childPath)
		default:
			// String, number, boolean, integer — leaf fields.
			if getProperties(childMap) != nil {
				// Has nested properties despite no explicit type — recurse.
				collectLeafPaths(childMap, childPath, fields)
			} else {
				*fields = append(*fields, childPath)
			}
		}
	}
}

// getProperties returns the "properties" map from an OpenAPI schema node.
func getProperties(node map[string]interface{}) map[string]interface{} {
	props, ok := node["properties"]
	if !ok {
		return nil
	}
	propsMap, ok := props.(map[string]interface{})
	if !ok {
		return nil
	}
	if len(propsMap) == 0 {
		return nil
	}
	return propsMap
}

// splitDot splits a dotted path into parts.
func splitDot(s string) []string {
	var parts []string
	start := 0
	for i := 0; i < len(s); i++ {
		if s[i] == '.' {
			if i > start {
				parts = append(parts, s[start:i])
			}
			start = i + 1
		}
	}
	if start < len(s) {
		parts = append(parts, s[start:])
	}
	return parts
}
