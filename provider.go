package main

import (
	"context"
	"os"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/provider"
	"github.com/hashicorp/terraform-plugin-framework/provider/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

type p365Provider struct{}

func newProvider() provider.Provider { return &p365Provider{} }

type providerModel struct {
	Endpoint types.String `tfsdk:"endpoint"`
	Token    types.String `tfsdk:"token"`
}

func (p *p365Provider) Metadata(_ context.Context, _ provider.MetadataRequest, resp *provider.MetadataResponse) {
	resp.TypeName = "plantao365"
}

func (p *p365Provider) Schema(_ context.Context, _ provider.SchemaRequest, resp *provider.SchemaResponse) {
	resp.Schema = schema.Schema{Description: "Configura o Plantão365: papéis, usuários, equipes, membros e parâmetros.", Attributes: map[string]schema.Attribute{
		"endpoint": schema.StringAttribute{Optional: true, Description: "URL da API. Padrão: PLANTAO365_ENDPOINT."},
		"token":    schema.StringAttribute{Optional: true, Sensitive: true, Description: "Token de API. Padrão: PLANTAO365_TOKEN."},
	}}
}

func (p *p365Provider) Configure(ctx context.Context, req provider.ConfigureRequest, resp *provider.ConfigureResponse) {
	var m providerModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &m)...)
	if resp.Diagnostics.HasError() {
		return
	}
	endpoint, token := os.Getenv("PLANTAO365_ENDPOINT"), os.Getenv("PLANTAO365_TOKEN")
	if v := m.Endpoint.ValueString(); v != "" {
		endpoint = v
	}
	if v := m.Token.ValueString(); v != "" {
		token = v
	}
	if endpoint == "" || token == "" {
		resp.Diagnostics.AddError("Provider não configurado", "Informe endpoint e token (ou PLANTAO365_ENDPOINT e PLANTAO365_TOKEN).")
		return
	}
	c := newClient(endpoint, token)
	resp.ResourceData = c
	resp.DataSourceData = c
}

func (p *p365Provider) Resources(context.Context) []func() resource.Resource {
	return []func() resource.Resource{
		newRoleResource, newTeamResource, newUserResource, newTeamMemberResource,
		newTeamParametersResource, newAuditRetentionResource,
	}
}

func (p *p365Provider) DataSources(context.Context) []func() datasource.DataSource {
	return []func() datasource.DataSource{newRoleDataSource, newPermissionsDataSource}
}

// base guarda o client entregue pelo provider aos resources.
type base struct{ c *client }

func (b *base) Configure(_ context.Context, req resource.ConfigureRequest, _ *resource.ConfigureResponse) {
	if c, ok := req.ProviderData.(*client); ok {
		b.c = c
	}
}
