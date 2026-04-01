# Deskribe
## Your Codebase Is the Source of Truth. Your Docs Should Reflect It.
### Product Requirements Document — v1.1 · 2026

| Field | Detail |
|---|---|
| **Product Name** | Deskribe |
| **Version** | v1.1 |
| **Status** | Pre-build — Strategy Validated |
| **Primary Author** | Founder |
| **Target Launch** | Q3 2026 (Phase 1 OSS CLI) |
| **Business Model** | Open-source CLI + Cloud SaaS + On-premise Enterprise |
| **Primary Stack** | Go (CLI), TypeScript (adapters), React (portal UI) |
| **Primary Market** | Global — English-first, Asia-Pacific growth market |

---

## Table of Contents

- [1. Executive Summary](#1-executive-summary)
- [2. Problem Statement](#2-problem-statement)
- [3. Solution](#3-solution)
- [4. Target Users & ICPs](#4-target-users--icps)
- [5. Feature Requirements](#5-feature-requirements)
- [6. Core Platform Architecture](#6-core-platform-architecture)
- [7. Growth & Distribution Architecture](#7-growth--distribution-architecture)
- [8. User Journeys](#8-user-journeys)
- [9. Pricing Strategy](#9-pricing-strategy)
- [10. Financial Projections](#10-financial-projections)
- [11. Product Roadmap](#11-product-roadmap)
- [12. Technical Architecture](#12-technical-architecture)
- [13. Success Metrics & KPIs](#13-success-metrics--kpis)
- [14. Risks & Mitigation](#14-risks--mitigation)
- [15. Competitive Positioning](#15-competitive-positioning)
- [16. Go-to-Market Strategy](#16-go-to-market-strategy)
- [17. Open Questions & Decisions](#17-open-questions--decisions)
- [18. Glossary](#18-glossary)

---

## 1. Executive Summary

Deskribe is an open-source documentation engine that treats the codebase as the single source of truth. By attaching thin runtime adapters to Express, Gin, and Chi routers — and running static parsers against Prisma, golang-migrate, sqlc, and Supabase schemas — Deskribe generates a unified `deskribe.json` spec on every CI run, detects drift against the last committed version, and fails the PR if documentation falls out of sync.

The open-source CLI is the acquisition channel. The cloud portal — offering hosted documentation, a cross-service architecture graph, drift alerts, and ADR history — is the monetization layer. An on-premise option unlocks enterprise and regulated industries.

The software documentation tools market is valued at **$6.32 billion in 2024** and projected to reach **$12.45 billion by 2033** at 8.12% CAGR. The broader software development tools market stands at **$7.44 billion in 2026**, growing at 16.12% CAGR. Deskribe targets the underserved intersection: teams that need docs to stay current with code, not just look good.

The single most important insight driving Deskribe: every existing documentation tool asks developers to write documentation. Deskribe doesn't. It reads what developers already wrote — the code itself.

---

## 2. Problem Statement

### 2.1 The Sync Problem

Documentation drifts from code because writing documentation is a separate, manual act from writing code. In practice, developers update routes, rename tables, and change schemas constantly. Documentation sits in Notion, Confluence, Swagger UI, or a README — disconnected from the repository, updated only when someone remembers, and never verified against the actual system.

The result: new team members trust the docs, get burned, and stop trusting them. Tech leads hold tribal knowledge. Onboarding takes weeks longer than it should.

### 2.2 The Consolidation Problem

Existing tools solve fragments of the problem. Swagger / OpenAPI covers API routes. Prisma has its own schema viewer. DBDiagram covers entity relationships. Mintlify and GitBook cover narrative documentation. Backstage covers service catalogs for large enterprises. No single tool connects these layers for the team that is small enough not to have a dedicated platform team but large enough to feel the pain.

A team with 10 engineers and 20 repos has zero reliable way to answer: "What tables does the payments service write to, which APIs expose them, and what changed in the last sprint?"

### 2.3 The Cost of the Status Quo

- Developers spend an estimated **4+ hours per week** resolving documentation confusion (Stack Overflow 2025 Developer Survey)
- Over 70% of SaaS teams consider documentation a core product feature (Gartner), yet most treat it as an afterthought
- Backstage — the leading open-source solution for service catalogs — requires 7 full-time engineers and 12 months to reach production value for 300 developers, at an initial cost of over $1 million
- No existing tool detects and **blocks** documentation drift in CI/CD

---

## 3. Solution

### 3.1 What Deskribe Is

Deskribe is a documentation compiler. It reads your existing code artifacts — router registrations, schema files, migration SQL — and compiles them into a unified, versioned documentation spec. No annotations to write. No portal to maintain manually. No separate workflow to remember.

![Platform Architecture — Ingestion Layer (adapters + parsers) feeding the Output Layer (OpenAPI spec + DB schema + deskribe.json), flowing into Cloud Portal and On-Premise layers, with a Virality Loop at the bottom](platform_architecture.png)

| Layer | What it does |
|---|---|
| **Ingestion Layer** | Runtime adapters (Express, Gin, Chi) + static parsers (Prisma, golang-migrate, sqlc, Supabase) |
| **Output Layer** | Partial OpenAPI 3.x spec + DB schema spec + merged `deskribe.json` + local portal (Scalar) |
| **Cloud Portal Layer** | Hosted docs, cross-service graph, drift alerts, ADR history, unified search |
| **On-Premise** | Self-hosted Deskribe server, same API contract, SSO, audit logs |
| **Virality Loop** | PR drift comments, shared portal links, OSS → cloud upsell |

### 3.2 The Progressive Annotation Model

Every tool in this space asks for something from the developer: write JSDoc, add decorators, maintain a YAML file, update a Confluence page. Deskribe's baseline promise is the opposite: **add one line to your router setup, run one CLI command, get your docs.** For DB documentation, the promise is even stronger — zero code change, just point the CLI at your schema files.

But runtime adapters have an honest limitation: they can capture routes, params, and middleware chains, but they cannot observe request/response schemas without running the application's handlers. This produces valid but partial OpenAPI output — routes are complete, schemas are marked `x-deskribe-unresolved`.

Deskribe resolves this with **Schema Hints** — a completely optional, zero-requirement mechanism for progressively enriching schema coverage. Schema hints are not annotations in the swaggest/openapi-go sense. They are not a prerequisite for using Deskribe. A route without a schema hint still appears in the spec and is tracked for drift. Schema hints are purely additive: teams adopt them when full contract coverage becomes important, at their own pace, route by route.

```go
// Gin — schema hints are optional middleware, not required
r.GET("/users/:id", handler)                                     // works, schema unknown
r.POST("/orders", deskribe.Schema(CreateOrderReq{}, OrderRes{}), handler) // full schema
```

```ts
// Express — same pattern
app.get('/users/:id', handler)                                   // works, schema unknown
app.post('/orders', deskribe.schema(CreateOrderReq, OrderRes), handler) // full schema
```

The critical distinction from SDK-style tools like swaggest: **there is no penalty for not using schema hints.** The product works completely without them. This preserves the zero-friction adoption promise while giving power users a clear path to full OpenAPI contracts.

### 3.3 The Migration Path

Deskribe does not require teams to abandon existing tooling. Teams already using Swagger UI can import their existing OpenAPI spec and Deskribe augments it with DB schema, drift detection, and the cross-service graph. The onboarding path is:

1. `deskribe init` — auto-detects stack, writes `deskribe.config.json`
2. Add one adapter line to the router
3. `deskribe generate` — produces first spec
4. Add `deskribe generate && deskribe diff` to CI pipeline
5. `deskribe push` — connect to cloud portal (optional)

---

## 4. Target Users & ICPs

### 4.1 ICP Table

| Tier | Persona | Phase | Description |
|---|---|---|---|
| **Primary** | Tech Lead / Staff Engineer | Phase 1 | 5–50 engineer teams. Embarrassed by outdated docs. Has authority to enforce CI gates. Feels the drift problem personally. The decision-maker for adopting Deskribe. |
| **Primary** | Individual Developer (TypeScript/Go) | Phase 1 | Discovers Deskribe via search or peer recommendation. First user in their org. Installs the CLI on their own repo. The evangelist. |
| **Secondary** | Engineering Manager / VP Engineering | Phase 2 | Cares about onboarding speed, reducing support tickets, and making architectural decisions visible. Sponsors the cloud tier purchase. |
| **Secondary** | Platform / DevEx Engineer | Phase 2 | Teams with 50+ engineers and multiple repos. Evaluates Deskribe as a replacement or complement to Backstage. Cares about the service catalog and on-premise option. |
| **Enterprise** | CTO / Head of Engineering (regulated industry) | Phase 3 | Fintech, healthtech, government. Cannot send code-derived specs to a third-party SaaS. Requires on-premise. The on-premise enterprise buyer. |
| **Stretch** | Technical Writer | Phase 3 | Uses Deskribe's output as a structured input to narrative documentation. Eliminates the step of manually extracting endpoint lists and table schemas. |

### 4.2 Primary Persona

**Budi, Staff Engineer — Series B Fintech, Jakarta**

Budi leads a backend team of 12 engineers building a payments platform in Go and TypeScript. The team has 27 repositories. Their "documentation" is a mix of a half-maintained Notion wiki, some Swagger YAML files that haven't been touched in 6 months, and tribal knowledge in Budi's head.

Every time a new engineer joins, Budi spends 3–4 hours on a documentation walkthrough that is outdated by the time it happens. When the mobile team calls a deprecated endpoint, Budi finds out via a 2am incident. When the data team asks what tables the payments service writes to, nobody can answer confidently.

**JTBD:** Budi needs to make his team's architecture legible — to new joiners, to other teams, to himself — without creating a new manual process that nobody will maintain.

**Trigger moment:** A PR gets merged that changes the `transactions` table schema. The frontend team builds against the old schema for two weeks before discovering the mismatch. Budi decides that day that the team needs something that catches this automatically.

**Why Deskribe:** Budi finds Deskribe via a GitHub trending search for Go documentation tools. He runs `deskribe init` in the payments repo, adds three lines to the Gin setup, and has his first spec in 15 minutes. He adds it to CI that afternoon. The next PR that touches a route or schema triggers an automated comment. His tech lead peers at other companies see the PR comment and ask what tool it is.

---

## 5. Feature Requirements

### 5.1 Priority Code Legend

| Code | Meaning |
|---|---|
| **P0** | Required for launch. Product does not ship without this. |
| **P1** | Required for traction. Ships within 4 weeks of launch. |
| **P2** | Required for monetization. Cloud tier feature. |
| **P3** | Enterprise / future. Phase 3 or on-premise only. |

### 5.2 Feature Tables by Phase

**Phase 1 — OSS CLI (Weeks 1–12)**

| Feature | Priority | Description |
|---|---|---|
| `deskribe init` | P0 | Auto-detects Prisma, Gin, Chi, Express, golang-migrate, sqlc. Writes `deskribe.config.json`. Guided setup wizard. |
| Express adapter | P0 | Runtime instrumentation. One-line integration. Captures method, path, params, middleware chain. |
| Gin adapter | P0 | Wraps `gin.Engine`. Uses `r.Routes()` natively. Zero false negatives. |
| Chi adapter | P0 | Uses `chi.Walk` to traverse full route tree. |
| Prisma parser | P0 | Parses `schema.prisma` DSL. Extracts models, fields, types, relations (explicit FK). |
| golang-migrate parser | P0 | Parses `*.sql` migration files. Extracts CREATE TABLE, ALTER TABLE. Infers relations via naming convention. |
| sqlc parser | P0 | Parses `sqlc.yaml` + `.sql` query files. Extracts tables and query signatures. |
| Supabase parser | P0 | Parses local `/supabase/migrations/*.sql`. Same engine as golang-migrate parser. |
| `deskribe generate` | P0 | Orchestrates all adapters and parsers. Outputs merged `deskribe.json` to repo root. |
| `deskribe diff` | P0 | Compares current spec against last committed spec. Outputs human-readable drift report. |
| GitHub Action | P0 | Official action: run generate + diff on every PR. Post drift comment if delta exists. |
| GitLab CI template | P1 | Official CI template for GitLab pipelines. Same behavior as GitHub Action. |
| `deskribe serve` | P1 | Local documentation server. Scalar UI for API explorer (embedded, not custom-built). Mermaid-rendered ER diagram for DB schema. Watch mode auto-regenerates on file change. |
| Relation auto-inference | P1 | Naming convention inference (`user_id` → `users.id`). Confidence scoring. `--relation=strict/auto` toggle. |
| OpenAPI 3.x output | P1 | Valid partial OpenAPI 3.x. `x-deskribe-unresolved` extension for incomplete schema fields. |
| Schema Hints — Go | P1 | Optional `deskribe.Schema(ReqType{}, ResType{})` middleware for Gin and Chi. Zero requirement. Enriches OpenAPI schema inline when used. Struct tags respected. |
| Schema Hints — TypeScript | P1 | Optional `deskribe.schema(ReqType, ResType)` middleware for Express. Zero requirement. Infers schema from TypeScript types at adapter registration time. |
| Schema Hints coverage report | P1 | `deskribe generate` outputs schema coverage summary: N routes with full schemas, N with partial, N unresolved. Gives teams visibility into enrichment progress without pressure. |

**Phase 2 — Cloud Portal (Weeks 13–24)**

| Feature | Priority | Description |
|---|---|---|
| Cloud portal | P2 | Hosted documentation portal per repo. Auto-syncs on `deskribe push`. Custom subdomain. |
| Cross-service graph | P2 | Multi-repo architecture diagram. Shows API dependencies, shared DB tables, service relationships. The 50-repo killer feature. |
| Drift alerts | P2 | Slack and email notifications when drift is detected. Configurable thresholds. |
| ADR history | P2 | Git-commit-linked Architecture Decision Records. Prompted on significant structural changes. |
| Portal access control | P2 | Team invites, viewer/editor roles, private/public portal toggle. |
| Unified search | P2 | Full-text search across all repos in an organization's Deskribe workspace. |
| Changelog generation | P2 | Auto-generated changelog from spec diffs over time. Human-readable summary of every API and schema change. |
| `deskribe push` cloud mode | P2 | Push spec to Deskribe Cloud. Reads `DESKRIBE_TOKEN` from env. |

**Phase 3 — Enterprise & Expansion (Weeks 25+)**

| Feature | Priority | Description |
|---|---|---|
| On-premise server | P3 | Self-hosted Deskribe server. Same API contract as cloud. Docker/Helm chart distribution. |
| `deskribe push --target` | P3 | Push to on-premise Deskribe instance. |
| SSO / SAML | P3 | Enterprise SSO integration (Okta, Azure AD, Google Workspace). |
| Audit logs | P3 | Full event log of spec changes, user access, portal modifications. |
| NestJS adapter | P3 | Static AST parser for NestJS decorators. High confidence output. |
| FastAPI parser | P3 | Python AST parser for FastAPI decorators + type hints. |
| TypeScript schema enrichment | P3 | Static analysis of handler files to enrich OpenAPI response schemas. |
| `deskribe config` | P3 | Interactive reconfiguration. Change cloud target, update token, switch mode. |

---

## 6. Core Platform Architecture

### 6.1 The Tooling-First Principle

Deskribe is positioned as a tooling layer on top of existing spec formats — not a new spec format. This means:

- Router adapters output **OpenAPI 3.x**. No proprietary format. Integrates with existing Swagger UI, Redocly, Scalar, or Mintlify deployments.
- DB parsers output a Deskribe-specific schema JSON, but it is designed to be readable and exportable.
- The `deskribe.json` merged spec is the orchestration artifact — it references both output types and adds drift metadata, confidence scores, and ADR links.

This approach means teams can adopt Deskribe incrementally and never feel locked in.

### 6.2 Adapter vs Parser Strategy

The critical architectural decision: adapters are used for **router frameworks** (runtime instrumentation), parsers are used for **DB tools** (static file analysis). These require different integration strategies because router registrations may be dynamic and only fully knowable at runtime, while schema files are static artifacts.

| Integration Type | When Used | Why |
|---|---|---|
| **Runtime adapter** | Express, Gin, Chi | Dynamic route registration; static AST is unreliable |
| **Static parser** | Prisma, golang-migrate, sqlc, Supabase | File-based artifacts; fully parseable without running the app |
| **Filesystem parser** | Next.js (Phase 3) | Routes defined by directory structure |

### 6.3 The `deskribe.json` Spec

This is the single artifact that gets committed to the repository and becomes the drift comparison target.

```json
{
  "service": "payments-api",
  "version": "git-sha-abc123",
  "generated_at": "2026-04-01T09:00:00Z",
  "api": {
    "source": "gin-adapter",
    "spec": "openapi-3.x",
    "routes": [...]
  },
  "database": {
    "source": "prisma",
    "tables": [...],
    "relations": [
      {
        "from": "orders.user_id",
        "to": "users.id",
        "type": "many-to-one",
        "inferred": true,
        "confidence": 0.87
      }
    ]
  },
  "drift": {
    "status": "clean",
    "last_clean_sha": "def456",
    "changes": []
  }
}
```

### 6.4 Key Technical Challenges

**Express dynamic route registration:** The runtime adapter approach solves this but requires the application to be bootable in CI. Teams with complex startup dependencies (database connections, external services) need the adapter to support a "scan mode" that skips those dependencies. Scan mode must be documented and tested.

**SQL dialect variance:** golang-migrate and Supabase parsers must handle PostgreSQL, MySQL, and SQLite dialects. The parser must gracefully degrade on unsupported syntax rather than failing silently or crashing.

**Relation confidence scoring:** The auto-inference algorithm must be deterministic and transparent. Developers must be able to see exactly which rules triggered a relation inference and override them in `deskribe.config.json`.

---

## 7. Growth & Distribution Architecture

### 7.1 The Discovery Gap

No existing tool occupies the position Deskribe targets: code-native, framework-agnostic, drift-detecting documentation that works for both TypeScript and Go stacks simultaneously. Developers searching for "auto generate api docs from gin" or "prisma erd generator ci" currently find fragmented solutions. Deskribe targets this organic search gap with an OSS CLI that solves the problem completely in one install.

### 7.2 How Growth Works

![Growth & Distribution Architecture — Individual Dev to Team Adoption to 50-Repo Problem, through Viral Growth Flywheel, converting to OSS Free, Cloud Free, and Cloud Team tiers, with Enterprise at the bottom](discovery_marketplace.png)

The growth architecture has three stages:

- **Stage 1 — Individual Discovery:** Developer finds Deskribe via search or peer referral. Installs binary. Gets working docs in under 15 minutes. First dopamine hit.
- **Stage 2 — Team Viral Spread:** Developer shares with colleagues. CI drift comment appears on a PR. Every reviewer on that PR sees "Powered by Deskribe." Colleagues install on their own repos.
- **Stage 3 — Cloud Conversion:** Team reaches 5–10 repos. Tech lead wants a unified view. The 50-repo problem surfaces. `deskribe push` and the cloud portal become the obvious next step.

### 7.3 The PR Comment as Primary Marketing Surface

The drift detection PR comment is Deskribe's most valuable marketing surface. It appears in front of every engineer who reviews the PR — including engineers who didn't install Deskribe. The comment format must be:

- Actionable: shows exactly what changed
- Minimal: not noise, only signal
- Branded: "Powered by Deskribe · deskribe.io" on every comment

This is Deskribe's equivalent of Vercel's "Deployed on Vercel" deploy previews — passive, high-visibility, team-spreading branding that requires zero marketing spend.

### 7.4 OSS Moat Protection

The risk with open-source tooling is that large companies self-host everything and never pay. Deskribe's defense: the cross-service graph is genuinely hard to self-host. It requires ingesting specs from dozens of repositories, running relation inference across all of them, maintaining history, and serving a real-time portal. This is non-trivial infrastructure. The on-premise tier should be priced to reflect this, not given away.

---

## 8. User Journeys

### 8.1 Primary User Onboarding (Tech Lead)

| Step | Action | Deskribe Response | Time |
|---|---|---|---|
| 1 | Discovers Deskribe on GitHub or via search | — | — |
| 2 | Reads README, installs binary via `brew install deskribe` or `go install` | — | 2 min |
| 3 | Runs `deskribe init` in repo root | Detects stack. Writes `deskribe.config.json`. Prompts cloud/on-premise/local. | 3 min |
| 4 | Adds adapter line to router | One line. Router-specific snippet shown by `init`. | 2 min |
| 5 | Runs `deskribe generate` | Produces `.deskribe/deskribe.json`. Prints summary of routes and tables found. | 1 min |
| 6 | Runs `deskribe serve` | Opens local portal at `localhost:4040`. API docs + ER diagram visible. | 30 sec |
| 7 | Commits `deskribe.json`, adds CI step | PR raised. Drift detector runs. First PR comment posted. | 10 min |
| 8 | Shares portal/PR comment with team | Colleagues see the drift comment. Ask what tool it is. | Organic |

**North Star for onboarding:** Time from `git clone deskribe` to first working drift detection PR comment < 20 minutes.

### 8.2 Cloud Conversion Journey

| Trigger | User Action | Deskribe Response |
|---|---|---|
| Reaches 3+ repos | Runs `deskribe push` | Prompted to create cloud account. Free tier: up to 3 repos. |
| Shares portal link | Colleague visits `deskribe.io/org/service` | Sees portal. CTA: "Generate docs for your repo in 2 minutes." |
| 5+ repos | Hits free tier limit | Prompted to upgrade. Cross-service graph shown as locked feature preview. |
| Tech lead sees graph preview | Upgrades to Team tier | Cross-service graph unlocked. All repos synced. |

### 8.3 Edge Cases to Handle

- **App won't boot in CI:** Scan mode for adapters — boots application with stubbed dependencies to capture route registrations only.
- **Monorepo:** `deskribe.config.json` supports multiple service configurations within a single repo. Each service produces its own spec section.
- **Private repo + cloud portal:** Portal defaults to private (org-auth required). Public toggle available for open-source projects.
- **Spec too large:** Repos with 500+ endpoints or 100+ tables must still render quickly. Lazy-loading and pagination required in portal UI.
- **Pre-existing OpenAPI spec:** `deskribe init` detects existing `openapi.yaml` and imports it as the API spec baseline, augmenting with DB schema and drift detection only.

---

## 9. Pricing Strategy

### 9.1 Pricing Tiers

| Tier | Price | Repos | Key Features |
|---|---|---|---|
| **OSS / Local** | Free, forever | Unlimited | CLI, local serve, drift detection, deskribe.json. No cloud. |
| **Cloud Free** | $0/month | Up to 3 | Hosted portal, auto-sync on push, shared portal URL, public or private. |
| **Cloud Team** | $49/month per org (up to 10 devs) + $8/dev beyond | Unlimited | Cross-service graph, drift alerts (Slack/email), ADR history, unified search, changelog, custom domain. |
| **Cloud Business** | $149/month per org (up to 30 devs) + $6/dev beyond | Unlimited | Everything in Team + priority support, advanced access control, SAML SSO (cloud-hosted). |
| **Enterprise / On-Premise** | Custom (starting ~$1,500/month) | Unlimited | Self-hosted, air-gapped deployment, SSO, audit logs, SLA, dedicated support. |

### 9.2 Pricing Rationale

**OSS stays free permanently.** This is not negotiable. Any hint of OSS feature gating will destroy community trust and kill the viral loop. The CLI, drift detection, and local serve are always free.

**The Team tier is priced to feel like a bargain.** A tech lead spending 4 hours per week on documentation confusion costs the company ~$200/week in lost engineering time. At $49/month, the Team tier ROI is obvious within the first week. The pricing psychology: this should feel like a no-brainer approval on any engineering expense form.

**The cross-service graph is the Team tier anchor feature.** It is the feature that users cannot get anywhere else and cannot easily self-host. It justifies the upgrade from Free and provides the "wow" moment that drives word of mouth from tech leads to their peers.

**On-premise is priced to reflect its value.** Backstage costs $1M+ to implement. Port starts at $30/seat/month ($9,000/month for 300 developers). Deskribe On-premise at $1,500–5,000/month for an unlimited-seat, self-hosted portal with automatic doc sync is significantly cheaper than alternatives.

---

## 10. Financial Projections

> **Note:** All figures represent a conservative-base scenario. Projections assume organic OSS growth as the primary acquisition channel. No paid marketing spend modeled in Year 1.

### Assumptions

| Assumption | Value |
|---|---|
| OSS CLI monthly installs at launch | 500 |
| Monthly install growth rate (Year 1) | 15% |
| OSS → Cloud Free conversion | 8% |
| Cloud Free → Team conversion | 12% |
| Team → Business upgrade rate | 15% |
| Average Team org size | 8 developers |
| Average Business org size | 20 developers |
| Enterprise deals per year (Year 2+) | 3–5 |
| Monthly churn (Team tier) | 4% |

### 3-Year Projection

| Metric | Year 1 | Year 2 | Year 3 |
|---|---|---|---|
| OSS CLI installs (cumulative) | 8,000 | 35,000 | 90,000 |
| Cloud Free orgs | 640 | 2,800 | 7,200 |
| Cloud Team orgs | 77 | 336 | 864 |
| Cloud Business orgs | 12 | 50 | 130 |
| Enterprise contracts | 0 | 3 | 8 |
| **Monthly Recurring Revenue** | **$4,100** | **$21,400** | **$57,600** |
| **Annual Recurring Revenue** | **$49,200** | **$256,800** | **$691,200** |
| Enterprise ARR (Year 2+) | $0 | $54,000 | $144,000 |
| **Total ARR (inc. enterprise)** | **$49,200** | **$310,800** | **$835,200** |

> Year 1 is a loss-making year. The priority is OSS adoption and community trust, not revenue. ARR targets are secondary to install count and GitHub stars as Year 1 success metrics.

---

## 11. Product Roadmap

### 11.1 Phase Overview

| | Phase 1 (Weeks 1–12) | Phase 2 (Weeks 13–24) | Phase 3 (Weeks 25–52) |
|---|---|---|---|
| **Theme** | OSS CLI — Prove the Loop | Cloud Portal — Monetize the Pain | Enterprise — Defend the Moat |
| **Primary Target** | Individual devs, tech leads | Teams with 5–50 repos | Enterprises, regulated industries |
| **Key Deliverable** | Working drift detection in CI | Cross-service graph live | On-premise deployment |
| **Success Metric** | 1,000 GitHub stars, 50 active repos | 100 paying Team orgs | 3 enterprise contracts |
| **Stack Focus** | Express, Gin, Chi, Prisma, golang-migrate, sqlc | All Phase 1 + cloud infra | NestJS, FastAPI, on-premise |

### 11.2 Phase Gate Milestones

**Phase 1 → Phase 2 gate:** 500+ GitHub stars, 20+ public repos using Deskribe in CI, at least 3 unsolicited public endorsements from tech leads (blog posts, tweets, HN comments).

**Phase 2 → Phase 3 gate:** 50+ paying Team orgs, at least 2 inbound enterprise inquiries, Cloud portal handling 100+ repo syncs per day without degradation.

---

## 12. Technical Architecture

### 12.1 Tech Stack

| Component | Technology | Rationale |
|---|---|---|
| CLI binary | Go | Single distributable binary. No runtime dependency. Fast. Native to Go ecosystem targets. |
| Express adapter | TypeScript / Node.js | Matches target framework language. Published to npm. |
| Gin adapter | Go | Matches target framework language. Published to pkg.go.dev. |
| Chi adapter | Go | Matches target framework language. |
| DB parsers | Go | Unified with CLI binary. No additional install. |
| Cloud portal backend | Next.js (API) + Supabase  (PostgreSQL) | Supabase for spec storage and history. |
| Cloud portal frontend | React + TypeScript + Scalar | Scalar (open-source) as the API explorer — embedded, not rebuilt. Mermaid.js for ER diagrams. Custom React shell for navigation, search, and graph. Decision: Scalar over Redocly or custom renderer for its clean DX, active maintenance, and OpenAPI 3.x fidelity. |
| Cloud infrastructure | Vercel |
| CI integrations | GitHub Actions YAML + GitLab CI YAML | Official templates. Published to GitHub Marketplace. |

### 12.2 Repository Structure

```
github.com/deskribe/          (GitHub organization)
├── deskribe                  ← Main CLI binary (Go)
├── express                   ← Express adapter (TypeScript/npm)
├── gin                       ← Gin adapter (Go/pkg.go.dev)
├── chi                       ← Chi adapter (Go/pkg.go.dev)
├── portal                    ← Cloud portal (Next.js + Supabase)
└── docs                      ← Deskribe's own documentation (dogfooded)
```

### 12.3 Non-Functional Requirements

| Requirement | Target |
|---|---|
| `deskribe generate` execution time | < 10 seconds for repos with < 200 routes and < 50 tables |
| `deskribe serve` cold start | < 3 seconds |
| Spec file size (typical repo) | < 500KB |
| Cloud portal page load | < 2 seconds (P95) |
| Cloud portal uptime | 99.5% (launch), 99.9% (Series A) |
| CLI binary size | < 20MB |
| Adapter overhead (runtime) | < 5ms added to startup time |

### 12.4 Key Technical Challenges

**The Express scan mode problem:** Express apps often connect to databases and external services at startup. The runtime adapter must support a `DESKRIBE_SCAN=true` environment variable that causes the app to register routes and exit before attempting external connections. This requires documentation and potentially a helper utility.

**Cross-service graph computation:** Building the relationship graph across 50+ repos requires a background job that runs after each push, not a synchronous request. The graph data must be cached and invalidated intelligently when individual repos update.

**SQL dialect handling:** The DB parsers must handle PostgreSQL, MySQL, and SQLite without separate parser implementations. A common AST representation with dialect-specific parsing passes is the right architecture.

### 6.5 Schema Hints Design

Schema hints are the mechanism for progressively enriching OpenAPI schema coverage beyond what runtime adapters can observe. They are implemented as standard framework middleware, not a separate SDK, and carry zero mandatory adoption.

#### Design Principles

- **No penalty for omission.** A route without schema hints is fully valid. It appears in the spec with `x-deskribe-unresolved: true` on request/response schema fields.
- **No new import chain.** Schema hints are part of the adapter package already installed. No additional dependency.
- **Struct-first, not annotation-first.** Types are passed as values or type parameters — not as string-annotated comments or separate YAML. The struct itself is the contract.
- **Visible in coverage report.** `deskribe generate` always prints schema coverage. Teams can see progress without being pressured.

#### Go Implementation (Gin / Chi)

```go
import "github.com/deskribe/gin"

type CreateOrderRequest struct {
    UserID  string  `json:"user_id" validate:"required"`
    Amount  float64 `json:"amount" validate:"required,gt=0"`
    Currency string `json:"currency" validate:"required,len=3"`
}

type OrderResponse struct {
    ID        string    `json:"id"`
    Status    string    `json:"status"`
    CreatedAt time.Time `json:"created_at"`
}

// Without hint — works, schema is unknown
r.GET("/orders/:id", getOrderHandler)

// With hint — full request/response schema in OpenAPI output
r.POST("/orders",
    deskribe.Schema(CreateOrderRequest{}, OrderResponse{}),
    createOrderHandler,
)
```

Deskribe reflects the struct at adapter registration time using Go's `reflect` package. Field names, types, JSON tags, and `validate` tags are all extracted. No runtime overhead on actual requests.

#### TypeScript Implementation (Express)

```ts
import { schema } from '@deskribe/express'

interface CreateOrderRequest {
  userId: string
  amount: number
  currency: string
}

interface OrderResponse {
  id: string
  status: string
  createdAt: string
}

// Without hint — works, schema is unknown
app.get('/orders/:id', getOrderHandler)

// With hint — full schema extracted from TypeScript interfaces
app.post('/orders',
  schema<CreateOrderRequest, OrderResponse>(),
  createOrderHandler,
)
```

The TypeScript adapter uses generic type parameters. At registration time, the adapter extracts the type structure using a companion Babel/TSC transform that runs during `deskribe generate` — not at runtime. This means zero performance overhead in production and accurate schema extraction even for complex nested types.

#### Schema Coverage Output

```bash
$ deskribe generate

✓ Parsed 34 routes (Express adapter)
✓ Parsed 12 tables (Prisma)

Schema coverage:
  ████████████░░░░  18/34 routes have full request/response schemas (53%)
  ░░░░░░░░░░░░░░░░  16/34 routes are unresolved

  To enrich a route: deskribe.schema(RequestType, ResponseType)
  Full guide: https://deskribe.io/docs/schema-hints
```

The coverage bar is informational, never blocking. A 0% schema coverage repo generates the same `deskribe.json` and runs the same drift detection as a 100% coverage repo. The metric exists to help teams track voluntary enrichment progress, not to gate functionality.

---

## 13. Success Metrics & KPIs

### 13.1 North Star Metric

> **Weekly Active Repos:** The number of unique repositories running `deskribe generate` or `deskribe diff` in a 7-day window. This metric captures real usage, not installs. A repo that runs Deskribe in CI every day counts once. Target: 500 weekly active repos by end of Phase 1.

### 13.2 KPI Dashboard

| Metric | Phase 1 Target | Phase 2 Target | Phase 3 Target |
|---|---|---|---|
| GitHub Stars | 1,000 | 5,000 | 15,000 |
| Weekly Active Repos | 500 | 2,000 | 8,000 |
| CLI installs (cumulative) | 8,000 | 35,000 | 90,000 |
| Cloud Free orgs | 50 | 640 | 2,800 |
| Cloud Team orgs (paying) | 0 | 77 | 336 |
| MRR | $0 | $4,100 | $21,400 |
| Median time-to-first-spec | < 20 min | < 15 min | < 10 min |
| Drift comment impressions/month | 500 | 5,000 | 25,000 |

### 13.3 Event Tracking Plan

| Event | Trigger | Why It Matters |
|---|---|---|
| `cli_installed` | First binary run | Top-of-funnel measurement |
| `init_completed` | `deskribe init` finishes | Indicates intent to adopt |
| `generate_success` | First successful spec generation | Activation event |
| `drift_detected` | CI detects spec delta | Proves core value |
| `serve_opened` | Local portal opened | Engagement signal |
| `push_completed` | First cloud push | Cloud conversion funnel start |
| `portal_shared` | Portal link copied | Virality signal |
| `team_invited` | Second user added to org | Team adoption confirmed |
| `plan_upgraded` | Free → Team upgrade | Revenue event |
| `pr_comment_viewed` | PR comment rendered (via pixel or redirect) | Virality reach measurement |

---

## 14. Risks & Mitigation

| Risk | Severity | Mitigation |
|---|---|---|
| Express parser trust cliff (missed dynamic routes) | High | Ship scan mode clearly documented as the solution. Explicitly scope "standard Express patterns" in README. Track % of routes captured via telemetry. |
| OSS cold start — no adoption without community | High | Seed with 5 real repos (owned or partner) using Deskribe in CI before public launch. Post technical deep-dive on HN and DEV.to on launch day. |
| Competitors copy the drift detection feature | Medium | Mintlify, Backstage, and Readme all require manual doc writing. Drift detection on auto-generated specs is not their roadmap. Speed and OSS moat are the defense. |
| Cross-service graph self-hosted by large cos | Medium | Price on-premise to reflect true infrastructure cost. Make the hosted graph fast and polished enough that self-hosting feels like a regression. |
| Go + TypeScript dual-stack maintenance burden | Medium | Phase 1 focuses exclusively on Gin/Chi (Go) and Express (TypeScript). No new language stacks until Phase 3. |
| SQL dialect parser failures | Medium | Prisma parser ships first (no SQL required). golang-migrate parser launches with PostgreSQL only, explicit MySQL/SQLite roadmap. |
| Slow Phase 2 cloud conversion | Low-Medium | If OSS adoption is strong but cloud conversion is weak, the cross-service graph preview is shown to all local users as a locked feature. Make the upgrade path frictionless. |
| OpenAPI partial spec frustrates users | Medium | Schema Hints (Option C) is the explicit mitigation. `x-deskribe-unresolved` on every incomplete field. Coverage report in `deskribe generate` output makes the gap visible and trackable. Clear docs: "route inventory is always complete, schemas are progressively enriched." |

---

## 15. Competitive Positioning

### 15.1 Global Landscape

| Competitor | Positioning | Key Weakness vs Deskribe |
|---|---|---|
| **Mintlify** | Beautiful docs-as-code for developer-facing products | Requires manual writing. No drift detection. No DB schema. No OSS CLI. |
| **Backstage (Spotify)** | Open-source developer portal framework | Requires 7+ FTEs and 12 months to implement. YAML-heavy. No auto-generation. |
| **Port.io** | Commercial IDP, SaaS catalog | $30–40/seat/month. No auto-generation from code. Focused on platform ops, not documentation. |
| **ReadMe** | Interactive API documentation portal | Manual OpenAPI upload. No DB schema. No drift detection. No Go ecosystem support. |
| **Redocly** | OpenAPI-heavy enterprise docs | Requires pre-authored OpenAPI spec. No generation from code. No DB schema. |
| **Scalar** | Clean OpenAPI UI (open-source) | Renderer only. No generation, no drift detection. Deskribe uses Scalar as its embedded API explorer — Scalar is a component of Deskribe, not a competitor. |
| **Swagger / OpenAPI tooling** | API spec standard + tooling | Requires manual annotations. golang-swagger is unmaintained. No DB documentation. |

### 15.2 The Positioning Gap

No competitor simultaneously offers: (1) zero-annotation auto-generation, (2) multi-language support (Go + TypeScript), (3) DB schema documentation alongside API documentation, (4) CI drift detection, and (5) a free OSS tier with a cloud upsell. This combination is Deskribe's defensible position.

### 15.3 Positioning Statement

> Deskribe is the documentation compiler for engineering teams who have stopped trusting their docs. Unlike tools that ask developers to write documentation, Deskribe reads the code that already exists — adapters for Express, Gin, and Chi capture routes at runtime; parsers for Prisma, golang-migrate, and sqlc read schema files directly — and produces a versioned, drift-detecting spec that lives in the repo and fails the PR when it falls out of sync. For teams managing 10 or more services, the Deskribe Cloud portal turns individual service specs into a living architecture map of the entire platform.

---

## 16. Go-to-Market Strategy

| Phase | Period | Strategy |
|---|---|---|
| **Pre-launch seeding** | Weeks -4 to 0 | Build in public on Twitter/X and LinkedIn. Post weekly development updates. Seed 3–5 real repos (partner orgs or open-source projects) using Deskribe in CI. Collect testimonials. |
| **OSS launch** | Week 1 | HN "Show HN" post with technical deep-dive. DEV.to and Medium article: "How we killed documentation drift in our Go + TypeScript monorepo." GitHub README with GIF demo of `deskribe init` + PR drift comment. |
| **Community growth** | Weeks 2–12 | Respond to every GitHub issue within 24 hours. Publish weekly "what we shipped" changelog. Target Go and TypeScript community newsletters (Golang Weekly, JavaScript Weekly). |
| **Cloud beta** | Weeks 13–16 | Invite top 50 OSS users to cloud beta. White-glove onboarding. Cross-service graph as the anchor feature demo. |
| **Cloud public launch** | Week 17 | ProductHunt launch. Paid tier goes live. Partner with 2–3 developer tooling newsletters for sponsored content (must be honest about sponsorship). |
| **Enterprise motion** | Weeks 25+ | Outbound to fintech and healthtech engineering leaders. On-premise as the lead offer. Case study with one referenceable enterprise customer before outbound begins. |

---

## 17. Open Questions & Decisions

| Decision | Options | Deadline | Owner |
|---|---|---|---|
| Telemetry opt-in vs opt-out | Opt-in (privacy-first, less data) vs opt-out (more data, some community pushback) | Before Phase 1 launch | Founder |
| Cloud infrastructure provider | Fly.io (low ops) vs Railway vs AWS from day 1 | Week 10 | Engineering |
| Monorepo support in Phase 1 | Partial (multiple config sections) vs full (separate spec per service) vs defer to Phase 2 | Week 4 | Product |
| License choice | MIT (max adoption) vs Apache 2.0 (patent protection) vs BSL (delayed open-source, HashiCorp model) | Before launch | Legal/Founder |
| `deskribe.json` committed to repo or gitignored | Committed (enables drift detection, visible to team) vs gitignored (cleaner repos, cloud-only drift) | Week 2 | Product |
| Schema Hints — Go reflect vs codegen | Use `reflect` at adapter registration time (simpler, runtime) vs codegen at `deskribe generate` time (zero runtime overhead, requires build step) | Week 6 | Engineering |
| Schema Hints — TypeScript transform timing | Babel plugin at build time vs TSC compiler API at `deskribe generate` time vs ts-morph AST analysis | Week 6 | Engineering |

---

## 18. Glossary

| Term | Definition |
|---|---|
| **deskribe.json** | The merged documentation spec file generated by `deskribe generate`. Committed to the repository root. The source of truth for drift detection. |
| **Drift** | A divergence between the last committed `deskribe.json` and the spec generated from the current codebase state. |
| **Router adapter** | A thin runtime wrapper around a router framework (Express, Gin, Chi) that captures route registrations and outputs a partial OpenAPI 3.x spec. |
| **DB parser** | A static file analyzer that reads schema definition files (Prisma, SQL migrations, sqlc.yaml) and outputs the Deskribe DB schema spec. |
| **Schema Hints** | An optional, zero-requirement middleware pattern (`deskribe.Schema(Req{}, Res{})` in Go, `deskribe.schema<Req, Res>()` in TypeScript) that enriches a specific route's OpenAPI output with full request/response schemas. Never required. Never blocks adoption. Purely additive. |
| **Schema coverage** | The percentage of routes in a service that have full request/response schemas via Schema Hints. Reported by `deskribe generate`. Informational only — does not gate functionality or drift detection. |
| **x-deskribe-unresolved** | An OpenAPI extension field applied to schema objects that Deskribe cannot determine from runtime adapter data alone. Resolved by adding a Schema Hint to the corresponding route. |
| **Cross-service graph** | A visual representation of the relationships between multiple services — shared database tables, API dependencies, service boundaries. A cloud-tier exclusive feature. |
| **Scan mode** | A special startup mode for applications using Deskribe router adapters, triggered by `DESKRIBE_SCAN=true`. Boots the app, captures route registrations, then exits before connecting to external dependencies. |
| **Confidence score** | A value (0.0–1.0) attached to inferred database relations. Explicit foreign keys score 1.0. Naming convention inferences score 0.7–0.9. |
| **ADR** | Architecture Decision Record. A short document capturing the context, decision, and consequences of a significant architectural choice. In Deskribe, ADRs are git-commit-linked. |
| **IDP** | Internal Developer Portal. A centralized platform providing developers with self-service access to services, APIs, and tooling. Backstage and Port.io are examples. Deskribe's cloud tier evolves toward this category. |

---

*Deskribe PRD v1.1 · Confidential · 2026*
