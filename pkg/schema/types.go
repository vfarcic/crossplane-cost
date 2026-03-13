package schema

// ResourceMappings is the top-level mapping file structure.
type ResourceMappings struct {
	APIVersion string           `yaml:"apiVersion"`
	Kind       string           `yaml:"kind"`
	Metadata   MappingsMetadata `yaml:"metadata"`
	Mappings   []ResourceMapping `yaml:"mappings"`
}

// MappingsMetadata contains provenance information.
type MappingsMetadata struct {
	GeneratedFrom string `yaml:"generatedFrom"`
	GeneratedAt   string `yaml:"generatedAt"`
}

// ResourceMapping is a single resource entry in the mapping file.
// CRD field data is stored separately in mappings/crds/.
type ResourceMapping struct {
	Crossplane  CrossplaneRef  `yaml:"crossplane"`
	Cloud       *CloudRef      `yaml:"cloud"`
	Correlation *Correlation   `yaml:"correlation"`
	Pricing     *PricingConfig `yaml:"pricing"`
}

// CrossplaneRef identifies a Crossplane managed resource type.
type CrossplaneRef struct {
	APIGroup string `yaml:"apiGroup"`
	Kind     string `yaml:"kind"`
	Version  string `yaml:"version"`
}

// CRDFieldsFile is the structure of a per-resource CRD fields file in mappings/crds/.
type CRDFieldsFile struct {
	Crossplane   CrossplaneRef `yaml:"crossplane"`
	SpecFields   []string      `yaml:"specFields"`
	StatusFields []string      `yaml:"statusFields"`
}

// CloudRef maps the resource to a cloud billing service.
type CloudRef struct {
	Provider string `yaml:"provider,omitempty"`
	Service  string `yaml:"service,omitempty"`
	Category string `yaml:"category,omitempty"`
}

// Correlation defines how to find the cloud resource ID from the MR.
type Correlation struct {
	ARNPath string `yaml:"arnPath,omitempty"`
	IDPath  string `yaml:"idPath,omitempty"`
}

// PricingConfig defines how to look up pricing for a resource.
type PricingConfig struct {
	PricingServiceCode string             `yaml:"pricingServiceCode,omitempty"`
	RegionPath         string             `yaml:"regionPath,omitempty"`
	Dimensions         []PricingDimension `yaml:"dimensions,omitempty"`
}

// PricingDimension maps a spec field to a pricing API filter.
type PricingDimension struct {
	SpecPath         string            `yaml:"specPath"`
	PricingKey       string            `yaml:"pricingKey"`
	PricingDimension string            `yaml:"pricingDimension,omitempty"`
	ValueMapping     map[string]string `yaml:"valueMapping,omitempty"`
}
