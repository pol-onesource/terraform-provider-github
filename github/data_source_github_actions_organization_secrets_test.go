package github

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/acctest"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
	"github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
)

func TestAccGithubActionsOrganizationSecretsDataSource(t *testing.T) {

	t.Run("queries organization actions secrets from a repository", func(t *testing.T) {
		randomID := acctest.RandStringFromCharSet(5, acctest.CharSetAlphaNum)

		config := fmt.Sprintf(`
			resource "github_actions_organization_secret" "test" {
				secret_name 		= "org_secret_1_%s"
				plaintext_value = "foo"
				visibility      = "all" # going with all as it does not require a paid subscrption
			}
	`, randomID)

		config2 := config + `
			data "github_actions_organization_secrets" "test" {
			}
		`

		expectedSecretCount := int64(-1)

		initialCountCheck := func(state *terraform.State) error {
			initialSecretCount, err := testAccGithubActionsOrganizationSecretsDataSourceGetSecretCount(state)
			if err != nil {
				return err
			}

			expectedSecretCount = initialSecretCount + 1

			return nil
		}

		createdCheck := resource.ComposeTestCheckFunc(
			func(state *terraform.State) error {
				secretCount, err := testAccGithubActionsOrganizationSecretsDataSourceGetSecretCount(state)
				if err != nil {
					return err
				}

				if secretCount != expectedSecretCount {
					return fmt.Errorf("expected %d secrets, got %d", expectedSecretCount, secretCount)
				}

				return nil
			},
			resource.TestMatchTypeSetElemNestedAttrs(
				"data.github_actions_organization_secrets.test", "secrets.*",
				map[string]*regexp.Regexp{
					"name":       regexp.MustCompile(strings.ToUpper(fmt.Sprintf("^ORG_SECRET_1_%s$", randomID))),
					"visibility": regexp.MustCompile("^all$"),
					"created_at": regexp.MustCompile("^.+$"),
					"updated_at": regexp.MustCompile("^.+$"),
				},
			),
		)

		testCase := func(t *testing.T, mode string) {
			resource.Test(t, resource.TestCase{
				PreCheck:  func() { skipUnlessMode(t, mode) },
				Providers: testAccProviders,
				Steps: []resource.TestStep{
					{
						Config: config2,
						Check:  initialCountCheck,
					},
					{
						Config: config,
						Check:  resource.ComposeTestCheckFunc(),
					},
					{
						Config: config2,
						Check:  createdCheck,
					},
				},
			})
		}

		t.Run("with an organization account", func(t *testing.T) {
			testCase(t, organization)
		})
	})
}

func testAccGithubActionsOrganizationSecretsDataSourceGetSecretCount(state *terraform.State) (int64, error) {
	secrets := state.RootModule().Resources["data.github_actions_organization_secrets.test"]
	if secrets == nil {
		return -1, fmt.Errorf("secrets data source not found")
	}

	secretCount, err := strconv.ParseInt(secrets.Primary.Attributes["secrets.#"], 10, 64)
	if err != nil {
		return -1, err
	}

	return secretCount, nil
}
