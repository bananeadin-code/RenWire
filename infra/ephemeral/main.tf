module "network" {
  source = "../modules/network"

  name       = var.project
  cidr_block = var.vpc_cidr_block
}