# Security Policy

Probo welcomes reports from security researchers and the public. This
document is our vulnerability disclosure program. It explains how to
report a vulnerability, what we accept, how we handle reports, and
when we may pay a reward.

## How to report

Email [security@probo.com](mailto:security@probo.com). You may also
submit a private report through
[GitHub Security Advisories](https://github.com/getprobo/probo/security/advisories/new).

Report vulnerabilities only through those channels. Public GitHub
issues, pull requests, Discord, and social media are the wrong place
for a security report.

Please include:

- A description of the issue and its security impact
- The affected component, and the version or commit you tested
- Steps to reproduce on a local or self-hosted instance
- A proof of concept, if you have one

AI-assisted reports are welcome when you have verified the finding
yourself.

We will acknowledge your report within 48 hours.

## Scope

### In scope

- Source code in this repository
- Official artifacts published from this repository: `probod`, `prb`, Probo Agent, `proboctl`, `probod-bootstrap`, the Helm chart, Terraform and CloudFormation modules, and the npm packages `@probo/cookie-banner`, `@probo/cookie-banner-tcf`, `@probo/n8n-nodes-probo`, and `@probo/skills`
- A local or self-hosted Probo instance that you operate
- Secrets belonging to Probo that appear in this public repository. Report them, and do not use them

### Out of scope

- Probo Cloud, including `us.probo.com` and `eu.probo.com`
- `www.probo.com`, `compliance.probo.com`, and other Probo-operated production hosts
- Customer-hosted Probo instances that you do not operate
- Third-party products and dependencies, unless the issue is in how Probo uses them and you can reproduce it locally
- Denial of service, volumetric testing, social engineering, phishing, physical attacks, and spam
- Automated scanning of Probo production systems
- Findings that require a compromised device, stolen credentials, or a malicious insider, with no additional flaw in Probo

Test only systems you own. Reproduce findings on a local or
self-hosted instance.

## What we accept

We accept reports that show a real security impact, including:

- Broken authentication or authorization
- Access to another organization's data
- Injection, including SQL injection and command injection
- Cross-site scripting with a demonstrated impact
- Server-side request forgery
- Remote code execution
- Cryptographic failures
- Session or token handling flaws
- Exposure of secrets or credentials
- Other issues that let an attacker read, change, or destroy data they should not reach

## What we generally do not accept

We generally close the following without a reward. Send them only if
you can show a concrete exploit:

- Missing security headers or cookie flags with no working exploit
- Software version disclosure
- Clickjacking on pages with no sensitive action
- Self-XSS
- Logout CSRF
- Missing rate limits with no proven impact
- Scanner output with no reproduction
- Best-practice recommendations with no security impact
- Issues already fixed on `main` or published as a GitHub advisory

## Rules of engagement

- Act in good faith
- Test only in-scope systems that you own
- Access only the minimum data needed to demonstrate the issue
- If you encounter personal data, credentials, or customer content, stop testing, do not copy or keep that data, and report immediately
- Do not disrupt availability or degrade the service for others
- Do not publicly disclose the issue until we agree, or until the coordinated disclosure window below has passed
- Do not demand payment as a condition of reporting

## Our commitments

When you follow this policy, you can expect us to:

- Acknowledge your report within 48 hours
- Tell you whether we accepted the report after triage
- Keep you informed while we investigate and fix the issue
- Credit you in the GitHub advisory and in [SECURITY_NOTES.md](SECURITY_NOTES.md), unless you ask to remain anonymous
- Request a CVE when the issue warrants one
- Offer safe harbor as described below

## Supported versions

Only the latest release of the affected artifact receives security
updates. Each published artifact has its own version; see
[CHANGELOG.md](CHANGELOG.md) for the per-track changelogs. Probo
Cloud is patched by Probo. If you self-host Probo, upgrade to the
latest release of the affected artifact to receive fixes.

## Coordinated disclosure

Please give us time to fix the issue before you share details
publicly. We ask you to wait until we release a fix, or until 90
days after we receive the report, whichever comes first, unless
we agree on a different timeline.

## Safe harbor

When you conduct security research in a good-faith effort to follow
this policy, we consider that research:

- Authorized with respect to applicable anti-hacking laws. We will not initiate or support legal action against you for accidental, good-faith violations of this policy
- Authorized with respect to applicable anti-circumvention laws. We will not bring a claim against you for circumventing technology controls in order to conduct this research
- Exempt from restrictions in our Terms of Service that would interfere with this research. We waive those restrictions on a limited basis
- Conducted in good faith, and helpful to the security of Probo and its users

You must still comply with applicable law. If a third party initiates
legal action against you for research conducted in accordance with
this policy, we will take steps to make known that your actions were
authorized.

If you are unsure whether planned testing is covered, email
[security@probo.com](mailto:security@probo.com) before you start.

## Rewards

This is a vulnerability disclosure program with discretionary
rewards. Payment is never guaranteed.

We may pay a reward when all of the following are true:

- The report is in scope, original, and not a duplicate
- You followed this policy, including testing only on a local or self-hosted instance
- The report includes a working reproduction and a clear impact
- We confirm the vulnerability, and it was not already known to us or publicly disclosed
- You are not a Probo employee or contractor, and you did not find the issue while under a paid engagement with Probo
- You can receive payment under applicable law. We may ask for identity and tax information before paying

If we pay, the amount is decided after triage based on severity,
exploitability, and the quality of the report. Low-severity findings
and reports that fall outside this policy may receive credit only.

A reward is a thank-you for eligible research. It is not a contract,
invoice, or obligation.

## Contact

Questions about this policy: [security@probo.com](mailto:security@probo.com)

Last updated: 2026-12-29
