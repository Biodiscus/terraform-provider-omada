package main

import (
	"context"
	"flag"
	"log"

	frameworkprovider "github.com/hashicorp/terraform-plugin-framework/provider"
	"github.com/hashicorp/terraform-plugin-framework/providerserver"

	"glitter.internal.tarwelaan.nl/biodiscus/terraform-omada-provider/internal/provider"
)

const providerAddress = "tf-registry.internal.tarwelaan.nl/biodiscus/omada"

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
