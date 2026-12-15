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