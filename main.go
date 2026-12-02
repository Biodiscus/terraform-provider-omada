package main

import (
	"context"
	"flag"
	"log"

	frameworkprovider "github.com/hashicorp/terraform-plugin-framework/provider"
	"github.com/hashicorp/terraform-plugin-framework/providerserver"

	"github.com/Biodiscus/terraform-provider-omada/internal/provider"
)

//go:generate go run github.com/hashicorp/terraform-plugin-docs/cmd/tfplugindocs@v0.25.0 generate --provider-name omada

const providerAddress = "registry.terraform.io/biodiscus/omada"

func main() {
	var isDebugMode bool
	flag.BoolVar(&isDebugMode, "debug", false, "run the provider with support for debuggers")
	flag.Parse()

	options := providerserver.ServeOpts{
		Address: providerAddress,
		Debug:   isDebugMode,
	}

	err := providerserver.Serve(context.Background(), func() frameworkprovider.Provider { return provider.New("dev") }, options)
	if err != nil {
		log.Fatalf("serve provider: %v", err)
	}
}
