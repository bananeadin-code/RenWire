locals {
  domain            = "${var.subdomain}.${var.parent_domain}"
  api_origin_domain = "origin.${local.domain}"
}

resource "aws_acm_certificate" "renwire" {
  domain_name               = local.domain
  subject_alternative_names = ["*.${local.domain}"]
  validation_method         = "DNS"

  lifecycle {
    create_before_destroy = true
  }
}

resource "aws_route53_record" "certificate_validation" {
  for_each = {
    for option in aws_acm_certificate.renwire.domain_validation_options : option.domain_name => {
      name   = option.resource_record_name
      type   = option.resource_record_type
      record = option.resource_record_value
    }
  }

  zone_id         = aws_route53_zone.renwire.zone_id
  name            = each.value.name
  type            = each.value.type
  records         = [each.value.record]
  ttl             = 300
  allow_overwrite = true
}

resource "aws_acm_certificate_validation" "renwire" {
  certificate_arn         = aws_acm_certificate.renwire.arn
  validation_record_fqdns = [for record in aws_route53_record.certificate_validation : record.fqdn]
}