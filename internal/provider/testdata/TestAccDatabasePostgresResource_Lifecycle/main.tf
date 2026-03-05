variable "organization" {
  type = string
}

variable "database_name" {
  type = string
}

variable "cluster_size" {
  type = string
}

resource "planetscale_database_postgres" "test" {
  organization = var.organization
  name         = var.database_name
  cluster_size = var.cluster_size
}
