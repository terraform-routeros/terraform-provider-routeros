package routeros

import (
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

// ResourceInterfacePPPoEClientV0 is the schema version 0 of routeros_interface_pppoe_client,
// in which keepalive_timeout was a number. Used only for state upgrades.
func ResourceInterfacePPPoEClientV0() *schema.Resource {
	resSchema := resourceInterfacePPPoEClientSchema()
	resSchema["keepalive_timeout"] = &schema.Schema{
		Type:        schema.TypeInt,
		Optional:    true,
		Default:     10,
		Description: "Sets keepalive timeout in seconds.",
	}

	return &schema.Resource{
		Schema: resSchema,
	}
}
