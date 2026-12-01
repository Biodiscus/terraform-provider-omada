package provider

import (
	"context"
	"errors"
	"strings"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"glitter.internal.tarwelaan.nl/biodiscus/terraform-omada-provider/internal/omada"
)

// configureAPI turns the provider's client into the small interface a resource needs.
func configureAPI[API any](providerData any, diagnostics *diag.Diagnostics) (API, bool) {
	var api API
	if providerData == nil {
		return api, false
	}
	api, isExpectedType := providerData.(API)
	if !isExpectedType {
		diagnostics.AddError("Unexpected provider data", "The provider passed data of an unexpected type to the resource.")
	}
	return api, isExpectedType
}

func isNotFound(err error) bool {
	return errors.Is(err, omada.ErrNotFound)
}

func stringsFromSet(ctx context.Context, set types.Set, diagnostics *diag.Diagnostics) []string {
	var values []string
	diagnostics.Append(set.ElementsAs(ctx, &values, false)...)
	return values
}

func setFromStrings(values []string, diagnostics *diag.Diagnostics) types.Set {
	if values == nil {
		values = []string{}
	}
	set, diags := types.SetValueFrom(context.Background(), types.StringType, values)
	diagnostics.Append(diags...)
	return set
}

func emptyStringSet() types.Set {
	return types.SetValueMust(types.StringType, []attr.Value{})
}

func stringOrNull(value string) types.String {
	if value == "" {
		return types.StringNull()
	}
	return types.StringValue(value)
}

// resourceState is the part of tfsdk.State that Create, Read and Update responses share.
type resourceState interface {
	Set(ctx context.Context, val interface{}) diag.Diagnostics
}

func splitImportID(importID string) (string, string, bool) {
	first, second, hasSeparator := strings.Cut(importID, "/")
	return first, second, hasSeparator && first != "" && second != ""
}
