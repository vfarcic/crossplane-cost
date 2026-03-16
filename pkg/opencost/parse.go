package opencost

import (
	"regexp"
	"strings"
	"unicode"
)

// ParseAWSMappings extracts service→category mappings from SelectAWSCategory in athenaquerier.go.
func ParseAWSMappings(source []byte) []ServiceMapping {
	body := extractFuncBody(string(source), "SelectAWSCategory")
	if body == "" {
		return nil
	}
	return parseAWSSwitch(body)
}

// ParseGCPMappings extracts service→category mappings from SelectCategory in cloudcost.go.
func ParseGCPMappings(source []byte) []ServiceMapping {
	body := extractFuncBody(string(source), "SelectCategory")
	if body == "" {
		return nil
	}
	return parseGCPContains(body)
}

// ParseAzureMappings extracts meterCategory→category mappings from SelectAzureCategory in billingexportparser.go.
func ParseAzureMappings(source []byte) []ServiceMapping {
	body := extractFuncBody(string(source), "SelectAzureCategory")
	if body == "" {
		return nil
	}
	return parseAzureEquals(body)
}

// extractFuncBody extracts the body of a named Go function from source code.
func extractFuncBody(source, funcName string) string {
	idx := strings.Index(source, "func "+funcName+"(")
	if idx == -1 {
		re := regexp.MustCompile(`func\s+\([^)]+\)\s+` + regexp.QuoteMeta(funcName) + `\(`)
		loc := re.FindStringIndex(source)
		if loc == nil {
			return ""
		}
		idx = loc[0]
	}

	rest := source[idx:]
	braceIdx := strings.Index(rest, "{")
	if braceIdx == -1 {
		return ""
	}

	depth := 0
	for i := braceIdx; i < len(rest); i++ {
		switch rest[i] {
		case '{':
			depth++
		case '}':
			depth--
			if depth == 0 {
				return rest[braceIdx+1 : i]
			}
		}
	}
	return ""
}

// categoryConstMap maps opencost Go constants to display category names.
var categoryConstMap = map[string]string{
	"opencost.NetworkCategory":    "Network",
	"opencost.ComputeCategory":    "Compute",
	"opencost.StorageCategory":    "Storage",
	"opencost.ManagementCategory": "Management",
	"opencost.OtherCategory":      "Other",
}

// resolveCategory converts a return value (constant or string literal) to a category name.
func resolveCategory(raw string) string {
	raw = strings.TrimSpace(raw)
	if cat, ok := categoryConstMap[raw]; ok {
		return cat
	}
	// Try string literal like "Storage"
	raw = strings.Trim(raw, `"`)
	return raw
}

// returnValuePattern matches `return <value>` and captures the value.
var returnValuePattern = regexp.MustCompile(`return\s+(\S+)`)

// extractReturnValue extracts the return value from a line.
func extractReturnValue(line string) string {
	m := returnValuePattern.FindStringSubmatch(line)
	if m == nil {
		return ""
	}
	return m[1]
}

