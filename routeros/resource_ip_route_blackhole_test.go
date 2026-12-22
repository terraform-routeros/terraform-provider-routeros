package routeros

import (
	"testing"

	"github.com/hashicorp/go-cty/cty"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
)

var testRouteBlackholeResources = map[string]struct {
	res *schema.Resource
	dst string
}{
	"ipv4": {ResourceIPRoute(), "10.0.0.0/8"},
	"ipv6": {ResourceIPv6Route(), "fd00::/8"},
}

// These tests do not need a router, but the serializer needs a version.
func testRouteBlackholeSetVersion(t *testing.T) {
	prev := RouterOSVersion
	RouterOSVersion = "7.17.2"
	t.Cleanup(func() { RouterOSVersion = prev })
}

// RouterOS reports `blackhole` as a valueless flag: present (empty) when set,
// absent otherwise.
func Test_routeBlackholeFlagRead(t *testing.T) {
	testRouteBlackholeSetVersion(t)

	cases := []struct {
		name  string
		prior bool
		item  MikrotikItem
		want  bool
	}{
		{"flag present", false, MikrotikItem{"blackhole": ""}, true},
		{"flag still present", true, MikrotikItem{"blackhole": ""}, true},
		{"flag removed on the router", true, MikrotikItem{}, false},
		{"flag never set", false, MikrotikItem{}, false},
	}
	for rn, r := range testRouteBlackholeResources {
		for _, c := range cases {
			t.Run(rn+"/"+c.name, func(t *testing.T) {
				d := schema.TestResourceDataRaw(t, r.res.Schema, map[string]interface{}{
					"dst_address": r.dst, "gateway": "0.0.0.0", "blackhole": c.prior,
				})
				if diags := MikrotikResourceDataToTerraform(c.item, r.res.Schema, d); diags.HasError() {
					t.Fatalf("unexpected diagnostics: %v", diags)
				}
				if got := d.Get("blackhole").(bool); got != c.want {
					t.Errorf("blackhole = %v, want %v", got, c.want)
				}
			})
		}
	}
}

func Test_routeBlackholeFlagWrite(t *testing.T) {
	testRouteBlackholeSetVersion(t)

	cases := []struct {
		name       string
		conf       cty.Value
		set, unset bool
	}{
		{"true", cty.True, true, false},
		{"false", cty.False, false, true},
		{"not configured", cty.NullVal(cty.Bool), false, false},
	}
	for rn, r := range testRouteBlackholeResources {
		for _, c := range cases {
			t.Run(rn+"/"+c.name, func(t *testing.T) {
				conf := r.res.CoreConfigSchema().EmptyValue().AsValueMap()
				conf["dst_address"] = cty.StringVal(r.dst)
				conf["gateway"] = cty.StringVal("0.0.0.0")
				conf["blackhole"] = c.conf
				diff := &terraform.InstanceDiff{
					Attributes: map[string]*terraform.ResourceAttrDiff{},
					RawConfig:  cty.ObjectVal(conf),
				}
				if !c.conf.IsNull() && c.conf.True() {
					diff.Attributes["blackhole"] = &terraform.ResourceAttrDiff{New: "true"}
				}
				d, err := schema.InternalMap(r.res.Schema).Data(nil, diff)
				if err != nil {
					t.Fatal(err)
				}

				item, _ := TerraformResourceDataToMikrotik(r.res.Schema, d)
				v, set := item["blackhole"]
				_, unset := item["!blackhole"]
				if set != c.set || unset != c.unset || v != "" {
					t.Errorf("blackhole: set=%v (value %q) unset=%v, want set=%v (empty value) unset=%v",
						set, v, unset, c.set, c.unset)
				}
			})
		}
	}
}
