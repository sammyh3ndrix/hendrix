# Only created once a domain exists (set var.domain_name).
locals {
  has_domain = var.domain_name != ""
}

resource "aws_route53_zone" "main" {
  count = local.has_domain ? 1 : 0
  name  = var.domain_name
}

resource "aws_route53_record" "apex" {
  count   = local.has_domain ? 1 : 0
  zone_id = aws_route53_zone.main[0].zone_id
  name    = var.domain_name
  type    = "A"
  ttl     = 300
  records = [aws_eip.app.public_ip]
}

resource "aws_route53_record" "staging" {
  count   = local.has_domain ? 1 : 0
  zone_id = aws_route53_zone.main[0].zone_id
  name    = "staging.${var.domain_name}"
  type    = "A"
  ttl     = 300
  records = [aws_eip.app.public_ip]
}

# SES: verify the domain with DKIM so sign-in emails don't land in spam.
resource "aws_sesv2_email_identity" "domain" {
  count          = local.has_domain ? 1 : 0
  email_identity = var.domain_name
}

resource "aws_route53_record" "dkim" {
  count   = local.has_domain ? 3 : 0
  zone_id = aws_route53_zone.main[0].zone_id
  name    = "${aws_sesv2_email_identity.domain[0].dkim_signing_attributes[0].tokens[count.index]}._domainkey.${var.domain_name}"
  type    = "CNAME"
  ttl     = 300
  records = ["${aws_sesv2_email_identity.domain[0].dkim_signing_attributes[0].tokens[count.index]}.dkim.amazonses.com"]
}
