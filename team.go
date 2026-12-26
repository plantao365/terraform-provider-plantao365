package main

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

type teamAPI struct {
	ID           string  `json:"id,omitempty"`
	Name         string  `json:"name"`
	DashboardURL *string `json:"dashboardUrl"`
	Avatar       *string `json:"avatar"`
}

type teamModel struct {
	ID           types.String `tfsdk:"id"`
	Name         types.String `tfsdk:"name"`
	DashboardURL types.String `tfsdk:"dashboard_url"`
	Avatar       types.String `tfsdk:"avatar"`
}

func (m *teamModel) from(t teamAPI) {
	m.ID = types.StringValue(t.ID)
	m.Name = types.StringValue(t.Name)
	m.DashboardURL = types.StringPointerValue(t.DashboardURL)
	m.Avatar = types.StringPointerValue(t.Avatar)
}

func (m teamModel) input() teamAPI {
	return teamAPI{Name: m.Name.ValueString(), DashboardURL: m.DashboardURL.ValueStringPointer(), Avatar: m.Avatar.ValueStringPointer()}
}

type teamResource struct{ base }

func newTeamResource() resource.Resource { return &teamResource{} }

func (r *teamResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_team"
}

func (r *teamResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{Description: "Equipe. A API recusa excluir a equipe principal e equipes com escalas.", Attributes: map[string]schema.Attribute{
		"id":            idAttribute(),
		"name":          schema.StringAttribute{Required: true, Description: "Nome único da equipe, até 100 caracteres."},
		"dashboard_url": schema.StringAttribute{Optional: true, Description: "URL http(s) do painel da equipe, até 500 caracteres."},
		"avatar":        schema.StringAttribute{Optional: true, Description: "Avatar curto, como um emoji, até 16 caracteres."},
	}}
}

func (r *teamResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var m teamModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &m)...)
	if resp.Diagnostics.HasError() {
		return
	}
	var out teamAPI
	if err := r.c.do(ctx, "POST", "/api/teams", "", m.input(), &out); err != nil {
		resp.Diagnostics.AddError("Falha ao criar equipe", err.Error())
		return
	}
	m.from(out)
	resp.Diagnostics.Append(resp.State.Set(ctx, m)...)
}

func (r *teamResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var m teamModel
	resp.Diagnostics.Append(req.State.Get(ctx, &m)...)
	var teams []teamAPI
	if err := r.c.do(ctx, "GET", "/api/teams", "", nil, &teams); err != nil {
		resp.Diagnostics.AddError("Falha ao listar equipes", err.Error())
		return
	}
	for _, t := range teams {
		if t.ID == m.ID.ValueString() {
			m.from(t)
			resp.Diagnostics.Append(resp.State.Set(ctx, m)...)
			return
		}
	}
	resp.State.RemoveResource(ctx)
}

func (r *teamResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var m teamModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &m)...)
	if resp.Diagnostics.HasError() {
		return
	}
	var out teamAPI
	if err := r.c.do(ctx, "PATCH", "/api/teams/"+m.ID.ValueString(), "", m.input(), &out); err != nil {
		resp.Diagnostics.AddError("Falha ao alterar equipe", err.Error())
		return
	}
	m.from(out)
	resp.Diagnostics.Append(resp.State.Set(ctx, m)...)
}

func (r *teamResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var m teamModel
	resp.Diagnostics.Append(req.State.Get(ctx, &m)...)
	if err := r.c.do(ctx, "DELETE", "/api/teams/"+m.ID.ValueString(), "", nil, nil); err != nil && !notFound(err) {
		resp.Diagnostics.AddError("Falha ao excluir equipe", err.Error())
	}
}

func (r *teamResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}
