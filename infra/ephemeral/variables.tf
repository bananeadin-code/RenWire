variable "region" {
  type    = string
  default = "us-east-1"
}

variable "project" {
  type    = string
  default = "renwire"
}

variable "vpc_cidr_block" {
  type    = string
  default = "10.20.0.0/16"
}

variable "parent_domain" {
  type    = string
  default = "2fivefive.com"
}

variable "subdomain" {
  type    = string
  default = "renwire"
}

variable "brain_instance_type" {
  type    = string
  default = "t4g.small"
}