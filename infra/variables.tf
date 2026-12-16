variable "region" {
  description = "AWS region for everything."
  type        = string
  default     = "us-east-1"
}

variable "github_repo" {
  description = "GitHub repository allowed to deploy, as owner/name."
  type        = string
  default     = "sammyh3ndrix/hendrix"
}

variable "instance_type" {
  description = "EC2 instance size. Graviton (arm64). Bump to t4g.medium if memory runs out."
  type        = string
  default     = "t4g.small"
}

variable "root_volume_gb" {
  description = "Disk size for the instance."
  type        = number
  default     = 20
}

variable "monthly_budget_usd" {
  description = "AWS share of the $50 monthly budget. Alerts at 50%, 80% and 100%."
  type        = number
  default     = 20
}

variable "alert_email" {
  description = "Where budget alerts go."
  type        = string
}

variable "domain_name" {
  description = "Root domain (for example hendrix.example). Leave empty until a domain is bought."
  type        = string
  default     = ""
}
