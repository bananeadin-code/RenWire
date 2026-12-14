output "cloudtrail_bucket_name" {
  value = aws_s3_bucket.cloudtrail.bucket
}

output "cloudtrail_trail_arn" {
  value = aws_cloudtrail.audit.arn
}

output "access_analyzer_arn" {
  value = aws_accessanalyzer_analyzer.account.arn
}