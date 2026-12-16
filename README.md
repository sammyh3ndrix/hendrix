# Hendrix

Test a business idea before you spend money on it. Describe any idea, for any business, in any country, or a feature inside your company. Hendrix:

- interviews you by chat or voice
- builds a live financial model with ranges, not guesses
- checks it against real public data
- researches competitors and funding
- exports a plan and a starter site
- updates the plan as real test results come in

The full design is in [`docs/solution-notes.md`](docs/solution-notes.md); the diagrams are in [`docs/diagrams.html`](docs/diagrams.html).

## Layout

| Folder | What | Language |
|---|---|---|
| `web/` | Everything the user sees | Next.js, TypeScript |
| `api/` | REST + streaming API, Claude agent loop, simulation engine | Go |
| `ml/` | Data pipeline, model training, ML service (FastAPI + ONNX Runtime) | Python |
| `analysis/` | Priors, survival curves, methodology report (offline) | R |
| `supabase/` | Migrations, RLS policy tests (pgTAP), seed | SQL |
| `infra/` | AWS: VPC, EC2, ECR, S3, SES, IAM, DNS, budgets | Terraform |
| `deploy/` | What runs on the server: Docker Compose, Caddy, deploy script | |
| `docs/` | Solution notes, diagrams, decision records | |

## Run it locally

Needs: Node 24, Go 1.27, Python 3.13, Docker, [Task](https://taskfile.dev).

```sh
cp .env.example .env
task setup       # install dependencies
task db:start    # local Supabase (Postgres + Auth) with migrations applied
task dev         # API on :8080, web on :3000, ML service on :8000
task test        # every test suite, including the RLS policy tests
```

Set `SUPABASE_ANON_KEY` in `.env` to the key `npx supabase status -o env` prints.

Without `ANTHROPIC_API_KEY`, the app runs in **demo mode**: the engine, saving and streaming are real, but the numbers are samples and no AI reads the idea. Put a key in `.env` and restart the API to connect Claude.

No Go installed? `docker compose up --build api` runs the API in a container.

## Quality and security gates (every push and pull request)

- **Tests:** Go tests (with the race detector), TypeScript type checks and lint, Python tests and lint, pgTAP tests proving one user can't touch another's data, the Supabase database linter, and `terraform validate`.
- **Security scans:** gitleaks, CodeQL, gosec, govulncheck, pip-audit, npm audit, and Trivy (container images and infrastructure config).
- **Actions:** every third-party action is pinned to a commit SHA, and Dependabot keeps them current.

## Deploys

On AWS (see [`infra/README.md`](infra/README.md)). Merging to `main` deploys to staging after CI passes. Production deploys by hand, from the same images staging ran.
