package provider

import (
	"encoding/json"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/config"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/knownvalue"
	"github.com/hashicorp/terraform-plugin-testing/statecheck"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
	"github.com/hashicorp/terraform-plugin-testing/tfjsonpath"
)

func TestAccDatabaseDefaultBranchResource_Lifecycle(t *testing.T) {
	t.Parallel()

	databaseName := randomWithPrefix("test-db-default")
	branchName := randomWithPrefix("test-default-target")
	resourceAddress := "planetscale_database_default_branch.test"
	clusterSize := "PS_10_AWS_ARM"

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProviders(),
		Steps: []resource.TestStep{
			{
				ConfigDirectory: config.TestNameDirectory(),
				ConfigVariables: config.Variables{
					"database_name":  config.StringVariable(databaseName),
					"organization":   config.StringVariable(testAccOrg),
					"cluster_size":   config.StringVariable(clusterSize),
					"branch_name":    config.StringVariable(branchName),
					"default_branch": config.StringVariable("main"),
				},
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(
						resourceAddress,
						tfjsonpath.New("database"),
						knownvalue.StringExact(databaseName),
					),
					statecheck.ExpectKnownValue(
						resourceAddress,
						tfjsonpath.New("branch"),
						knownvalue.StringExact("main"),
					),
				},
			},
			{
				ConfigDirectory: config.TestNameDirectory(),
				ConfigVariables: config.Variables{
					"database_name":  config.StringVariable(databaseName),
					"organization":   config.StringVariable(testAccOrg),
					"cluster_size":   config.StringVariable(clusterSize),
					"branch_name":    config.StringVariable(branchName),
					"default_branch": config.StringVariable(branchName),
				},
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(
						resourceAddress,
						tfjsonpath.New("branch"),
						knownvalue.StringExact(branchName),
					),
				},
			},
			{
				ConfigDirectory: config.TestNameDirectory(),
				ConfigVariables: config.Variables{
					"database_name":  config.StringVariable(databaseName),
					"organization":   config.StringVariable(testAccOrg),
					"cluster_size":   config.StringVariable(clusterSize),
					"branch_name":    config.StringVariable(branchName),
					"default_branch": config.StringVariable(branchName),
				},
				ResourceName: resourceAddress,
				ImportState:  true,
				ImportStateIdFunc: func(s *terraform.State) (string, error) {
					rs := s.RootModule().Resources[resourceAddress]
					jsonBytes, err := json.Marshal(map[string]string{
						"database":     rs.Primary.Attributes["database"],
						"organization": rs.Primary.Attributes["organization"],
					})
					return string(jsonBytes), err
				},
				ImportStateVerify: true,
			},
		},
	})
}
