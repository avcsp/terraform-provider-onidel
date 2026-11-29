package main

import (
	"context"
	"log"

	"github.com/hashicorp/terraform-plugin-framework/providerserver"

	"github.com/avcsp/terraform-provider-onidel/internal/provider"
)

var version = "dev"

func main() {
	err := providerserver.Serve(context.Background(), provider.New(version), providerserver.ServeOpts{
		Address: "registry.terraform.io/avcsp/terraform-provider-onidel",
	})
	if err != nil {
		log.Fatal(err.Error())
	}
}
