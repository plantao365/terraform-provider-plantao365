package main

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	dschema "github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/boolplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringdefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

type roleAPI struct {
	ID          string   `json:"id,omitempty"`
	Name        string   `json:"name"`
	Description string   `json:"description"`
	Permissions []string `json:"permissions"`
	IsDefault   *bool    `json:"isDefault,omitempty"`
}

type roleModel struct {
	ID          types.String `tfsdk:"id"`
	Name        types.String `tfsdk:"name"`
	Description types.String `tfsdk:"description"`
	Permissions types.Set    `tfsdk:"permissions"`
	IsDefault   types.Bool   `tfsdk:"is_default"`
}

func (m *roleModel) from(ctx context.Context, r roleAPI) diag.Diagnostics {
	perms, diags := types.SetValueFrom(ctx, types.StringType, append([]string{}, r.Permissions...))
	m.ID = types.StringValue(r.ID)
	m.Name = types.StringValue(r.Name)
	m.Description = types.StringValue(r.Description)
	m.Permissions = perms
	m.IsDefault = types.BoolValue(r.IsDefault != nil && *r.IsDefault)
	return diags
}

func (m roleModel) input(ctx context.Context) (roleAPI, diag.Diagnostics) {
	in := roleAPI{Name: m.Name.ValueString(), Description: m.Description.ValueString(), Permissions: []string{}}
	diags := m.Permissions.ElementsAs(ctx, &in.Permissions, false)
	if !m.IsDefault.IsNull() && !m.IsDefault.IsUnknown() {
		in.IsDefault = m.IsDefault.ValueBoolPointer()
	}
	return in, diags
}

type roleResource struct{ base }

func newRoleResource() resource.Resource { return &roleResource{} }

func (r *roleResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_role"
}

func (r *roleResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{Description: "Papel e as permissões que ele concede.", Attributes: map[string]schema.Attribute{
		"id":   idAttribute(),
		"name": schema.StringAttribute{Required: true, Description: "Nome do papel, até 100 caracteres. Único, sem diferenciar maiúsculas."},
		"description": schema.StringAttribute{Optional: true, Computed: true, Default: stringdefault.StaticString(""),
			Description: "Descrição, até 500 caracteres. Padrão: vazia."},
		"permissions": schema.SetAttribute{Required: true, ElementType: types.StringType,
			Description: "Chaves das permissões concedidas (ex.: `schedule:view`). O catálogo ativo está no data source `plantao365_permissions`."},
		"is_default": schema.BoolAttribute{Optional: true, Computed: true,
			Description:   "Papel padrão, aplicado a quem não tem papel na equipe. Sempre há exatamente um: defina `true` em outro papel para trocar; `false` no padrão atual é recusado. Omitido, não muda.",
			PlanModifiers: []planmodifier.Bool{boolplanmodifier.UseStateForUnknown()}},
	}}
}

func idAttribute() schema.StringAttribute {
	return schema.StringAttribute{Computed: true, Description: "Id gerado pela aplicação.",
		PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()}}
}

func (r *roleResource) save(ctx context.Context, method, path string, m *roleModel, diags *diag.Diagnostics) {
	in, d := m.input(ctx)
	diags.Append(d...)
	var out roleAPI
	if err := r.c.do(ctx, method, path, "", in, &out); err != nil {
		diags.AddError("Falha ao salvar papel", err.Error())
		return
	}
	diags.Append(m.from(ctx, out)...)
}

func (r *roleResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var m roleModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &m)...)
	if resp.Diagnostics.HasError() {
		return
	}
	r.save(ctx, "POST", "/api/roles", &m, &resp.Diagnostics)
	if !resp.Diagnostics.HasError() {
		resp.Diagnostics.Append(resp.State.Set(ctx, m)...)
	}
}

func (r *roleResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var m roleModel
	resp.Diagnostics.Append(req.State.Get(ctx, &m)...)
	var out roleAPI
	err := r.c.do(ctx, "GET", "/api/roles/"+m.ID.ValueString(), "", nil, &out)
	if notFound(err) {
		resp.State.RemoveResource(ctx)
		return
	}
	if err != nil {
		resp.Diagnostics.AddError("Falha ao ler papel", err.Error())
		return
	}
	resp.Diagnostics.Append(m.from(ctx, out)...)
	resp.Diagnostics.Append(resp.State.Set(ctx, m)...)
}

