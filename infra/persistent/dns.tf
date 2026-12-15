resource "aws_route53_zone" "renwire" {
  name    = "${var.subdomain}.${var.parent_domain}"
  comment = "Delegated zone for ${var.project}"

  lifecycle {
    prevent_destroy = true
  }
}