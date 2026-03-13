# PRD: Crossplane Cost Visibility

**Created**: 2026-03-13
**Status**: Planning
**Priority**: High

## Executive Summary

A Kubernetes controller and kubectl plugin that surfaces cost data for Crossplane managed resources. The controller annotates Crossplane MRs with cost information (estimates and actuals), and the kubectl plugin enriches `kubectl get` output with a cost column. An AI-driven mapping pipeline keeps provider-to-billing-service mappings up to date as new Crossplane provider releases ship.

## Problem Statement

Crossplane users have no visibility into what their managed resources cost. Cloud billing consoles are disconnected from the Kubernetes control plane where resources are defined and managed. There is no way to see cost alongside resource status when running `kubectl get`, and no way to estimate cost before applying a resource.

## Success Criteria

- Running `kubectl cost get <kind>` shows the same output as `kubectl get <kind>` with an additional cost column
- Cost annotations are written to Crossplane MRs automatically by the controller
- Pre-deploy cost estimates are available for resources that haven't been provisioned yet
- Mapping covers the top 20-30 most common resource types across AWS, Azure, and GCP
- New provider releases trigger automated mapping updates via AI

## Components

### 1. Kubernetes Controller

Watches Crossplane managed resources and writes cost annotations.

**Responsibilities:**
- Watch all Crossplane MRs in the cluster
- For running resources: query OpenCost Cloud Costs API to get actual cost, correlate with MR via tags or `status.atProvider` resource ID (e.g., ARN)
- For pre-deploy resources: look up estimated cost from cloud pricing APIs based on MR spec fields (instance type, region, storage size, etc.)
- Write cost as annotations on the MR (e.g., `cost.crossplane-cost/monthly`, `cost.crossplane-cost/source: actual|estimate`)
- Refresh costs on a configurable interval

### 2. kubectl Plugin

A `kubectl-cost` binary that enriches standard `kubectl get` output.

**Responsibilities:**
- Accept the same arguments as `kubectl get` (e.g., `kubectl cost get rds`, `kubectl cost get bucket -n my-namespace`)
- Execute `kubectl get` for the requested resource
- Read cost annotations from each resource
- Append a `COST/MO` column to the output
- Display "N/A" for resources without cost data

**Example output:**
```
$ kubectl cost get rds
NAME          READY   SYNCED   AGE   COST/MO
my-postgres   True    True     30d   $42.50
my-mysql      True    True     15d   $128.00
```

### 3. Provider-to-Billing Mapping

A mapping file that translates Crossplane MR kinds to cloud billing service names and identifies which spec fields drive pricing.

**Mapping structure (per resource type):**
- Crossplane API group/kind → Cloud billing service name
- Spec fields that drive pricing (instance type, storage, region, etc.)
- Pricing dimensions (per-hour, per-GB, per-request, etc.)

**Example:**
```yaml
mappings:
  - apiGroup: rds.aws.upbound.io
    kind: Instance
    billingService: "Amazon Relational Database Service"
    pricingFields:
      - specPath: spec.forProvider.instanceClass
        dimension: instance-type
      - specPath: spec.forProvider.allocatedStorage
        dimension: storage-gb
      - specPath: spec.forProvider.region
        dimension: region
```

**Scope:** Start with the top 20-30 most common resources across AWS, Azure, and GCP. Return "cost unavailable" for unmapped kinds. Ship the mapping as a configurable file so users can extend it.

### 4. AI-Driven Mapping Pipeline

A GitHub Action that automatically generates mapping updates when new Crossplane provider versions are released.

**Process:**
1. Trigger on new release of watched Crossplane providers (e.g., `upbound/provider-aws`)
2. Extract CRD schemas from the release
3. Diff against existing mappings to identify new/changed resource types
4. AI analyzes new CRDs — infers billing service, pricing fields, and dimensions from field names and API group
5. Generate a PR with proposed mapping additions/updates
6. Human review and merge

**Why AI works here:**
- CRD field names are descriptive (`instanceClass`, `allocatedStorage`)
- Cloud service names are inferrable from API groups (`rds.aws.upbound.io` → RDS)
- Pricing patterns are well-known per service type
- Not safety-critical — wrong mapping results in "cost unavailable", not wrong data

## Cost Correlation Strategies

For linking a Crossplane MR to its cloud billing line item:

1. **Tags** (preferred): Ensure MRs have a consistent tag (e.g., `crossplane-mr: <name>`) that flows into cloud billing. Controller matches tag in OpenCost billing data back to the MR.
2. **Resource ID**: Use `status.atProvider` fields (ARN, resource ID) to match against billing data. More reliable but requires provider-specific parsing.
3. **Static pricing lookup** (fallback): Use cloud pricing APIs to estimate from MR spec without correlating to billing. Works for pre-deploy and when billing correlation fails.

## Open Questions

- Should the controller require OpenCost, or should it also work standalone using cloud pricing APIs directly?
- What refresh interval for cost data balances accuracy vs. API load?
- Should the kubectl plugin support output formats beyond table (JSON, YAML)?
- How to handle multi-region or multi-account setups where billing data is split?
- Should we support Crossplane Compositions (XRs) in addition to individual MRs?
- How to handle resources that have complex pricing models (e.g., data transfer, IOPS)?
- License: Apache 2.0?

## Milestones

- [ ] Milestone 1: Discovery & design — finalize mapping format, investigate OpenCost Cloud Costs API and cloud pricing APIs, resolve open questions
- [ ] Milestone 2: Controller MVP — watch MRs, static pricing lookup for top 10 AWS resources, write annotations
- [ ] Milestone 3: kubectl plugin — `kubectl cost get` with cost column from annotations
- [ ] Milestone 4: OpenCost integration — actual cost correlation via tags/resource IDs
- [ ] Milestone 5: Azure and GCP mappings — extend to top resources on other clouds
- [ ] Milestone 6: AI mapping pipeline — GitHub Action for automated mapping updates on provider releases
- [ ] Milestone 7: Documentation and first release
