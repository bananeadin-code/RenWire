output "vpc_id" {
  value = module.network.vpc_id
}

output "nat_instance_id" {
  value = module.network.nat_instance_id
}

output "api_origin" {
  value = aws_route53_record.origin.fqdn
}

output "brain_asg_name" {
  value = aws_autoscaling_group.brain.name
}

output "brain_log_group" {
  value = aws_cloudwatch_log_group.brain.name
}