package routeros

import (
	"os"
	"reflect"
	"testing"

	"github.com/hashicorp/go-cty/cty"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
)

var (
	testResource = schema.Resource{
		Schema: map[string]*schema.Schema{
			MetaResourcePath: PropResourcePath("/test/resource"),
			MetaId:           PropId(Id),
			"string": {
				Type: schema.TypeString,
			},
			"float": {
				Type: schema.TypeFloat,
			},
			"int": {
				Type: schema.TypeInt,
			},
			"bool": {
				Type: schema.TypeBool,
			},
			"computed": {
				Type:     schema.TypeBool,
				Computed: true,
			},
		},
	}

	testDatasource = schema.Resource{
		Schema: map[string]*schema.Schema{
			MetaResourcePath: PropResourcePath("/test/resource"),
			MetaId:           PropId(Id),
			"test_name": {
				Type:     schema.TypeList,
				Computed: true,
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"string": {
							Type: schema.TypeString,
						},
						"float": {
							Type: schema.TypeFloat,
						},
						"int": {
							Type: schema.TypeInt,
						},
						"bool": {
							Type: schema.TypeBool,
						},
					},
				},
			},
		},
	}
)

// useTestRouterOSVersion gives serialization a parseable version. Drift lookup
// calls log.Fatal when RouterOSVersion is empty, which aborts the test binary.
func useTestRouterOSVersion(t *testing.T) {
	t.Helper()
	prev := RouterOSVersion
	if RouterOSVersion == "" {
		if v := os.Getenv("ROS_VERSION"); v != "" {
			RouterOSVersion = v
		} else {
			RouterOSVersion = "7.19.4"
		}
	}
	t.Cleanup(func() { RouterOSVersion = prev })
}

func Test_mikrotikResourceDataToTerraform(t *testing.T) {
	useTestRouterOSVersion(t)

	testItem := MikrotikItem{".id": "*39", "string": "string12345", "float": "0.01", "int": "10", "bool": "true"}

	testResourceData := testResource.TestResourceData()
	expectedRes := map[string]interface{}{"string": "string12345", "float": 0.01, "int": 10, "bool": true}

	err := MikrotikResourceDataToTerraform(testItem, testResource.Schema, testResourceData)
	if err != nil {
		t.Errorf("decoding err: %v", err)
	}

	for key, expected := range expectedRes {
		actual := testResourceData.Get(key)

		if !reflect.DeepEqual(actual, expected) {
			t.Fatalf("bad: expected:%#v\nactual:%#v", expected, actual)
		}
	}

}

func Test_terraformResourceDataToMikrotik(t *testing.T) {
	useTestRouterOSVersion(t)

	expected := MikrotikItem{"string": "string12345", "float": "0.01", "int": "10", "bool": "yes"}

	testResourceData := testResource.TestResourceData()
	testResourceData.SetId("*39")
	testResourceData.Set("string", "string12345")
	testResourceData.Set("float", 0.01)
	testResourceData.Set("int", 10)
	testResourceData.Set("bool", true)

	actual, _ := TerraformResourceDataToMikrotik(testResource.Schema, testResourceData)

	if !reflect.DeepEqual(actual, expected) {
		t.Fatalf("bad: expected:%#v\nactual:%#v", expected, actual)
	}
}

func Test_mikrotikResourceDataToTerraformDatasource(t *testing.T) {
	useTestRouterOSVersion(t)

	testItems := []MikrotikItem{
		{"string": "string12345", "float": "0.01", "int": "10", "bool": "yes"},
		{"string": "12345string", "float": "0.02", "int": "20", "bool": "no"},
	}

	testResourceData := testDatasource.TestResourceData()
	expectedRes := []map[string]interface{}{
		{MetaResourcePath: "", MetaId: 0, "string": "string12345", "float": 0.01, "int": 10, "bool": true},
		{MetaResourcePath: "", MetaId: 0, "string": "12345string", "float": 0.02, "int": 20, "bool": false},
	}

	err := MikrotikResourceDataToTerraformDatasource(&testItems, "test_name", testDatasource.Schema, testResourceData)
	if err != nil {
		t.Errorf("decoding err: %v", err)
	}

	for i, rec := range testResourceData.Get("test_name").([]interface{}) {
		for key, actual := range rec.(map[string]interface{}) {
			if !reflect.DeepEqual(actual, expectedRes[i][key]) {
				t.Fatalf("bad: (key: %v) expected:%#v\tactual:%#v", key, expectedRes[i][key], actual)
			}
		}
	}
}

func Test_loadTransformSet(t *testing.T) {
	testData := []struct {
		s       string
		reverse bool
	}{
		{toQuotedCommaSeparatedString("channel: channel.config", "datapath: datapath.config"), false},
		{toQuotedCommaSeparatedString("mikrotik-field-name : schema-field-name"), false},
		{toQuotedCommaSeparatedString("channel: channel.config", "datapath: datapath.config"), true},
		{toQuotedCommaSeparatedString("mikrotik-field-name:schema-field-name"), true},
	}

	expected := []map[string]string{
		{"channel": "channel.config", "datapath": "datapath.config"},
		{"mikrotik-field-name": "schema-field-name"},
		{"channel.config": "channel", "datapath.config": "datapath"},
		{"schema-field-name": "mikrotik-field-name"},
	}

	for i, actual := range testData {
		if !reflect.DeepEqual(loadTransformSet(actual.s, actual.reverse), expected[i]) {
			t.Fatalf("bad: (item: %v) expected:%#v\tactual:%#v", i, expected[i], loadTransformSet(actual.s, actual.reverse))
		}
	}
}

