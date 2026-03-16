# PRD: Crossplane Cost Visibility

**Created**: 2026-03-13
**Status**: In Progress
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

## Design Decisions

### OpenCost Integration

- OpenCost's `Service` field uses AWS CUR `line_item_product_code` values (e.g., `AmazonRDS`, `AmazonEC2`, `AmazonS3`) — not friendly display names. The mapping file must use these exact codes.
- OpenCost's `ProviderID` field contains the cloud resource ARN (from CUR `line_item_resource_id`). This is the primary key for correlating a Crossplane MR to its actual billing data.
- OpenCost is optional — the controller starts with static pricing via AWS Pricing API (Milestone 2). OpenCost integration for actual costs comes later (Milestone 4).

### Cost Correlation

- **Primary**: Match `status.atProvider.arn` (or `status.atProvider.id`) from the Crossplane MR against OpenCost's `providerID` field
- **Secondary**: Tag-based matching via `crossplane-mr` tag in billing data
- **Fallback**: Static pricing lookup from AWS Pricing API based on MR spec fields

### Static Pricing Estimates

- Use AWS Pricing API with spec fields mapped to pricing filter keys
- Value mappings translate between Crossplane values and AWS Pricing API values (e.g., Crossplane `postgres` → Pricing API `PostgreSQL`)
- Each mapping entry includes the `pricingServiceCode` for the AWS Pricing API

### AI Mapping Generation Approach

- Start with a **Claude Code skill/prompt** to generate mappings interactively from Crossplane CRDs
- Iterate on prompt quality using real CRDs until output is consistently accurate
- Convert the proven prompt into automation (GitHub Action/CLI tool) once validated
- This avoids investing in tooling before the prompt is right

### Single Unified Mapping File

- Use a single `mappings/resources.yaml` for all providers (AWS, Azure, GCP) instead of per-provider files
- Each entry is self-describing via `cloud.provider` field
- Controller loads one file at startup, builds one in-memory map keyed by `apiGroup/kind/version` for O(1) lookup
- The mapping file must be built before the controller or kubectl plugin — everything depends on it

### Two-Stage Mapping Population

- The mapping file is populated in two stages:
  - **Stage 1 (Go code)**: Fetches CRD schemas, writes entries with `crossplane` and `crd` sections populated, `cloud`/`correlation`/`pricing` sections empty
  - **Stage 2 (AI skill)**: Reads the file, finds entries with empty `cloud` section (= unmapped), uses `crd.specFields` and `crd.statusFields` to infer billing mappings, fills them in
- An unmapped resource = an entry where `cloud` is empty
- Re-running fetch on a new provider version adds new entries without touching existing mapped ones

### CRD Source

- Fetch CRD schemas from GitHub raw YAML: `https://raw.githubusercontent.com/upbound/provider-aws/main/package/crds/{apiGroup}_{plural}.yaml`
- No authentication needed, pure Kubernetes CRD YAML with full OpenAPI v3 schema
- Alternative sources for future consideration: OCI registry (`xpkg.upbound.io`), Upbound Marketplace MCP Server

### Two-Phase Mapping Pipeline (A1/A2)

- **Phase A1**: Claude Code skill + Go CRD fetch code for interactive mapping generation. Validates prompt quality with real CRDs.
- **Phase A2**: Convert to standalone executable agent that can run in GitHub Actions, locally, or anywhere else. Automated pipeline triggered on provider releases.

### Config-Driven CRD Discovery

- Instead of hardcoding individual target resources, provider families are listed in `config/providers.yaml`
- All CRDs for each family are discovered automatically via the GitHub tree API
- This scales better: adding a family discovers all its resource types, not just hand-picked ones
- Config supports multiple providers, each with `repo`, `domain`, and `families` fields — ready for Azure/GCP without code changes

### CRD Field Filtering

- Crossplane `*Ref`, `*Refs`, and `*Selector` fields are filtered out during CRD parsing
- These are Crossplane reference plumbing (cross-resource links, label selectors) with no relevance to billing
- Reduces field count significantly, saving context tokens when the AI skill processes CRD data

### Split CRD Storage

- CRD field data (`specFields`, `statusFields`) is stored in separate files under `mappings/crds/` (one file per resource type, e.g., `rds.aws.upbound.io_instance.yaml`)
- `mappings/resources.yaml` contains only the runtime mapping data: `crossplane`, `cloud`, `correlation`, `pricing`
- This keeps the mapping file lean for controller consumption and allows the AI skill to load CRD data selectively per resource

### OpenCost Reference Data Scope

