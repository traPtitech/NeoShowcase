package main

import (
	"context"
	"flag"
	"log"

	"github.com/hashicorp/terraform-plugin-framework/providerserver"

	"github.com/traPtitech/neoshowcase/pkg/infrastructure/terraform"
)

var version = "dev"

func main() {
	var debug bool
	flag.BoolVar(&debug, "debug", false, "run the provider with debugger support")
	flag.Parse()

	err := providerserver.Serve(context.Background(), terraform.New(version), providerserver.ServeOpts{
		Address: "registry.terraform.io/traptitech/neoshowcase",
		Debug:   debug,
	})
	if err != nil {
		log.Fatal(err)
	}
}
