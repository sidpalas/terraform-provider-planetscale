resource "planetscale_database_postgres" "my_database_postgres" {
  organization = "my-organization"
  name         = "my-database"
  cluster_size = "PS_10_AWS_ARM"
}