// parseAWSSwitch parses the switch statement in SelectAWSCategory.
// Pattern: switch strings.ToUpper(service) { case "X", "Y": return category }
func parseAWSSwitch(body string) []ServiceMapping {
	lines := strings.Split(body, "\n")
	seen := make(map[string]bool)
	var mappings []ServiceMapping

	ifServicePattern := regexp.MustCompile(`strings\.ToUpper\(\s*service\s*\)\s*==\s*"([^"]+)"`)
	allQuoted := regexp.MustCompile(`"([^"]+)"`)

	var pendingServices []string
	var braceDepth int // track depth within a case block

	for _, rawLine := range lines {
		line := strings.TrimSpace(rawLine)

		// Handle if-style: strings.ToUpper(service) == "AMAZONGUARDDUTY"
		if m := ifServicePattern.FindStringSubmatch(line); m != nil {
			svc := uppercaseToMixedCase(m[1])
			if rv := extractReturnValue(line); rv != "" {
				cat := resolveCategory(rv)
				if !seen[svc] {
					mappings = append(mappings, ServiceMapping{Service: svc, Category: cat})
					seen[svc] = true
				}
			} else {
				pendingServices = append(pendingServices, svc)
			}
			continue
		}

		// Handle case lines: case "AWSELB", "AWSGLUE", "AMAZONROUTE53":
		if strings.HasPrefix(line, "case ") {
			// Flush any previous pending with no resolution.
			pendingServices = nil
			braceDepth = 0
			for _, m := range allQuoted.FindAllStringSubmatch(line, -1) {
				svc := uppercaseToMixedCase(m[1])
				pendingServices = append(pendingServices, svc)
			}
			if rv := extractReturnValue(line); rv != "" {
				cat := resolveCategory(rv)
				for _, svc := range pendingServices {
					if !seen[svc] {
						mappings = append(mappings, ServiceMapping{Service: svc, Category: cat})
						seen[svc] = true
					}
				}
				pendingServices = nil
			}
			continue
		}

		// Once we have pending services, find the return at brace depth 0.
		if len(pendingServices) > 0 {
			// Track brace depth to distinguish inner-block returns from case-level returns.
			braceDepth += strings.Count(rawLine, "{") - strings.Count(rawLine, "}")

			if rv := extractReturnValue(line); rv != "" && braceDepth <= 0 {
				cat := resolveCategory(rv)
				for _, svc := range pendingServices {
					if !seen[svc] {
						mappings = append(mappings, ServiceMapping{Service: svc, Category: cat})
						seen[svc] = true
					}
				}
				pendingServices = nil
			}
		}
	}
	return mappings
}

// parseGCPContains parses if strings.Contains(s, "keyword") patterns in SelectCategory.
// Only extracts service-level mappings (strings.Contains(s, ...)), skips description-level ones.
func parseGCPContains(body string) []ServiceMapping {
	lines := strings.Split(body, "\n")
	seen := make(map[string]bool)
	var mappings []ServiceMapping

	// Match: strings.Contains(s, "keyword") — where s is the lowered service variable.
	serviceContains := regexp.MustCompile(`strings\.Contains\(\s*s\s*,\s*"([^"]+)"\s*\)`)

	var pendingService string

	for _, line := range lines {
		line = strings.TrimSpace(line)

		if m := serviceContains.FindStringSubmatch(line); m != nil {
			svc := capitalizeGCPService(m[1])
			if rv := extractReturnValue(line); rv != "" {
				cat := resolveCategory(rv)
				if !seen[svc] {
					mappings = append(mappings, ServiceMapping{Service: svc, Category: cat})
					seen[svc] = true
				}
			} else {
				pendingService = svc
			}
			continue
		}

		if pendingService != "" {
			if rv := extractReturnValue(line); rv != "" {
				cat := resolveCategory(rv)
				if !seen[pendingService] {
					mappings = append(mappings, ServiceMapping{Service: pendingService, Category: cat})
					seen[pendingService] = true
				}
				pendingService = ""
			}
		}
	}
	return mappings
}

// parseAzureEquals parses direct equality checks: meterCategory == "X"
func parseAzureEquals(body string) []ServiceMapping {
	lines := strings.Split(body, "\n")
	seen := make(map[string]bool)
	var mappings []ServiceMapping

	// Match: meterCategory == "Virtual Machines"
	eqPattern := regexp.MustCompile(`meterCategory\s*==\s*"([^"]+)"`)

	var pendingServices []string

	for _, line := range lines {
		line = strings.TrimSpace(line)

		matches := eqPattern.FindAllStringSubmatch(line, -1)
		if len(matches) > 0 {
			for _, m := range matches {
				pendingServices = append(pendingServices, m[1])
			}
			// Check for return on same line
			if rv := extractReturnValue(line); rv != "" {
				cat := resolveCategory(rv)
				for _, svc := range pendingServices {
					if !seen[svc] {
						mappings = append(mappings, ServiceMapping{Service: svc, Category: cat})
						seen[svc] = true
					}
				}
				pendingServices = nil
			}
			continue
		}

		if len(pendingServices) > 0 {
			if rv := extractReturnValue(line); rv != "" {
				cat := resolveCategory(rv)
				for _, svc := range pendingServices {
					if !seen[svc] {
						mappings = append(mappings, ServiceMapping{Service: svc, Category: cat})
						seen[svc] = true
					}
				}
				pendingServices = nil
			}
		}
	}
	return mappings
}