func Test_loadSkipFields(t *testing.T) {
	testData := []struct {
		s string
	}{
		{toQuotedCommaSeparatedString("name")},
		{toQuotedCommaSeparatedString("name", "rx_1024_1518", "rx_128_255", "rx_1519_max", "rx_256_511", "rx_512_1023", "rx_64")},
	}

	expected := []map[string]struct{}{
		{"name": struct{}{}},
		{"name": struct{}{}, "rx_1024_1518": struct{}{}, "rx_128_255": struct{}{}, "rx_1519_max": struct{}{},
			"rx_256_511": struct{}{}, "rx_512_1023": struct{}{}, "rx_64": struct{}{}},
	}

	for i, actual := range testData {
		if !reflect.DeepEqual(loadSkipFields(actual.s), expected[i]) {
			t.Fatalf("bad: (item: %v) expected:%#v\tactual:%#v", i, expected[i], loadSkipFields(actual.s))
		}
	}
}

// nestedBlockSchema is a TypeList MaxItems:1 block, the same shape as the
// input/local/output/remote blocks on routeros_routing_bgp_connection.
func nestedBlockSchema() map[string]*schema.Schema {
	return map[string]*schema.Schema{
		MetaResourcePath: PropResourcePath("/test/resource"),
		MetaId:           PropId(Id),
		"name": {
			Type:     schema.TypeString,
			Optional: true,
		},
		"output": {
			Type:     schema.TypeList,
			Optional: true,
			MaxItems: 1,
			Elem: &schema.Resource{
				Schema: map[string]*schema.Schema{
					"filter_chain": {
						Type:     schema.TypeString,
						Optional: true,
					},
					"redistribute": {
						Type:     schema.TypeString,
						Optional: true,
					},
				},
			},
		},
	}
}

func nestedBlockConfig(s map[string]*schema.Schema, output cty.Value) cty.Value {
	typ := (&schema.Resource{Schema: s}).CoreConfigSchema().ImpliedType()
	attrs := make(map[string]cty.Value, len(typ.AttributeTypes()))
	for name, attrType := range typ.AttributeTypes() {
		attrs[name] = cty.NullVal(attrType)
	}
	attrs["name"] = cty.StringVal("example")
	attrs["output"] = output
	return cty.ObjectVal(attrs)
}

func outputAttrType(s map[string]*schema.Schema) cty.Type {
	typ := (&schema.Resource{Schema: s}).CoreConfigSchema().ImpliedType()
	return typ.AttributeType("output")
}

func Test_terraformResourceDataToMikrotikEmptyNestedBlock(t *testing.T) {
	useTestRouterOSVersion(t)

	s := nestedBlockSchema()
	outputType := outputAttrType(s)
	populatedState := map[string]string{
		"id":                    "*39",
		"name":                  "example",
		"output.#":              "1",
		"output.0.filter_chain": "k8s",
		"output.0.redistribute": "connected,static,bgp",
	}
	nameOnly := MikrotikItem{"name": "example"}
	withBlock := MikrotikItem{
		"name":                "example",
		"output.filter-chain": "k8s",
		"output.redistribute": "connected,static,bgp",
	}
	configuredOutput := cty.ListVal([]cty.Value{
		cty.ObjectVal(map[string]cty.Value{
			"filter_chain": cty.StringVal("k8s"),
			"redistribute": cty.StringVal("connected,static,bgp"),
		}),
	})

	// Each case is a resource with a TypeList MaxItems:1 nested block whose
	// state or configuration leaves that block empty or null. Indexing [0]
	// without a length check panics (issue #1010).
	tests := []struct {
		name     string
		state    map[string]string
		diff     map[string]*terraform.ResourceAttrDiff
		output   cty.Value
		expected MikrotikItem
	}{
		{
			// Block remains in state (template inheritance) but is absent from
			// config, as with lifecycle { ignore_changes = [output] }.
			name:     "state block omitted from config",
			state:    populatedState,
			output:   cty.NullVal(outputType),
			expected: nameOnly,
		},
		{
			name:  "state block cleared to empty list",
			state: populatedState,
			diff: map[string]*terraform.ResourceAttrDiff{
				"output.#":              {Old: "1", New: "0"},
				"output.0.filter_chain": {Old: "k8s", New: ""},
				"output.0.redistribute": {Old: "connected,static,bgp", New: ""},
			},
			output:   cty.NullVal(outputType),
			expected: nameOnly,
		},
		{
			name:     "config block is an empty list",
			state:    populatedState,
			output:   cty.ListValEmpty(outputType.ElementType()),
			expected: nameOnly,
		},
		{
			name:     "config block is unknown",
			state:    populatedState,
			output:   cty.UnknownVal(outputType),
			expected: nameOnly,
		},
		{
			name: "nil nested block element",
			state: map[string]string{
				"id":       "*39",
				"name":     "example",
				"output.#": "1",
			},
			diff: map[string]*terraform.ResourceAttrDiff{
				"output.0": {New: "", NewRemoved: true},
			},
			output:   cty.NullVal(outputType),
			expected: nameOnly,
		},
		{
			name:     "configured nested block is serialized",
			state:    populatedState,
			output:   configuredOutput,
			expected: withBlock,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			attrs := map[string]*terraform.ResourceAttrDiff{}
			if tt.diff != nil {
				attrs = tt.diff
			}
			d, err := schema.InternalMap(s).Data(
				&terraform.InstanceState{ID: "*39", Attributes: tt.state},
				&terraform.InstanceDiff{
					Attributes: attrs,
					RawConfig:  nestedBlockConfig(s, tt.output),
				},
			)
			if err != nil {
				t.Fatal(err)
			}

			actual, _ := TerraformResourceDataToMikrotik(s, d)
			if !reflect.DeepEqual(actual, tt.expected) {
				t.Fatalf("bad: expected:%#v\nactual:%#v", tt.expected, actual)
			}
		})
	}
}