- `mappings/opencost-ref.yaml` contains **category mappings** (service→category like `AmazonRDS→Storage`), not a complete inventory of trackable resources
- OpenCost tracks costs at the billing line item level — it processes whatever shows up in AWS CUR, GCP billing exports, or Azure billing exports. Any service that appears in billing data is trackable, not just the ~26 services in the reference file
- Services not in the reference file fall into `defaultCategory: Other` — still tracked, just categorized generically
- The reference file answers "what OpenCost category should this service get?" not "can OpenCost track this resource?"
- The `cloud.service` field in resource mappings must match the exact billing service code (e.g., `AmazonRDS` from AWS CUR `line_item_product_code`). For services not in the reference file, the AI skill infers the code from its knowledge of cloud billing — the reference file serves as verification, not as the sole source
- **Open question**: Whether to augment the reference data with a more complete service code list (e.g., from AWS Pricing API) to improve verification coverage beyond the ~14 AWS codes currently parsed from OpenCost

## Components

### 1. Kubernetes Controller

Watches Crossplane managed resources and writes cost annotations.

**Responsibilities:**
- Watch all Crossplane MRs in the cluster
- For running resources: query OpenCost Cloud Costs API to get actual cost, correlate with MR via `status.atProvider` ARN matched against OpenCost `providerID`
- For pre-deploy resources: look up estimated cost from AWS Pricing API based on MR spec fields mapped through the provider-to-billing mapping
- Write cost as annotations on the MR: `cost.crossplane-cost/monthly`, `cost.crossplane-cost/source: actual|estimate`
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

A YAML mapping file that translates Crossplane MR kinds to cloud billing services and identifies which spec fields drive pricing.

**Mapping schema (`mappings/resources.yaml`):**
```yaml
apiVersion: cost.crossplane-cost/v1alpha1
kind: ResourceMappings
metadata:
  generatedAt: "2026-03-13T00:00:00Z"
mappings:
  # Fully mapped resource (after AI skill fills in cloud/correlation/pricing)
  - crossplane:
      apiGroup: rds.aws.upbound.io
      kind: Instance
      version: v1beta3
    cloud:
      provider: AWS
      service: AmazonRDS
      category: Other
    correlation:
      arnPath: status.atProvider.arn
      idPath: status.atProvider.id
    pricing:
      pricingServiceCode: AmazonRDS
      regionPath: spec.forProvider.region
      dimensions:
        - specPath: spec.forProvider.instanceClass
          pricingKey: instanceType
          pricingDimension: Hrs
        - specPath: spec.forProvider.engine
          pricingKey: databaseEngine
          valueMapping:
            postgres: PostgreSQL
            mysql: MySQL

  # Unmapped resource (after Stage 1 only, cloud/correlation/pricing empty)
  - crossplane:
      apiGroup: sqs.aws.upbound.io
      kind: Queue
      version: v1beta2
    cloud: {}
    correlation: {}
    pricing: {}
```

**CRD fields (`mappings/crds/rds.aws.upbound.io_instance.yaml`):**
```yaml
crossplane:
  apiGroup: rds.aws.upbound.io
  kind: Instance
  version: v1beta3
specFields:
  - spec.forProvider.instanceClass
  - spec.forProvider.allocatedStorage
  - spec.forProvider.engine
  - spec.forProvider.region
  - spec.forProvider.storageType
  - spec.forProvider.multiAz
statusFields:
  - status.atProvider.arn
  - status.atProvider.id
```

CRD field data is stored separately to keep `resources.yaml` lean. The AI skill reads CRD files from `mappings/crds/` when inferring billing mappings. The controller only loads `resources.yaml`.

**Target AWS resources (initial 20):**

| API Group | Kind | CUR Service |
|-----------|------|-------------|
| rds.aws.upbound.io | Instance | AmazonRDS |
| rds.aws.upbound.io | Cluster | AmazonRDS |
| s3.aws.upbound.io | Bucket | AmazonS3 |
| ec2.aws.upbound.io | Instance | AmazonEC2 |
| ec2.aws.upbound.io | VPC | AmazonVPC |
| ec2.aws.upbound.io | Subnet | AmazonVPC |
| ec2.aws.upbound.io | SecurityGroup | AmazonVPC |
| ec2.aws.upbound.io | EIP | AmazonEC2 |
| ec2.aws.upbound.io | NATGateway | AmazonEC2 |
| eks.aws.upbound.io | Cluster | AmazonEKS |
| eks.aws.upbound.io | NodeGroup | AmazonEKS |
| elbv2.aws.upbound.io | LB | AWSELB |
| lambda.aws.upbound.io | Function | AWSLambda |
| dynamodb.aws.upbound.io | Table | AmazonDynamoDB |
| elasticache.aws.upbound.io | Cluster | AmazonElastiCache |
| elasticache.aws.upbound.io | ReplicationGroup | AmazonElastiCache |
| cloudfront.aws.upbound.io | Distribution | AmazonCloudFront |
| sqs.aws.upbound.io | Queue | AmazonSQS |
| sns.aws.upbound.io | Topic | AmazonSNS |
| route53.aws.upbound.io | Zone | AmazonRoute53 |