// uppercaseToMixedCase converts e.g. "AMAZONRDS" to "AmazonRDS" using known patterns.
func uppercaseToMixedCase(s string) string {
	known := map[string]string{
		"AMAZONRDS":           "AmazonRDS",
		"AMAZONEC2":           "AmazonEC2",
		"AMAZONS3":            "AmazonS3",
		"AMAZONEKS":           "AmazonEKS",
		"AWSELB":              "AWSELB",
		"AWSLAMBDA":           "AWSLambda",
		"AMAZONDYNAMODB":      "AmazonDynamoDB",
		"AMAZONELASTICACHE":   "AmazonElastiCache",
		"AMAZONCLOUDFRONT":    "AmazonCloudFront",
		"AMAZONSQS":           "AmazonSQS",
		"AMAZONSNS":           "AmazonSNS",
		"AMAZONROUTE53":       "AmazonRoute53",
		"AWSGLUE":             "AWSGlue",
		"AMAZONATHENA":        "AmazonAthena",
		"AWSSECRETSMANAGER":   "AWSSecretsManager",
		"AMAZONFSX":           "AmazonFSx",
		"AMAZONKINESIS":       "AmazonKinesis",
		"AMAZONREDSHIFT":      "AmazonRedshift",
		"AMAZONEMR":           "AmazonEMR",
		"AMAZONMSK":           "AmazonMSK",
		"AMAZONELASTICSEARCH": "AmazonElasticsearch",
		"AMAZONOPENSEARCH":    "AmazonOpenSearch",
		"AWSDATATRANSFER":     "AWSDataTransfer",
		"AWSKMS":              "AWSKMS",
		"AMAZONCLOUDWATCH":    "AmazonCloudWatch",
		"AMAZONSAGEMAKER":     "AmazonSageMaker",
		"AWSFARGATE":          "AWSFargate",
		"AMAZONECR":           "AmazonECR",
		"AMAZONECS":           "AmazonECS",
		"AMAZONGUARDDUTY":     "AmazonGuardDuty",
		"AWSWAF":              "AWSWAF",
	}
	if v, ok := known[s]; ok {
		return v
	}
	return s
}

// capitalizeGCPService converts lowercase GCP service strings to display form.
func capitalizeGCPService(s string) string {
	known := map[string]string{
		"storage":     "Cloud Storage",
		"sql":         "Cloud SQL",
		"bigquery":    "BigQuery",
		"compute":     "Compute Engine",
		"kubernetes":  "Kubernetes Engine",
		"pub/sub":     "Pub/Sub",
		"networking":  "Cloud Networking",
		"spanner":     "Cloud Spanner",
		"bigtable":    "Cloud Bigtable",
		"dataflow":    "Cloud Dataflow",
		"dataproc":    "Cloud Dataproc",
		"memorystore": "Cloud Memorystore",
		"filestore":   "Cloud Filestore",
	}
	if v, ok := known[s]; ok {
		return v
	}
	return titleCase(s)
}

// titleCase capitalizes the first letter of each word (space-separated).
func titleCase(s string) string {
	prev := ' '
	return strings.Map(func(r rune) rune {
		if prev == ' ' || prev == '/' {
			prev = r
			return unicode.ToUpper(r)
		}
		prev = r
		return r
	}, s)
}
