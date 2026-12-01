package provider

import (
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"glitter.internal.tarwelaan.nl/biodiscus/terraform-omada-provider/internal/omada"
)

func TestMissingListIsAnEmptySetNotNull(t *testing.T) {
	var diagnostics diag.Diagnostics

	set := setFromStrings(nil, &diagnostics)

	if set.IsNull() || len(set.Elements()) != 0 {
		t.Errorf("set = %v, want an empty set", set)
	}
}

func TestValueOrEnvironmentPrefersTheConfiguredValue(t *testing.T) {
	t.Setenv("OMADA_TEST_VALUE", "from-environment")

	got := valueOrEnvironment(types.StringValue("from-config"), "OMADA_TEST_VALUE")

	if got != "from-config" {
		t.Errorf("got %q, want the configured value", got)
	}
}

func TestValueOrEnvironmentFallsBackToTheEnvironment(t *testing.T) {
	t.Setenv("OMADA_TEST_VALUE", "from-environment")

	got := valueOrEnvironment(types.StringNull(), "OMADA_TEST_VALUE")

	if got != "from-environment" {
		t.Errorf("got %q, want the environment value", got)
	}
}

func TestConfigWithoutASiteIsIncomplete(t *testing.T) {
	config := omada.Config{URL: "https://omada", Username: "admin", Password: "secret"}

	if isComplete(config) {
		t.Error("want a config without a site to be incomplete")
	}
}

func TestPortProfileSurvivesAModelRoundTrip(t *testing.T) {
	var diagnostics diag.Diagnostics
	original := omada.PortProfile{ID: "p1", Name: "trunk", PoE: 2, NativeNetworkID: "n1", TaggedNetworkIDs: []string{"n2"}}

	result := profileFromModel(t.Context(), modelFromProfile(original, &diagnostics), &diagnostics)

	if diagnostics.HasError() || result.TaggedNetworkIDs[0] != "n2" || len(result.UntaggedNetworkIDs) != 0 {
		t.Errorf("result = %+v, diagnostics = %v", result, diagnostics)
	}
}

func TestStaticRouteSurvivesAModelRoundTrip(t *testing.T) {
	var diagnostics diag.Diagnostics
	original := omada.StaticRoute{ID: "r1", Name: "lab", Enabled: true, Destinations: []string{"10.9.0.0/24"}, NextHop: "192.168.0.2", Metric: 5}

	result := routeFromModel(t.Context(), modelFromRoute(original, &diagnostics), &diagnostics)

	if diagnostics.HasError() || result.NextHop != "192.168.0.2" || result.Destinations[0] != "10.9.0.0/24" || result.Metric != 5 {
		t.Errorf("result = %+v, diagnostics = %v", result, diagnostics)
	}
}