Return "cost unavailable" for unmapped kinds. Ship the mapping as a configurable file so users can extend it.

### 4. AI-Driven Mapping Pipeline

Generates billing mapping entries for Crossplane resources using a two-stage approach.

**Stage 1 — CRD Fetch (Go code, deterministic):**
1. Read `config/providers.yaml` for provider families to discover
2. Discover all CRDs per family via GitHub tree API
3. Fetch each CRD YAML from GitHub raw
4. Parse CRD OpenAPI v3 schema to extract `spec.forProvider` and `status.atProvider` field paths (filtering out `*Ref`/`*Refs`/`*Selector` plumbing)
5. Load existing `mappings/resources.yaml`
6. For each resource not already in the file, add an entry with `crossplane` populated, `cloud`/`correlation`/`pricing` empty
7. Write CRD field data to `mappings/crds/{apiGroup}_{kind}.yaml`
8. Write updated mapping file

**Stage 2 — AI Mapping (Claude Code skill or agent):**
1. Read `mappings/resources.yaml`
2. Find entries where `cloud` section is empty (= unmapped)
3. For each unmapped entry, load its CRD fields from `mappings/crds/` and use `specFields` and `statusFields` to infer:
   - The AWS CUR `line_item_product_code` (from the API group)
   - Which `status.atProvider` field contains the ARN or resource ID
   - Which `spec.forProvider` fields drive pricing and their AWS Pricing API filter keys
   - Value mappings between Crossplane field values and Pricing API values
4. Fill in `cloud`, `correlation`, and `pricing` sections

**Why AI works for Stage 2:**
- CRD field names are descriptive (`instanceClass`, `allocatedStorage`)
- Cloud service names are inferrable from API groups (`rds.aws.upbound.io` → RDS)
- Pricing patterns are well-known per service type
- Not safety-critical — wrong mapping results in "cost unavailable", not wrong data

**Phase A1 (interactive):** Claude Code skill + Go fetch code. Human reviews output in real-time.
**Phase A2 (automated):** Convert to standalone executable agent for GitHub Actions. Triggered on provider releases, generates PRs with mapping updates for human review.

## Open Questions

- ~~Should the controller require OpenCost?~~ **Decided**: Start with static pricing (AWS Pricing API). OpenCost is optional for actual costs in Milestone 4.
- What refresh interval for cost data balances accuracy vs. API load?
- Should the kubectl plugin support output formats beyond table (JSON, YAML)?
- How to handle multi-region or multi-account setups where billing data is split?
- Should we support Crossplane Compositions (XRs) in addition to individual MRs?
- How to handle resources that have complex pricing models (e.g., data transfer, IOPS)?
- Should we augment `opencost-ref.yaml` with a more complete service code list (e.g., from AWS Pricing API) so the AI skill can verify service codes for all resource types, not just the ~14 currently parsed from OpenCost source?
- License: Apache 2.0?

## Milestones

- [x] Milestone 1a: CRD fetch & mapping schema — Go code to fetch CRDs from GitHub, parse field paths, write entries into `mappings/resources.yaml` with empty billing sections. CRD field data stored separately in `mappings/crds/`. Config-driven provider discovery via `config/providers.yaml`.
- [ ] Milestone 1b: AI mapping skill — Claude Code skill that reads `mappings/resources.yaml`, finds unmapped entries, infers billing mappings from CRD fields, fills in `cloud`/`correlation`/`pricing` sections. Generate initial 20 AWS resource mappings.
- [ ] Milestone 2: Controller MVP — watch MRs, use mapping file for static pricing lookup via AWS Pricing API, write cost annotations
- [ ] Milestone 3: kubectl plugin — `kubectl cost get` with cost column from annotations
- [ ] Milestone 4: OpenCost integration — actual cost correlation via ARN matching against OpenCost `providerID`
- [ ] Milestone 5: Azure & GCP mappings — extend AI skill and generate mappings for top resources on other clouds
- [ ] Milestone 6: Automate AI pipeline — convert proven skill/prompt into standalone executable agent + GitHub Action for automated mapping updates on provider releases
- [ ] Milestone 7: Documentation and first release
