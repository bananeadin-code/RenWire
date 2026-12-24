resource "aws_ssm_parameter" "brain_image_tag" {
  name        = "/${var.project}/brain/image-tag"
  description = "Image tag of the brain release that new instances run"
  type        = "String"
  value       = "unset"

  lifecycle {
    ignore_changes = [value]
  }
}