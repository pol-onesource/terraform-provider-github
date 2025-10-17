package github

import (
	"regexp"
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
)

func TestAccGithubOrganizationWebhooksDataSource(t *testing.T) {
	t.Run("manages organization webhooks", func(t *testing.T) {
		config := `
			resource "github_organization_webhook" "test" {
			  configuration {
			    url          = "https://google.de/webhook"
			    content_type = "json"
			    insecure_ssl = true
			  }

			  events = ["pull_request"]
			}
		 `

		config2 := config + `
			data "github_organization_webhooks" "test" {}
		`

		const resourceName = "data.github_organization_webhooks.test"
		check := resource.ComposeTestCheckFunc(
			resource.TestMatchTypeSetElemNestedAttrs(
				resourceName,
				"webhooks.*",
				map[string]*regexp.Regexp{
					"name":   regexp.MustCompile(`^web$`),
					"url":    regexp.MustCompile(`^https://google.de/webhook$`),
					"active": regexp.MustCompile(`^true$`),
					"id":     regexp.MustCompile(`^[0-9]+$`),
				},
			),
		)

		testCase := func(t *testing.T, mode string) {
			resource.Test(t, resource.TestCase{
				PreCheck:  func() { skipUnlessMode(t, mode) },
				Providers: testAccProviders,
				Steps: []resource.TestStep{
					{
						Config: config,
						Check:  resource.ComposeTestCheckFunc(),
					},
					{
						Config: config2,
						Check:  check,
					},
				},
			})
		}

		t.Run("with an anonymous account", func(t *testing.T) {
			t.Skip("anonymous account not supported for this operation")
		})

		t.Run("with an individual account", func(t *testing.T) {
			testCase(t, individual)
		})

		t.Run("with an organization account", func(t *testing.T) {
			testCase(t, organization)
		})
	})
}
