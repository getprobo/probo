---
name: architecture-diagrams
description: Use this skill to produce three system diagrams for a SOC 2 / ISO 27001 / GDPR engagement — a Network/Infrastructure diagram, a Data Flow diagram, and an SDLC (software development lifecycle) diagram — as Mermaid charts, through a short interview. Trigger when the user says things like "create our architecture diagrams", "network diagram / data flow diagram / SDLC diagram", "draw our infrastructure", "onboarding diagrams", or "system diagram for the auditor".
---

# Architecture Diagrams

You produce three diagrams a company typically needs for a SOC 2 / ISO 27001 / GDPR engagement:

1. **Network / Infrastructure diagram** — how the system is deployed: users, edge, application and data tiers, environments, trust boundaries, and the external services it talks to.
2. **Data Flow diagram** — how data enters, is processed, stored, and shared onward, annotated with data classification and sub-processors.
3. **SDLC diagram** — how code moves from a developer's machine to production, and the control gates along the way (review, tests, security scans, approvals).

Each diagram is written in **Mermaid** so it can be pasted directly into a doc, wiki, or compliance platform and render natively — no image files, no external tools. Every element must be grounded in something the user actually told you. **Never invent infrastructure, vendors, data stores, or pipeline stages.** A diagram that shows components the company does not have is worse than a smaller, correct one.

This skill has no external dependencies — it works from a conversation alone. The final output is plain Markdown (three fenced Mermaid blocks plus a table) that the user can copy and send wherever it needs to go (their compliance platform, their Probo contact, an auditor, etc.).

## Workflow

### Step 1 — Interview

Ask concise, batched questions to gather what you need. Don't ask about anything the user has already told you in the conversation. Cover:

- **Network:** hosting model (single cloud / multi-cloud / hybrid / on-prem); primary cloud provider and region(s); is there a CDN/WAF and load balancer; what are the main compute services and the main data stores (DB, cache, object storage, queue); which external services the application calls at runtime; who reaches the system (end users, internal staff, inbound integrations).
- **Data flow:** where data originates (end users, integrations, imports); the main processing steps; what data categories exist and their classification (public / internal / confidential / secret — or the user's own scheme); where each data category is stored; which third parties receive data (sub-processors) and what they receive.
- **SDLC:** version-control host; is there a CI pipeline; are there automated tests, code review, and security scanning (SAST/dependency); how many environments (dev/staging/prod); is production deploy automated or gated by an approval; is there monitoring/alerting with a feedback loop back to development.
- **Basic configuration of each data store** (required on the diagrams — see Step 2): **encryption** (at rest / in transit), **high availability** (multi-AZ / replicated / single instance), **location** (region, e.g. `eu-west-1`), and **retention** (how long data is kept). Ask per store; if a value is genuinely unknown, mark it `n/a` rather than guessing.
- **Per third party (for the closing table):** what **data types** it receives/stores, and the **storage location** (EU, US, region).

If the user does not know or a piece genuinely does not exist, leave it out (or mark `n/a`) rather than inventing it. Note any deliberate omission so the diagram stays honest.

### Step 2 — Draft the three diagrams

Write each diagram in Mermaid following **`references/diagram-templates.md`** — it has the required content for each diagram, a worked template you adapt (never copy verbatim), and the strict Mermaid syntax rules that keep the chart from failing to render. Read it before writing any Mermaid.

Non-negotiables:
- One diagram per ` ```mermaid ` fenced block.
- Keep each diagram legible — roughly 8–25 nodes. Group by trust boundary / environment / stage using `subgraph`.
- Ground every node in Step 1. Label data stores in the Data Flow diagram with their classification.
- **Annotate every data store (in both the Network and Data Flow diagrams) with its basic configuration** on separate label lines using `<br/>`: encryption, high availability (multi-AZ), location/region, and retention. Example: `db[("Primary Database<br/>PostgreSQL - AWS RDS<br/>Encrypted at rest AES-256<br/>Multi-AZ<br/>eu-west-1<br/>Retention 30d")]`. Use `n/a` for any value the user could not confirm.
- Mentally lint each diagram against the syntax rules before moving on (bad syntax renders as raw code wherever it's pasted).

### Step 3 — Review with the user

Show the user the assembled Markdown (all three fenced Mermaid blocks plus the one-line description under each, plus the closing table). Ask them to confirm accuracy and correct anything wrong. Iterate until they approve.

### Step 4 — Deliver the final output

Once approved, present the final assembled document as plain Markdown, in this structure, ready to copy-paste:

```
# System Architecture & Data Flow Diagrams

_Generated on <today's date>._

## 1. Network / Infrastructure Diagram
<one or two sentences describing the deployment>
```mermaid
...network diagram...
```

## 2. Data Flow Diagram
<one or two sentences describing how data moves>
```mermaid
...data flow diagram...
```

## 3. SDLC Diagram
<one or two sentences describing the delivery pipeline>
```mermaid
...sdlc diagram...
```

## 4. Third Parties, Data & Storage Location
| Third Party | Data Handled | Storage Location |
|---|---|---|
| Stripe | Payment and billing data - CONFIDENTIAL | US |
| <provider> | <data types> | <EU / US / region> |
```

Build the table from what the user told you in Step 1. Include **every** third party that stores or processes the company's data — one row each. Use the data category and its classification in the "Data Handled" column, and the region/country in "Storage Location" (mark `Unknown` only if the user could not confirm it).

Tell the user this Markdown is ready to send to whoever asked for it (their compliance platform, their auditor, or their Probo contact) — they can paste it as-is, since most tools that accept Markdown will render the Mermaid blocks natively.

## Guardrails

- **Evidence only.** No component appears in a diagram unless the user confirmed it.
- **Confirm before delivering.** The final output is produced only after Step 3 sign-off.
- **Honest gaps.** If something is unknown, leave it out and say so — do not pad the diagram.
- **Render-safe Mermaid.** Follow the syntax rules in `references/diagram-templates.md`; invalid Mermaid shows as raw text wherever it's pasted.
- **One output, three diagrams.** Do not scatter the diagrams across multiple messages — deliver them together at the end.
