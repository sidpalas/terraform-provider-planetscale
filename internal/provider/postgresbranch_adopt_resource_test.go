package provider

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/config"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/knownvalue"
	"github.com/hashicorp/terraform-plugin-testing/statecheck"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
	"github.com/hashicorp/terraform-plugin-testing/tfjsonpath"
	"github.com/planetscale/terraform-provider-planetscale/internal/sdk"
	"github.com/planetscale/terraform-provider-planetscale/internal/sdk/models/operations"
	"github.com/planetscale/terraform-provider-planetscale/internal/sdk/models/shared"
)

func TestAccPostgresBranchResource_AdoptIfExists(t *testing.T) {
	t.Parallel()

	databaseName := "testacc-postgres"
	branchName := randomWithPrefix("test-adopt")
	resourceAddress := "planetscale_postgres_branch.test"

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProviders(),
		Steps: []resource.TestStep{
			{
				PreConfig: func() {
					testAccEnsurePostgresBranchExists(t, testAccOrg, databaseName, branchName)
				},
				ConfigDirectory: config.TestNameDirectory(),
				ConfigVariables: config.Variables{
					"organization":    config.StringVariable(testAccOrg),
					"database_name":   config.StringVariable(databaseName),
					"branch_name":     config.StringVariable(branchName),
					"adopt_if_exists": config.BoolVariable(true),
				},
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(
						resourceAddress,
						tfjsonpath.New("id"),
						knownvalue.StringExact(branchName),
					),
					statecheck.ExpectKnownValue(
						resourceAddress,
						tfjsonpath.New("name"),
						knownvalue.StringExact(branchName),
					),
					statecheck.ExpectKnownValue(
						resourceAddress,
						tfjsonpath.New("adopt_if_exists"),
						knownvalue.Bool(true),
					),
				},
			},
			{
				ConfigDirectory: config.TestNameDirectory(),
				ConfigVariables: config.Variables{
					"organization":    config.StringVariable(testAccOrg),
					"database_name":   config.StringVariable(databaseName),
					"branch_name":     config.StringVariable(branchName),
					"adopt_if_exists": config.BoolVariable(true),
				},
				ResourceName: resourceAddress,
				ImportState:  true,
				ImportStateIdFunc: func(s *terraform.State) (string, error) {
					rs := s.RootModule().Resources[resourceAddress]
					jsonBytes, err := json.Marshal(map[string]string{
						"database":     rs.Primary.Attributes["database"],
						"id":           rs.Primary.Attributes["id"],
						"organization": rs.Primary.Attributes["organization"],
					})
					return string(jsonBytes), err
				},
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"cluster_size", "adopt_if_exists"},
			},
		},
	})
}

func testAccEnsurePostgresBranchExists(t *testing.T, organization, database, branch string) {
	t.Helper()

	client := sdk.New(sdk.WithSecurity(shared.Security{
		ServiceToken:   os.Getenv("PLANETSCALE_SERVICE_TOKEN"),
		ServiceTokenID: os.Getenv("PLANETSCALE_SERVICE_TOKEN_ID"),
	}))

	ctx := context.Background()
	getReq := operations.GetPostgresBranchRequest{
		Organization: organization,
		Database:     database,
		Branch:       branch,
	}

	getRes, getErr := client.DatabaseBranches.GetPostgresBranch(ctx, getReq)
	if getErr == nil && getRes != nil && getRes.StatusCode == 200 {
		return
	}
	if getRes != nil && getRes.StatusCode != 404 {
		t.Fatalf("unexpected status checking existing branch %q: %d", branch, getRes.StatusCode)
	}

	createReq := operations.CreatePostgresBranchRequest{
		Organization: organization,
		Database:     database,
		Body: &operations.CreatePostgresBranchRequestBody{
			Name: branch,
		},
	}

	createRes, createErr := client.DatabaseBranches.CreatePostgresBranch(ctx, createReq)
	if createErr != nil {
		if createRes != nil && (createRes.StatusCode == 409 || createRes.StatusCode == 422) {
			return
		}
		t.Fatalf("failed creating seed branch %q: %v", branch, createErr)
	}

	if createRes == nil {
		t.Fatalf("create seed branch %q returned nil response", branch)
	}
	if createRes.StatusCode != 201 {
		t.Fatalf("unexpected status creating seed branch %q: %d", branch, createRes.StatusCode)
	}

	_, pollErr := client.DatabaseBranches.GetPostgresBranch(
		ctx,
		getReq,
		operations.WithPolling(client.DatabaseBranches.GetPostgresBranchWaitForReady()),
	)
	if pollErr != nil {
		t.Fatalf("failed waiting for seed branch %q readiness: %v", branch, pollErr)
	}

	finalRes, finalErr := client.DatabaseBranches.GetPostgresBranch(ctx, getReq)
	if finalErr != nil || finalRes == nil || finalRes.StatusCode != 200 {
		t.Fatalf("failed verifying seed branch %q existence: status=%v err=%v", branch, statusCode(finalRes), finalErr)
	}
}

func statusCode(res *operations.GetPostgresBranchResponse) string {
	if res == nil {
		return "nil"
	}
	return fmt.Sprintf("%d", res.StatusCode)
}
