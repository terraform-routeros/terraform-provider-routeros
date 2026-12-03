package routeros

import (
	"context"
	"fmt"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

const testInterfacePPPoEClientAddress = "routeros_interface_pppoe_client.test"

func TestAccInterfacePPPoEClientTest_basic(t *testing.T) {
	for _, name := range testNames {
		t.Run(name, func(t *testing.T) {
			resource.Test(t, resource.TestCase{
				PreCheck: func() {
					testAccPreCheck(t)
					testSetTransportEnv(t, name)
				},
				ProviderFactories: testAccProviderFactories,
				CheckDestroy:      testCheckResourceDestroy("/interface/pppoe-client", "routeros_interface_pppoe_client"),
				Steps: []resource.TestStep{
					{
						Config: testAccInterfacePPPoEClientConfig("10"),
						Check: resource.ComposeTestCheckFunc(
							testResourcePrimaryInstanceId(testInterfacePPPoEClientAddress),
							resource.TestCheckResourceAttr(testInterfacePPPoEClientAddress, "name", "PPPoE-Out"),
							resource.TestCheckResourceAttr(testInterfacePPPoEClientAddress, "keepalive_timeout", "10"),
						),
					},
					{
						Config: testAccInterfacePPPoEClientConfig("disabled"),
						Check: resource.ComposeTestCheckFunc(
							testResourcePrimaryInstanceId(testInterfacePPPoEClientAddress),
							resource.TestCheckResourceAttr(testInterfacePPPoEClientAddress, "keepalive_timeout", "disabled"),
						),
					},
				},
			})
		})
	}
}

func testAccInterfacePPPoEClientConfig(keepaliveTimeout string) string {
	return providerConfig + fmt.Sprintf(`

resource "routeros_interface_pppoe_client" "test" {
  interface    = "ether1" 
  password     = "StrongPass"
  service_name = "pppoeservice"
  name         = "PPPoE-Out"
  disabled     = false
  user         = "MT-User"

  keepalive_timeout = %q
}
`, keepaliveTimeout)
}

func TestInterfacePPPoEClientStateUpgradeV0(t *testing.T) {
	cases := []struct {
		in       interface{}
		expected interface{}
	}{
		{float64(10), "10"},
		{float64(0), "0"},
		{float64(4294967295), "4294967295"},
		{10, "10"},
		{"disabled", "disabled"},
		{nil, nil},
	}

	for _, c := range cases {
		state, err := stateMigrationPPPoEClientV0ToV1(context.Background(),
			map[string]interface{}{"keepalive_timeout": c.in, "name": "pppoe"}, nil)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if state["keepalive_timeout"] != c.expected {
			t.Errorf("keepalive_timeout %#v: expected %#v, got %#v", c.in, c.expected, state["keepalive_timeout"])
		}
		if state["name"] != "pppoe" {
			t.Errorf("unrelated attribute changed: %#v", state["name"])
		}
	}
}

func TestInterfacePPPoEClientKeepaliveTimeoutValidation(t *testing.T) {
	validate := ResourceInterfacePPPoEClient().Schema["keepalive_timeout"].ValidateFunc

	for _, v := range []string{"disabled", "0", "10", "4294967295"} {
		if _, errs := validate(v, "keepalive_timeout"); len(errs) > 0 {
			t.Errorf("%q should be valid, got %v", v, errs)
		}
	}
	for _, v := range []string{"", "-1", "4294967296", "10s", "enabled", "Disabled"} {
		if _, errs := validate(v, "keepalive_timeout"); len(errs) == 0 {
			t.Errorf("%q should be invalid", v)
		}
	}
}
