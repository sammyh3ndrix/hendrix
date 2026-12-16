terraform {
  required_version = ">= 1.10"

  required_providers {
    aws = {
      source  = "hashicorp/aws"
      version = "~> 6.0"
    }
  }

  # State starts local. After the first apply, move it to S3 (with use_lockfile = true)
  # so CI and other machines share it. See infra/README.md.
}

provider "aws" {
  region = var.region

  default_tags {
    tags = {
      project    = "hendrix"
      managed_by = "terraform"
    }
  }
}
