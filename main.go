// Command terraform-provider-virtaxinstall is the Terraform and OpenTofu
// provider virtaxinstall, the Virtax installer's. It has one data source,
// virtaxinstall_cluster_config, which renders a Virtax cluster file from the
// cluster file's own settings, written as HCL under the file's own names. It
// reaches no host and no API and keeps nothing. README.md says how to build
// it and use it, and docs/ is its reference, written from the provider's own
// table by go run ./internal/tools/reference.
package main

import (
	"context"
	"flag"
	"log"

	"github.com/hashicorp/terraform-plugin-framework/providerserver"

	"github.com/boxd-sh/terraform-provider-virtaxinstall/internal/provider"
)

var version = "dev"

func main() {
	var debug bool
	flag.BoolVar(&debug, "debug", false, "run the provider with support for debuggers")
	flag.Parse()

	err := providerserver.Serve(context.Background(), provider.New(version), providerserver.ServeOpts{
		Address:         "registry.terraform.io/boxd-sh/virtaxinstall",
		Debug:           debug,
		ProtocolVersion: 6,
	})
	if err != nil {
		log.Fatal(err.Error())
	}
}
