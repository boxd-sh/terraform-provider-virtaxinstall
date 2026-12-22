package provider

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/function"
	"github.com/hashicorp/terraform-plugin-framework/provider"
	"github.com/hashicorp/terraform-plugin-framework/provider/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource"
)

var _ provider.Provider = (*virtaxProvider)(nil)

type virtaxProvider struct {
	version string
}

// New makes the provider, which takes no settings of its own.
func New(version string) func() provider.Provider {
	return func() provider.Provider {
		return &virtaxProvider{version: version}
	}
}

func (p *virtaxProvider) Metadata(_ context.Context, _ provider.MetadataRequest, resp *provider.MetadataResponse) {
	resp.TypeName = "virtaxinstall"
	resp.Version = p.version
}

const providerDoc = "The virtaxinstall provider renders the cluster file of the Virtax installer from a Terraform or OpenTofu stack. It takes no settings, reaches no host and no API, and keeps nothing."

func (p *virtaxProvider) Schema(_ context.Context, _ provider.SchemaRequest, resp *provider.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: providerDoc,
	}
}

func (p *virtaxProvider) Configure(_ context.Context, _ provider.ConfigureRequest, _ *provider.ConfigureResponse) {
}

func (p *virtaxProvider) DataSources(_ context.Context) []func() datasource.DataSource {
	return []func() datasource.DataSource{newClusterConfig}
}

func (p *virtaxProvider) Resources(_ context.Context) []func() resource.Resource {
	return nil
}

func (p *virtaxProvider) Functions(_ context.Context) []func() function.Function {
	return nil
}
