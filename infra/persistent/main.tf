data "aws_caller_identity" "current" {}

locals {
  account_id             = data.aws_caller_identity.current.account_id
  cloudtrail_trail_name  = "${var.project}-audit"
  cloudtrail_trail_arn   = "arn:aws:cloudtrail:${var.region}:${local.account_id}:trail/${local.cloudtrail_trail_name}"
  cloudtrail_bucket_name = "${var.project}-cloudtrail-${local.account_id}"
}