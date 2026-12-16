# Infrastructure (AWS, Terraform)

One Graviton EC2 instance runs both stacks (staging and production) in Docker Compose behind Caddy. The rest of the stack:

- images in ECR
- files in S3
- email through SES
- secrets in SSM Parameter Store
- logs in CloudWatch
- DNS in Route 53
- a monthly budget with email alerts

The reasoning is in section 24.14 of [`../docs/solution-notes.md`](../docs/solution-notes.md). About $20 a month after the new-account credits run out.

## One-time setup (owner)

1. **Create the AWS account.** Choose the **Paid plan**, or upgrade from the Free plan before six months pass: when the Free plan ends, the account closes. New accounts get $100–200 in credits either way.
2. **Secure the root user.** Turn on MFA for root. Then create your everyday admin login in **IAM Identity Center** and stop using root.
3. **Install the AWS CLI** and sign in:
   ```powershell
   winget install Amazon.AWSCLI
   ```
   ```powershell
   aws configure sso
   ```
4. **Create the infrastructure:**
   ```powershell
   cd infra; copy terraform.tfvars.example terraform.tfvars   # put your email in it
   ```
   ```powershell
   terraform init; terraform plan
   ```
   Read the plan, then run `terraform apply`.
5. **Move the Terraform state to S3** (optional, recommended): create a bucket, add a `backend "s3"` block with `use_lockfile = true` in `versions.tf`, then run `terraform init -migrate-state`.
6. **Add the secrets** to Parameter Store as SecureString. They live under `/hendrix/staging/` and `/hendrix/production/`, and each name is an environment variable name from `.env.example` (for example `/hendrix/production/ANTHROPIC_API_KEY`). Add the domain once, under `/hendrix/shared/DOMAIN`.
7. **Set up GitHub.** Create two environments, `staging` and `production`. Add required reviewers to `production` (you). Give both of them these variables:
   - `AWS_REGION`
   - `AWS_DEPLOY_ROLE_ARN` (from `terraform output deploy_role_arn`)
   - `INSTANCE_ID` (from `terraform output instance_id`)

   Then set the repository variable `DEPLOY_ENABLED` to `true`. Deploys are skipped until you do.
8. **Connect the domain (once you have one).** Set `domain_name` in `terraform.tfvars` and apply again. Point the registrar at `terraform output name_servers`. Then request SES production access, because SES starts in a sandbox that can only email verified addresses.

## Fix before the first `terraform apply`

Staging and production share one server and one IAM role, so they aren't isolated from each other yet:

- **Deploy role:** the staging GitHub environment can run any command on the server, including against production. Split it into one role per environment, limited to a custom SSM document that only runs `deploy.sh`. Restrict both GitHub environments to the `main` branch.
- **Server role:** containers can reach the instance's role (`http_put_response_hop_limit = 2`), so a compromised staging container could read production secrets. Set the hop limit to 1 and give each stack its own narrowly scoped credentials, or put staging on its own instance.

## Getting a shell on the server

There's no SSH. Use Session Manager:

```powershell
aws ssm start-session --target <instance-id>
```

## When it outgrows one box

The same images move to ECS Fargate behind a load balancer without code changes. Do it when traffic needs more than one server, or when downtime during deploys starts to matter.
