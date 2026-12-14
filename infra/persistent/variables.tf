variable "region" {
  type    = string
  default = "us-east-1"
}

variable "project" {
  type    = string
  default = "renwire"
}

variable "budget_limit_usd" {
  type    = number
  default = 30
}

variable "budget_alert_email" {
  type = string
}

variable "cloudtrail_retention_days" {
  type    = number
  default = 365
}