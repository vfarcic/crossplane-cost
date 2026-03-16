---
name: map-costs
description: Map a Crossplane managed resource to its cloud billing service, OpenCost category, correlation paths, and pricing dimensions
argument-hint: "[apiGroup/Kind]"
---

# Map Costs

Maps a Crossplane managed resource type to its cloud billing metadata.

## Input

`$ARGUMENTS` should be `<apiGroup>/<Kind>` (e.g., `rds.aws.upbound.io/Instance`).

If no argument is provided, list all unmapped resources from `mappings/resources.yaml` and ask which one to map.

## Workflow

1. **Parse the argument** — split `$ARGUMENTS` on `/` to get `apiGroup` and `Kind`.

2. **Read `mappings/resources.yaml`** — find the matching entry by `crossplane.apiGroup` and `crossplane.kind` (case-insensitive kind match).

3. **Read the CRD fields file** — load `mappings/crds/<apiGroup>_<kind>.yaml` (lowercase) to get `specFields` and `statusFields`.

4. **Read `mappings/opencost-ref.yaml`** — find the provider entry matching the domain suffix (e.g., `aws.upbound.io` domain suffix matches resources with `*.aws.upbound.io` API groups).

5. **Infer the mapping fields**:

   ### cloud section
   - **cloud.provider**: Infer from domain suffix (`*.aws.upbound.io` → `AWS`, `*.gcp.upbound.io` → `GCP`, `*.azure.upbound.io` → `Azure`).
   - **cloud.service**: Determine the cloud provider's billing service code for this resource type. Use the API group prefix (e.g., `rds` → `AmazonRDS`, `s3` → `AmazonS3`, `ec2` → `AmazonEC2`) and your knowledge of cloud billing. **Verify** the service code exists in opencost-ref.yaml's serviceMappings for that provider. If it doesn't exist, use the best guess and add a YAML comment noting it's unverified.
   - **cloud.category**: Look up the category from opencost-ref.yaml based on the service code. Use the provider's `defaultCategory` if not found.

   ### correlation section
   - **correlation.arnPath**: Search `statusFields` for a field ending in `.arn`. Use the full path (e.g., `status.atProvider.arn`).
   - **correlation.idPath**: Search `statusFields` for a field ending in `.id`. Use the full path (e.g., `status.atProvider.id`).

   ### pricing section
   For **billable resources** (Instance, Cluster, etc.):
   - **pricing.pricingServiceCode**: The pricing API service code (e.g., `AmazonRDS` for AWS RDS).
   - **pricing.regionPath**: Search `specFields` for a field ending in `.region`. Use the full path.
   - **pricing.dimensions**: Infer from CRD spec fields which are pricing-relevant. For each dimension provide `specPath`, `pricingKey`, and optionally `pricingDimension` and `valueMapping`.

   For **non-billable resources** (ParameterGroup, SubnetGroup, OptionGroup, EventSubscription, ClusterEndpoint, ClusterActivityStream, RoleAssociation, ProxyEndpoint, ClusterSnapshot, Snapshot):
   - Set `pricing: {}` (empty) — these resources don't have their own billing line items.

6. **Update `mappings/resources.yaml`** — modify only the matched entry's `cloud`, `correlation`, and `pricing` sections. Preserve all other entries unchanged.

7. **Show the mapping** — display the completed mapping to the user for review.

## Important rules

- ALWAYS read opencost-ref.yaml for service codes and categories — never hardcode them.
- ALWAYS read the CRD fields file for field paths — never guess field names.
- Only modify the single matched entry in resources.yaml. Do not touch other entries.
- Use `omitempty` semantics: leave empty string fields out rather than setting them to "".
- When uncertain about a pricing dimension mapping, add a YAML comment explaining the uncertainty.
