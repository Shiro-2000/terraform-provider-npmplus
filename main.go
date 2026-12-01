package main

import (
	"context"
	"flag"
	"log"

	"github.com/Shiro-2000/terraform-provider-npmplus/internal/provider"
	"github.com/hashicorp/terraform-plugin-framework/providerserver"
)

// Generate docs/ from the provider schema and examples/.
//go:generate go tool tfplugindocs generate -provider-name npmplus

var version = "dev"

func main() {
	var debug bool
	flag.BoolVar(&debug, "debug", false, "run the provider with support for debuggers")
	flag.Parse()

	err := providerserver.Serve(context.Background(), provider.New(version), providerserver.ServeOpts{
		Address: "registry.terraform.io/shiro-2000/npmplus",
		Debug:   debug,
	})
	if err != nil {
		log.Fatal(err)
	}
}
