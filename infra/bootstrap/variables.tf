variable "region" {
  type    = string
  default = "us-east-1"
}

variable "project" {
  type    = string
  default = "renwire"
}

variable "noncurrent_version_retention_days" {
  type    = number
  default = 90
}