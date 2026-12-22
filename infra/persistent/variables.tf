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
  type      = string
  sensitive = true
}

variable "cloudtrail_retention_days" {
  type    = number
  default = 365
}

variable "github_owner" {
  type = string
}

variable "github_repo" {
  type    = string
  default = "RenWire"
}

variable "github_owner_id" {
  type = string
}

variable "github_repo_id" {
  type = string
}

variable "parent_domain" {
  type    = string
  default = "2fivefive.com"
}

variable "subdomain" {
  type    = string
  default = "renwire"
}

variable "project_budget_limit_usd" {
  type    = number
  default = 5
}