package provider

import (
	"context"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/provider"
)

func TestSchemaIsValid(t *testing.T) {
	omada := New("test")
	request := provider.SchemaRequest{}
	response := &provider.SchemaResponse{}

	omada.Schema(context.Background(), request, response)

	diagnostics := response.Schema.ValidateImplementation(context.Background())
	if diagnostics.HasError() {
		t.Fatalf("invalid provider schema: %v", diagnostics)
	}
}
