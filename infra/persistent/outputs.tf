output "cloudtrail_bucket_name" {
  value = aws_s3_bucket.cloudtrail.bucket
}

output "cloudtrail_trail_arn" {
  value = aws_cloudtrail.audit.arn
}

output "access_analyzer_arn" {
  value = aws_accessanalyzer_analyzer.account.arn
}

output "gha_plan_role_arn" {
  value = aws_iam_role.gha_plan.arn
}

output "gha_apply_role_arn" {
  value = aws_iam_role.gha_apply.arn
}

output "renwire_zone_id" {
  value = aws_route53_zone.renwire.zone_id
}

output "renwire_name_servers" {
  value = aws_route53_zone.renwire.name_servers
}

output "renwire_url" {
  value = "https://${local.domain}"
}

output "web_bucket_name" {
  value = aws_s3_bucket.web.bucket
}

output "cloudfront_distribution_id" {
  value = aws_cloudfront_distribution.web.id
}

output "ecr_repository_urls" {
  value = { for name, repository in aws_ecr_repository.this : name => repository.repository_url }
}

output "gha_publish_role_arn" {
  value = aws_iam_role.gha_publish.arn
}

output "brain_image_tag_parameter" {
  value = aws_ssm_parameter.brain_image_tag.name
}