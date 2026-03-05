resource "planetscale_database_default_branch" "main" {
  organization = "my-organization"
  database     = "my-database"
  branch       = "main"
}
