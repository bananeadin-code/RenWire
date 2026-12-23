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