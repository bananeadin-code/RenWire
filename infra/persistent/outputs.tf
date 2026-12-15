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