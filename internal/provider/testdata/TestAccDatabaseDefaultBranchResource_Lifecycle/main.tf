variable "organization" {
  type = string
}

variable "database_name" {
  type = string
}

variable "cluster_size" {
  type = string
}

variable "branch_name" {
  type = string
}

variable "default_branch" {
  type = string
}

resource "planetscale_database_postgres" "test" {
  organization = var.organization
  name         = var.database_name
  cluster_size = var.cluster_size
}

resource "planetscale_postgres_branch" "target" {
  organization = var.organization
  database     = planetscale_database_postgres.test.id
  name         = var.branch_name
  cluster_size = var.cluster_size
}

resource "planetscale_database_default_branch" "test" {
  organization = var.organization
  database     = planetscale_database_postgres.test.id
  branch       = var.default_branch

  depends_on = [planetscale_postgres_branch.target]
}
