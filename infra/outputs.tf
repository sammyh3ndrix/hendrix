output "instance_id" {
  value = aws_instance.app.id
}

output "public_ip" {
  value = aws_eip.app.public_ip
}

output "ecr_repositories" {
  value = { for k, r in aws_ecr_repository.service : k => r.repository_url }
}

output "buckets" {
  value = { for k, b in aws_s3_bucket.bucket : k => b.bucket }
}

output "deploy_role_arn" {
  description = "Put this in the GitHub environments as AWS_DEPLOY_ROLE_ARN."
  value       = aws_iam_role.deploy.arn
}

output "name_servers" {
  description = "Point the domain registrar at these."
  value       = local.has_domain ? aws_route53_zone.main[0].name_servers : []
}
