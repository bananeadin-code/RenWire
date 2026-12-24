resource "aws_cloudwatch_log_group" "brain" {
  name              = "/${var.project}/brain"
  retention_in_days = 7
}

data "aws_iam_policy_document" "brain_assume" {
  statement {
    actions = ["sts:AssumeRole"]

    principals {
      type        = "Service"
      identifiers = ["ec2.amazonaws.com"]
    }
  }
}

resource "aws_iam_role" "brain" {
  name               = "${var.project}-brain"
  assume_role_policy = data.aws_iam_policy_document.brain_assume.json
}

resource "aws_iam_role_policy_attachment" "brain_ssm" {
  role       = aws_iam_role.brain.name
  policy_arn = "arn:aws:iam::aws:policy/AmazonSSMManagedInstanceCore"
}

data "aws_iam_policy_document" "brain" {
  statement {
    sid       = "EcrAuthorization"
    actions   = ["ecr:GetAuthorizationToken"]
    resources = ["*"]
  }

  statement {
    sid       = "EcrPull"
    actions   = ["ecr:BatchGetImage", "ecr:GetDownloadUrlForLayer"]
    resources = [data.aws_ecr_repository.brain.arn]
  }

  statement {
    sid       = "ReadRelease"
    actions   = ["ssm:GetParameter"]
    resources = [data.aws_ssm_parameter.brain_image_tag.arn]
  }

  statement {
    sid       = "WriteLogs"
    actions   = ["logs:CreateLogStream", "logs:PutLogEvents"]
    resources = ["${aws_cloudwatch_log_group.brain.arn}:*"]
  }
}

resource "aws_iam_role_policy" "brain" {
  name   = "brain-runtime"
  role   = aws_iam_role.brain.id
  policy = data.aws_iam_policy_document.brain.json
}

resource "aws_iam_instance_profile" "brain" {
  name = "${var.project}-brain"
  role = aws_iam_role.brain.name
}

resource "aws_launch_template" "brain" {
  name                   = "${var.project}-brain"
  image_id               = data.aws_ssm_parameter.al2023_arm64.insecure_value
  instance_type          = var.brain_instance_type
  vpc_security_group_ids = [aws_security_group.brain.id]
  update_default_version = true

  user_data = base64encode(templatefile("${path.module}/brain-user-data.sh.tftpl", {
    region              = var.region
    registry            = split("/", data.aws_ecr_repository.brain.repository_url)[0]
    repository_url      = data.aws_ecr_repository.brain.repository_url
    image_tag_parameter = data.aws_ssm_parameter.brain_image_tag.name
    log_group           = aws_cloudwatch_log_group.brain.name
  }))

  iam_instance_profile {
    arn = aws_iam_instance_profile.brain.arn
  }

  metadata_options {
    http_endpoint               = "enabled"
    http_tokens                 = "required"
    http_put_response_hop_limit = 1
  }

  block_device_mappings {
    device_name = "/dev/xvda"

    ebs {
      encrypted             = true
      volume_type           = "gp3"
      delete_on_termination = true
    }
  }

  tag_specifications {
    resource_type = "instance"
    tags          = merge(local.tags, { Name = "${var.project}-brain" })
  }

  tag_specifications {
    resource_type = "volume"
    tags          = local.tags
  }
}

resource "aws_autoscaling_group" "brain" {
  name                      = "${var.project}-brain"
  min_size                  = 1
  max_size                  = 1
  desired_capacity          = 1
  vpc_zone_identifier       = module.network.private_subnet_ids
  target_group_arns         = [aws_lb_target_group.brain.arn]
  health_check_type         = "ELB"
  health_check_grace_period = 180
  wait_for_elb_capacity     = 1

  launch_template {
    id      = aws_launch_template.brain.id
    version = aws_launch_template.brain.latest_version
  }

  instance_refresh {
    strategy = "Rolling"

    preferences {
      min_healthy_percentage = 0
    }
  }
}