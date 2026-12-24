resource "aws_security_group" "alb" {
  name        = "${var.project}-alb"
  description = "Load balancer reachable only from CloudFront"
  vpc_id      = module.network.vpc_id

  tags = {
    Name = "${var.project}-alb"
  }
}

resource "aws_vpc_security_group_ingress_rule" "alb_from_cloudfront" {
  security_group_id = aws_security_group.alb.id
  prefix_list_id    = data.aws_ec2_managed_prefix_list.cloudfront.id
  ip_protocol       = "tcp"
  from_port         = 443
  to_port           = 443
}

resource "aws_vpc_security_group_egress_rule" "alb_to_brain" {
  security_group_id            = aws_security_group.alb.id
  referenced_security_group_id = aws_security_group.brain.id
  ip_protocol                  = "tcp"
  from_port                    = 8080
  to_port                      = 8080
}

resource "aws_security_group" "brain" {
  name        = "${var.project}-brain"
  description = "Brain instances reachable only from the load balancer"
  vpc_id      = module.network.vpc_id

  tags = {
    Name = "${var.project}-brain"
  }
}

resource "aws_vpc_security_group_ingress_rule" "brain_from_alb" {
  security_group_id            = aws_security_group.brain.id
  referenced_security_group_id = aws_security_group.alb.id
  ip_protocol                  = "tcp"
  from_port                    = 8080
  to_port                      = 8080
}

resource "aws_vpc_security_group_egress_rule" "brain_to_anywhere" {
  security_group_id = aws_security_group.brain.id
  cidr_ipv4         = "0.0.0.0/0"
  ip_protocol       = "-1"
}