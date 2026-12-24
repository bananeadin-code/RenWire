variable "name" {
  type = string
}

variable "cidr_block" {
  type = string
}

variable "az_count" {
  type    = number
  default = 2

  validation {
    condition     = var.az_count >= 2
    error_message = "An Application Load Balancer needs subnets in at least two availability zones."
  }
}

variable "nat_instance_type" {
  type    = string
  default = "t4g.micro"
}