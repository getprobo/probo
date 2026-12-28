# Product

<!-- impeccable:product-schema 1 -->

## Platform

web

## Users

Probo is used by four audiences:

- Security teams, keeping their organization's compliance program current.
- Compliance leads, keeping that same program current.
- External and internal auditors, reviewing the program.
- Probo operators, helping a customer get their compliance right.

## Product Purpose

Probo is a governance, risk, and compliance platform. A security or compliance team uses it to run the program, an auditor uses it to review the program, and a Probo operator uses it to do that work with a customer. The program covers risk, controls, vendors, privacy, access reviews, audits, and documents, as published in `README.md`. Success is a compliance program that is current and stands up to review.

## Positioning

The same GRC model is operable from the web console, the `prb` CLI, MCP, and GraphQL, so an agent can do the work a person does.

## Operating Context

Day-to-day work happens in the web console. The same entities are available through the `prb` CLI, MCP, and GraphQL. An n8n community node is also published. The repository ships three web applications: the console (`apps/console`), the employee portal (`apps/employee-portal`), and the compliance portal (`apps/compliance-portal`).

The product is self-hostable. Probo operators also use it while helping a customer.

## Capabilities and Constraints

Published capabilities in `README.md`: risk management, controls and frameworks, vendor and third-party risk, data privacy, access reviews, audit programs, evidence and measures, document management with approval and electronic signatures, a public compliance page, and cookie and consent.

Documented commitments in the repository: MIT license, self-hosting, policy-based access control, immutable audit logs, electronic document sign-off, and evidence chains.

No product-specific accessibility standard is established.

Open: which of the four audiences a given screen is for. Name the audience when designing a surface.

## Brand Commitments

The product name is Probo. It is published as open source under the MIT license.

## Evidence on Hand

- Product description: `README.md`
- Documentation: https://www.probo.com/docs

No testimonials, customer names, case studies, benchmarks, or pricing were supplied. Future work must not fabricate them.

## Product Principles

- One GRC model. The console, the CLI, MCP, and GraphQL are ways into the same entities, so a person or an agent can do the work.
- Serve the team that runs the program, the auditor who reviews it, and the operator who helps a customer get there.
- The record has to stand up to review. Access control, an audit log, electronic sign-off, and evidence stay part of the work.
- Operators work inside a customer's program. A screen has to make sense for someone helping another organization.
- Console design critique is not based on mobile UI/UX.
