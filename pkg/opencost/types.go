package opencost

// OpenCostReference is the top-level structure for the opencost-ref.yaml file.
type OpenCostReference struct {
	APIVersion string              `yaml:"apiVersion"`
	Kind       string              `yaml:"kind"`
	Metadata   OpenCostRefMetadata `yaml:"metadata"`
	Providers  []ProviderRef       `yaml:"providers"`
}

// OpenCostRefMetadata contains provenance information.
type OpenCostRefMetadata struct {
	Source      string `yaml:"source"`
	GeneratedAt string `yaml:"generatedAt"`
}

// ProviderRef defines a cloud provider's service-to-category mappings.
type ProviderRef struct {
	Name            string           `yaml:"name"`
	DomainSuffix    string           `yaml:"domainSuffix"`
	ServiceMappings []ServiceMapping `yaml:"serviceMappings"`
	DefaultCategory string           `yaml:"defaultCategory"`
}

// ServiceMapping maps a cloud billing service code to an OpenCost category.
type ServiceMapping struct {
	Service  string `yaml:"service"`
	Category string `yaml:"category"`
}
