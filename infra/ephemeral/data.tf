data "aws_caller_identity" "current" {}

data "aws_acm_certificate" "renwire" {
  domain      = local.domain
  statuses    = ["ISSUED"]
  most_recent = true
}

data "aws_route53_zone" "renwire" {
  name = local.domain
}

data "aws_ssm_parameter" "origin_secret" {
  name = "/${var.project}/edge/origin-secret"
}

data "aws_ssm_parameter" "brain_image_tag" {
  name = "/${var.project}/brain/image-tag"
}

data "aws_ecr_repository" "brain" {
  name = "${var.project}/brain"
}

data "aws_ec2_managed_prefix_list" "cloudfront" {
  name = "com.amazonaws.global.cloudfront.origin-facing"
}

data "aws_ssm_parameter" "al2023_arm64" {
  name = "/aws/service/ami-amazon-linux-latest/al2023-ami-kernel-default-arm64"
}