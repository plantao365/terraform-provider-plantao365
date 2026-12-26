package main

import (
	"context"
	"strings"

	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/booldefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

type userAPI struct {
	ID     string  `json:"id"`
	Name   string  `json:"name"`
	Email  string  `json:"email"`
	Active bool    `json:"active"`
	RoleID *string `json:"roleId"`
}

type userModel struct {
	ID     types.String `tfsdk:"id"`
	Name   types.String `tfsdk:"name"`
	Email  types.String `tfsdk:"email"`
	Active types.Bool   `tfsdk:"active"`
	RoleID types.String `tfsdk:"role_id"`
}

func (m *userModel) from(u userAPI) {
	m.ID = types.StringValue(u.ID)
	m.Name = types.StringValue(u.Name)
	m.Email = types.StringValue(u.Email)
	m.Active = types.BoolValue(u.Active)
	m.RoleID = types.StringPointerValue(u.RoleID)
}

type userResource struct{ base }

func newUserResource() resource.Resource { return &userResource{} }

func (r *userResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_user"
}

func (r *userResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Pessoa cadastrada. A API não exclui usuários: destroy apenas desativa.",
		Attributes: map[string]schema.Attribute{
			"id":   idAttribute(),
			"name": schema.StringAttribute{Required: true, Description: "Nome da pessoa, até 200 caracteres."},
			"email": schema.StringAttribute{Required: true, Description: "E-mail em letras minúsculas. Mudar recria o recurso.",
				PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()}},
			"active": schema.BoolAttribute{Optional: true, Computed: true, Default: booldefault.StaticBool(true),
				Description: "Se o usuário está ativo. Padrão: `true`."},
			// Sem UseStateForUnknown: a API troca o papel global sozinha conforme os vínculos.
			"role_id": schema.StringAttribute{Optional: true, Computed: true, Description: "Id do papel global. A aplicação pode trocá-lo conforme os vínculos com equipes."},
		},
	}
}

func (r *userResource) find(ctx context.Context, match func(userAPI) bool) (*userAPI, error) {
	var users []userAPI
	if err := r.c.do(ctx, "GET", "/api/users", "", nil, &users); err != nil {
		return nil, err
	}
	for _, u := range users {
		if match(u) {
			return &u, nil
		}
	}
	return nil, nil
}

func (r *userResource) patch(ctx context.Context, m *userModel, diags *diag.Diagnostics) {
	body := map[string]any{"name": m.Name.ValueString(), "active": m.Active.ValueBool()}
	if !m.RoleID.IsNull() && !m.RoleID.IsUnknown() {
		body["roleId"] = m.RoleID.ValueString()
	}
	var out userAPI
	if err := r.c.do(ctx, "PATCH", "/api/users/"+m.ID.ValueString(), "", body, &out); err != nil {
		diags.AddError("Falha ao alterar usuário", err.Error())
		return
	}
	m.from(out)
}

func (r *userResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var m userModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &m)...)
	if resp.Diagnostics.HasError() {
		return
	}
	email := m.Email.ValueString()
	if email != strings.ToLower(email) {
		resp.Diagnostics.AddAttributeError(path.Root("email"), "E-mail inválido", "Use letras minúsculas.")
		return
	}
	existing, err := r.find(ctx, func(u userAPI) bool { return u.Email == email })
	if err != nil {
		resp.Diagnostics.AddError("Falha ao listar usuários", err.Error())
		return
	}
	switch {
	case existing == nil:
		var out userAPI
		if err := r.c.do(ctx, "POST", "/api/users", "", map[string]string{"name": m.Name.ValueString(), "email": email}, &out); err != nil {
			resp.Diagnostics.AddError("Falha ao cadastrar usuário", err.Error())
			return
		}
		m.ID = types.StringValue(out.ID)
	case existing.Active:
		resp.Diagnostics.AddError("Usuário já existe", "Importe com: terraform import <endereço> "+email)
		return
	default: // desativado (por exemplo, por um destroy anterior): reativa
		m.ID = types.StringValue(existing.ID)
	}
	// O cadastro já existe: grava o id antes do PATCH para não perder o registro se ele falhar.
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), m.ID)...)
	r.patch(ctx, &m, &resp.Diagnostics)
	if !resp.Diagnostics.HasError() {
		resp.Diagnostics.Append(resp.State.Set(ctx, m)...)
	}
}

func (r *userResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var m userModel
	resp.Diagnostics.Append(req.State.Get(ctx, &m)...)
	id := m.ID.ValueString()
	// O import aceita o id ou o e-mail.
	u, err := r.find(ctx, func(u userAPI) bool { return u.ID == id || u.Email == id })
	if err != nil {
		resp.Diagnostics.AddError("Falha ao listar usuários", err.Error())
		return
	}
	if u == nil {
		resp.State.RemoveResource(ctx)
		return
	}
	m.from(*u)
	resp.Diagnostics.Append(resp.State.Set(ctx, m)...)
}

func (r *userResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var m userModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &m)...)
	if resp.Diagnostics.HasError() {
		return
	}
	r.patch(ctx, &m, &resp.Diagnostics)
	if !resp.Diagnostics.HasError() {
		resp.Diagnostics.Append(resp.State.Set(ctx, m)...)
	}
}

func (r *userResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var m userModel
	resp.Diagnostics.Append(req.State.Get(ctx, &m)...)
	body := map[string]any{"active": false, "roleId": nil}
	if err := r.c.do(ctx, "PATCH", "/api/users/"+m.ID.ValueString(), "", body, nil); err != nil && !notFound(err) {
		resp.Diagnostics.AddError("Falha ao desativar usuário", err.Error())
	}
}

func (r *userResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}
