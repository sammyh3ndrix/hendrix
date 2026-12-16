# 0001: Host on AWS (one EC2 instance), keep Supabase

**Date:** 2026-12-08. **Status:** accepted.

**Context:** The earlier plan used four hosting providers: Vercel (web), Fly.io (Go and ML), Cloudflare R2 (files) and Resend (email). The owner wanted fewer providers and a reason to learn AWS. The budget is $50 a month, and that includes AI usage.

**Decision:** Use one Graviton EC2 instance running Docker Compose (Caddy, Next.js, Go, ML service) for both staging and production. Alongside it:
- ECR for images
- S3 for files
- SES for email
- SSM Parameter Store for secrets
- CloudWatch for logs
- Route 53 for DNS
- AWS Budgets for spend alerts
- Terraform for all of it

GitHub Actions deploys through OIDC and SSM Run Command, so there are no stored AWS keys and no SSH. Supabase stays for Postgres, Auth and RLS.

**Rejected:**
- **App Runner:** closed to new customers since 2026-04-30, and has no WebSockets.
- **Amplify Hosting:** documented server-side rendering support stops at Next.js 15.
- **ECS Fargate with a load balancer:** the load balancer alone is about $16 a month.
- **Lambda:** a poor fit for long-lived SSE, WebSockets and in-memory models.
- **RDS or Cognito in place of Supabase:** more cost, and weeks of rebuilding auth.

**Consequences:**
- About $20 a month for hosting, which leaves about $30 for Claude, search and voice.
- Deploys cause a few seconds of restart, and there is one server to patch.
- Per-pull-request preview sites are gone. CI runs the full stack and the end-to-end tests instead.
- Moving to ECS later needs no code changes.
