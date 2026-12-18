# Contributing

Thank you for your interest in contributing to our project!

## How to Contribute

1. Fork the repository
2. Create a new branch for your changes
3. Make your changes
4. Sign your commits with DCO:
   ```sh
   git commit -s -m "Your commit message"
   ```
5. Push to your fork and submit a pull request

## Developer Certificate of Origin

We use the Developer Certificate of Origin (DCO) in lieu of a
Contributor License Agreement (CLA) for all contributions to this
project. DCO is a legally binding statement that asserts that you are
the creator of your contribution and that you wish to allow us to use
it in this project.

When you contribute to this repository with a pull request, you need
to sign-off that you agree to the DCO. You do this by adding a
`Signed-off-by` line to your commit messages containing your name and
email:

```
git commit -s -m "Your commit message"
```

This will automatically add a sign-off message to your
commit. Alternatively, you can manually add:

```sh
Signed-off-by: John Doe <john.doe@example.org>
```

## Code Guidelines

- Keep code clean and simple
- Follow existing code style
- Update documentation if needed

## Development Setup

### Prerequisites

- Go 1.28rc1+
- Node.js 24.15+
- npm 12.0.2+
- Docker

### Installation Steps

1. Clone the repository:

   ```bash
   git clone https://github.com/getprobo/probo.git
   cd probo
   ```

2. Install Go dependencies:

   ```bash
   go mod download
   ```

3. Install JavaScript dependencies:

   ```bash
   npm ci
   ```

4. Build the project:

   ```bash
   make generate WITH_APPS=1
   make build
   ```

5. Start docker containers:

   ```bash
   make stack-up
   ```

6. Generate the local dev config (writes `cfg/dev.yaml`):

   ```bash
   # Optional: override any dev default (secrets, OAuth clients, LLM keys).
   # cp .env.example .env && $EDITOR .env

   make dev-config
   ```

   The target stashes two dev-only RSA signing keys so tokens survive probod restarts: `cfg/.dev-oauth2-signing-key.pem` for the OAuth2 authorization server and `cfg/.dev-identity-federation-signing-key.pem` for the identity federation issuer, which signs with its own key so rotating the OAuth2 key cannot break cloud access. It also sources `.env` if present so you can override defaults without editing the Makefile. `cfg/dev.yaml`, `.env`, and both signing keys are all gitignored. Re-run the target to regenerate.

7. Start the development servers:

   ```bash
   # In one terminal - start the API server
   bin/probod -cfg-file cfg/dev.yaml

   # In another terminal - start the frontend
   npm -w @probo/console run dev
   ```

The application should now be running at `http://localhost:5173`

For detailed information about all Docker services in the development stack, see [`compose.yaml`](compose.yaml).

## Local tracing

Tracing is off in the config `make dev-config` writes, and `make stack-up` does not start Tempo. Turn both on:

```bash
# In .env
PROBOD_TRACING_ENABLED=true
PROBOD_TRACING_ADDR=localhost:4318

make dev-config
COMPOSE_PROFILES=tracing make stack-up
```

`make dev-config` rewrites `cfg/dev.yaml` with `unit.tracing.enabled: true` and exports to Tempo on `localhost:4318`. Restart `bin/probod` so it loads that file. The `tracing` Compose profile is what starts Tempo. Grafana keeps Prometheus as its default datasource and lists Tempo for when that profile is running. To turn it off, set `PROBOD_TRACING_ENABLED=false`, run `make dev-config`, restart `bin/probod`, and stop Tempo with `COMPOSE_PROFILES=tracing docker compose stop tempo`. An empty tracing address does not turn tracing off.

## Need Help?

Create an issue if you:

- Found a bug
- Have a feature request
- Need help with something

Thank you for contributing!
