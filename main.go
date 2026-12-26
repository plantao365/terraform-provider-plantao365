// Provider Terraform do Plantão365.
package main

import (
	"context"
	"log"

	"github.com/hashicorp/terraform-plugin-framework/providerserver"
)

func main() {
	err := providerserver.Serve(context.Background(), newProvider, providerserver.ServeOpts{
		Address: "registry.terraform.io/plantao365/plantao365",
	})
	if err != nil {
		log.Fatal(err)
	}
}
