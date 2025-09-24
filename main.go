package main

import (
	"context"
	"flag"
	"log"

	"github.com/hashicorp/terraform-plugin-framework/providerserver"

	"github.com/mento/terraform-provider-stytch-b2b/internal/provider"
)

func main() {
	var debug bool

	flag.BoolVar(&debug, "debug", false, "set to true to run the provider with support for debuggers like delve")
	flag.Parse()

	opts := providerserver.ServeOpts{
		Address: "registry.terraform.io/mento/stytch-b2b",
		Debug:   debug,
	}

	if err := providerserver.Serve(context.Background(), provider.New(provider.Version), opts); err != nil {
		log.Fatal(err)
	}
}