func (r *roleResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var m roleModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &m)...)
	if resp.Diagnostics.HasError() {
		return
	}
	r.save(ctx, "PUT", "/api/roles/"+m.ID.ValueString(), &m, &resp.Diagnostics)
	if !resp.Diagnostics.HasError() {
		resp.Diagnostics.Append(resp.State.Set(ctx, m)...)
	}
}

func (r *roleResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var m roleModel
	resp.Diagnostics.Append(req.State.Get(ctx, &m)...)
	if err := r.c.do(ctx, "DELETE", "/api/roles/"+m.ID.ValueString(), "", nil, nil); err != nil && !notFound(err) {
		resp.Diagnostics.AddError("Falha ao excluir papel", err.Error())
	}
}

func (r *roleResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}

// Data source: papel existente pelo nome (ex.: "Gestor", "Membro").
type roleDataSource struct{ c *client }

func newRoleDataSource() datasource.DataSource { return &roleDataSource{} }

func (d *roleDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_role"
}

func (d *roleDataSource) Configure(_ context.Context, req datasource.ConfigureRequest, _ *datasource.ConfigureResponse) {
	if c, ok := req.ProviderData.(*client); ok {
		d.c = c
	}
}

func (d *roleDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = dschema.Schema{Description: "Consulta um papel existente pelo nome (ex.: `Gestor`, `Membro`).", Attributes: map[string]dschema.Attribute{
		"name":        dschema.StringAttribute{Required: true, Description: "Nome exato do papel, diferenciando maiúsculas."},
		"id":          dschema.StringAttribute{Computed: true, Description: "Id do papel."},
		"description": dschema.StringAttribute{Computed: true, Description: "Descrição do papel."},
		"permissions": dschema.SetAttribute{Computed: true, ElementType: types.StringType, Description: "Chaves das permissões concedidas."},
		"is_default":  dschema.BoolAttribute{Computed: true, Description: "Indica se é o papel padrão."},
	}}
}

func (d *roleDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var m roleModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &m)...)
	var roles []roleAPI
	if err := d.c.do(ctx, "GET", "/api/roles", "", nil, &roles); err != nil {
		resp.Diagnostics.AddError("Falha ao listar papéis", err.Error())
		return
	}
	for _, r := range roles {
		if r.Name == m.Name.ValueString() {
			resp.Diagnostics.Append(m.from(ctx, r)...)
			resp.Diagnostics.Append(resp.State.Set(ctx, m)...)
			return
		}
	}
	resp.Diagnostics.AddError("Papel não encontrado", m.Name.ValueString())
}

// Data source: catálogo de permissões ativas.
type permissionsDataSource struct{ c *client }

func newPermissionsDataSource() datasource.DataSource { return &permissionsDataSource{} }

func (d *permissionsDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_permissions"
}

func (d *permissionsDataSource) Configure(_ context.Context, req datasource.ConfigureRequest, _ *datasource.ConfigureResponse) {
	if c, ok := req.ProviderData.(*client); ok {
		d.c = c
	}
}

func (d *permissionsDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = dschema.Schema{Description: "Catálogo de permissões ativas, do core e dos plugins.", Attributes: map[string]dschema.Attribute{
		"keys": dschema.SetAttribute{Computed: true, ElementType: types.StringType, Description: "Chaves das permissões, para usar em `plantao365_role.permissions`."},
	}}
}

func (d *permissionsDataSource) Read(ctx context.Context, _ datasource.ReadRequest, resp *datasource.ReadResponse) {
	var groups []struct {
		Resources []struct {
			Permissions []struct {
				Key string `json:"key"`
			} `json:"permissions"`
		} `json:"resources"`
	}
	if err := d.c.do(ctx, "GET", "/api/permissions", "", nil, &groups); err != nil {
		resp.Diagnostics.AddError("Falha ao listar permissões", err.Error())
		return
	}
	keys := []string{}
	for _, g := range groups {
		for _, r := range g.Resources {
			for _, p := range r.Permissions {
				keys = append(keys, p.Key)
			}
		}
	}
	set, diags := types.SetValueFrom(ctx, types.StringType, keys)
	resp.Diagnostics.Append(diags...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("keys"), set)...)
}
