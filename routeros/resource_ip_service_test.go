package routeros

import (
	"fmt"
	"strings"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

const testIpServiceAddress = "routeros_ip_service.telnet"

func TestAccIpServiceTest_basic(t *testing.T) {
	for _, name := range testNames {
		t.Run(name, func(t *testing.T) {
			resource.Test(t, resource.TestCase{
				PreCheck: func() {
					testAccPreCheck(t)
					testSetTransportEnv(t, name)
				},
				ProviderFactories: testAccProviderFactories,
				Steps: []resource.TestStep{
					{
						Config: testAccIpServiceConfig(),
						Check: resource.ComposeTestCheckFunc(
							testResourcePrimaryInstanceId(testIpServiceAddress),
							resource.TestCheckResourceAttr(testIpServiceAddress, "name", "telnet"),
						),
					},
					{
						// RouterOS 7.24+ stores this as `available-from`; the provider maps it transparently.
						// A single host is written with an explicit /32 to verify there is no drift whether
						// or not RouterOS returns the prefix length.
						Config: testAccIpServiceConfigAddress("192.0.2.0/24,198.51.100.20/32"),
						Check: resource.ComposeTestCheckFunc(
							resource.TestCheckResourceAttrWith(testIpServiceAddress, "address", func(value string) error {
								if !strings.Contains(value, "192.0.2.0/24") || !strings.Contains(value, "198.51.100.20") {
									return fmt.Errorf("unexpected address value: %q", value)
								}
								return nil
							}),
						),
					},
					{
						Config: testAccIpServiceConfigAddress(""),
						Check:  resource.TestCheckResourceAttr(testIpServiceAddress, "address", ""),
					},
				},
			})
		})
	}
}

func testAccIpServiceConfig() string {
	return providerConfig + `

resource "routeros_ip_service" "telnet" {
	numbers  = "telnet"
	disabled = true
	port     = 23
}
`
}

func testAccIpServiceConfigAddress(address string) string {
	return fmt.Sprintf(`%v

resource "routeros_ip_service" "telnet" {
	numbers  = "telnet"
	disabled = true
	port     = 23
	address  = %q
}
`, providerConfig, address)
}
