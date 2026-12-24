locals {
  tags = {
    Project   = var.project
    Stack     = "ephemeral"
    ManagedBy = "terraform"
  }

  domain            = "${var.subdomain}.${var.parent_domain}"
  api_origin_domain = "origin.${local.domain}"
}

module "network" {
  source = "../modules/network"

  name       = var.project
  cidr_block = var.vpc_cidr_block
}