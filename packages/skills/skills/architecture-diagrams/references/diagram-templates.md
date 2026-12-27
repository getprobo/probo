# Diagram Templates & Mermaid Rules

Read this before writing any Mermaid. It defines (A) what each of the three diagrams must contain, (B) a worked template you adapt to the company, and (C) the syntax rules that keep the chart rendering wherever it's pasted. Templates are starting points — delete what does not apply, add what does, and never ship a node the company did not confirm.

---

## A. Mermaid syntax rules (read first — invalid Mermaid renders as raw text)

If the chart has a syntax error, the reader sees the raw code instead of a diagram. Follow these rules and mentally lint before writing:

1. **Start with the diagram type.** Use `flowchart TD` (top-down) or `flowchart LR` (left-right) as the first line.
2. **One diagram per fenced block.** Never put two `flowchart` declarations in the same block.
3. **Node IDs are code, labels are text.** IDs must be letters/digits/underscores and start with a letter (`db1`, `apiGateway`). Put all human-readable text inside a **quoted** label: `apiGateway["API Gateway"]`. IDs must not contain spaces or punctuation.
4. **Never use `end` as a node ID** (lowercase `end` closes a subgraph and breaks parsing). Rename to `End_`, `finish`, etc.
5. **Keep label characters safe.** Inside quoted labels avoid `(` `)` `{` `}` `[` `]` `"` `;` `#` and back-ticks — they can break the parser even when quoted. Replace parentheses with a dash or comma. For a line break use `<br/>`. Example: `pay["Payment Processor - Stripe"]`, not `pay["Payment (Stripe)"]`.
6. **Shapes:** `id["Rectangle"]` for services/processes, `id[("Cylinder")]` for data stores/databases, `id{"Diamond"}` for a decision/gate, `id(["Stadium"])` for external actors/users.
7. **Edges:** `a --> b` (solid), `a -- "label" --> b` (labeled), `a -. "label" .-> b` (dotted, for feedback/monitoring). Keep edge labels short and free of the characters in rule 5.
8. **Subgroups:** `subgraph grpId["Group Title"]` … `end`. Group by trust boundary, environment, or lifecycle stage. Subgraphs may nest (e.g. a `Data Tier` inside a `Cloud VPC`).
9. **Size:** aim for 8–25 nodes. If it grows beyond that, collapse detail into grouped nodes rather than drawing every microservice.
10. **No trailing semicolons needed**, and do not wrap the whole thing in extra quotes.
11. **Annotate config with `<br/>` lines.** Every data store must carry its basic configuration on separate lines inside its label: encryption, high availability (multi-AZ), location/region, retention. Example: `db[("Primary DB<br/>Encrypted AES-256<br/>Multi-AZ<br/>eu-west-1<br/>Retention 30d")]`. Keep each line short and free of the characters in rule 5. Use `n/a` when a value is unknown.

---

## B. Network / Infrastructure diagram

**Must show:** who reaches the system (end users, internal staff, inbound integrations); the edge (CDN/WAF, load balancer) if any; the application tier; the data tier (databases, cache, object storage, queues); the environment/trust boundary they sit in (cloud VPC + provider + region, or on-prem); and the external services the app calls at runtime. Group tiers with subgraphs. **Each data store carries its config (encryption, multi-AZ, location, retention) on `<br/>` lines.** Omit any layer the company does not have (e.g. no CDN → drop it).

**Template — adapt, don't copy:**

