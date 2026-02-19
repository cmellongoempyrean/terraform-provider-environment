package provider

import (
	"os"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/providerserver"
	"github.com/hashicorp/terraform-plugin-go/tfprotov6"
	"github.com/hashicorp/terraform-plugin-testing/echoprovider"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/knownvalue"
	"github.com/hashicorp/terraform-plugin-testing/statecheck"
	"github.com/hashicorp/terraform-plugin-testing/tfjsonpath"
)

func TestEnvironmentVariableEphemeralResource(t *testing.T) {
	os.Setenv("ABC", "abc")

	resource.UnitTest(t, resource.TestCase{
		IsUnitTest: true,
		ProtoV6ProviderFactories: map[string]func() (tfprotov6.ProviderServer, error){
			"environment": providerserver.NewProtocol6WithError(New("test")()),
			"echo":        echoprovider.NewProviderServer(),
		},

		Steps: []resource.TestStep{
			{
				Config: `
        data "environment_variable" "path" {
            name = "ABC"
        }

        provider "echo" {
          data = data.environment_variable.path
        }

        resource "echo" "test_path" {}
        `,
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue("echo.test_path",
						tfjsonpath.New("data").AtMapKey("value"),
						knownvalue.StringExact("abc")),
				},
			},
		},
	})
}