```mermaid
flowchart LR
    user(["End Users"])
    staff(["Internal Staff"])

    subgraph edge["Edge - Public"]
        cdn["CDN / WAF"]
        lb["Load Balancer"]
    end

    subgraph cloud["Cloud VPC - AWS eu-west-1"]
        subgraph appTier["Application Tier"]
            web["Web Frontend"]
            api["API Service"]
        end
        subgraph dataTier["Data Tier"]
            db[("Primary Database<br/>PostgreSQL - RDS<br/>Encrypted AES-256<br/>Multi-AZ<br/>eu-west-1<br/>Retention 30d")]
            cache[("Cache - Redis<br/>Encrypted in transit<br/>Single-AZ<br/>eu-west-1<br/>Retention 24h")]
            files[("Object Storage - S3<br/>Encrypted SSE-S3<br/>Cross-AZ<br/>eu-west-1<br/>Retention 1y")]
        end
    end

    subgraph ext["Third-Party Services"]
        idp["Identity Provider"]
        pay["Payment Processor - Stripe"]
        mail["Email Provider"]
    end

    user --> cdn --> lb --> web
    web --> api
    api --> db
    api --> cache
    api --> files
    api --> idp
    api --> pay
    api --> mail
    staff --> web
```

---

## C. Data Flow diagram

**Must show:** where data originates (data subjects/users, inbound integrations, imports); collection point; processing steps; storage, with **each store labeled by its classification** (public / internal / confidential / secret) and data category; and onward transfers to sub-processors.

**Template — adapt, don't copy:**

```mermaid
flowchart TD
    subgraph sources["Data Sources"]
        subject(["Data Subjects / Users"])
        integ(["Inbound Integrations"])
    end

    subgraph collect["Collection"]
        intake["App / API Intake"]
    end

    subgraph process["Processing"]
        appLogic["Application Logic"]
        analytics["Analytics / Reporting"]
    end

    subgraph store["Storage"]
        pii[("Customer PII - CONFIDENTIAL<br/>Encrypted AES-256<br/>Multi-AZ<br/>eu-west-1<br/>Retention 30d")]
        usage[("Usage Data - INTERNAL<br/>Encrypted at rest<br/>Multi-AZ<br/>eu-west-1<br/>Retention 1y")]
        logs[("System Logs - INTERNAL<br/>Encrypted at rest<br/>Single-AZ<br/>eu-west-1<br/>Retention 90d")]
    end

    subgraph onward["Onward Transfers - Sub-processors"]
        payproc["Payment Processor"]
        mailproc["Email Provider"]
    end

    subject --> intake
    integ --> intake
    intake --> appLogic
    appLogic --> pii
    appLogic --> usage
    appLogic --> analytics
    analytics --> logs
    appLogic -- "billing data" --> payproc
    appLogic -- "notifications" --> mailproc
```

---

## D. SDLC diagram

**Must show:** the path from developer to production and the control gates: version control, pull request / peer review, CI pipeline, automated tests, security scanning (SAST / dependency), build/artifact, environments (staging → production), and the release approval gate. Show the monitoring/feedback loop back to development. Include only stages the company confirmed — if there is no staging environment or no security scan, drop it.

**Template — adapt, don't copy:**

```mermaid
flowchart LR
    dev(["Developer"])
    repo["Version Control - GitHub"]
    pr["Pull Request + Peer Review"]
    ci["CI Pipeline"]
    scan["SAST + Dependency Scan"]
    tests["Automated Tests"]
    build["Build Artifact"]
    stage["Staging Environment"]
    gate{"Release Approval"}
    prod["Production"]
    mon["Monitoring / Alerting"]

    dev --> repo --> pr --> ci
    ci --> scan --> tests --> build --> stage --> gate
    gate -- "approved" --> prod
    prod --> mon
    mon -. "feedback" .-> dev
```

---

## E. Third-party data & storage-location table (closes the document)

**Must show:** every third party that stores or processes the company's data, the data types it handles (with classification), and where that data is stored (EU / US / region). One row per provider. Use `Unknown` for a location the user could not confirm — never guess a region.

**Template — adapt, don't copy:**

```
| Third Party | Data Handled | Storage Location |
|---|---|---|
| Stripe | Payment and billing data - CONFIDENTIAL | US |
| SendGrid | Email addresses, message content - INTERNAL | US |
| AWS (primary hosting) | All customer data - CONFIDENTIAL | EU - eu-west-1 |
| Auth0 | Authentication identifiers - CONFIDENTIAL | EU |
```

Keep it a plain Markdown table (not a Mermaid block) so it renders as a table wherever it's pasted.
