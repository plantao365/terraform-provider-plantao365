package main

import (
	"context"
	"strings"

	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/boolplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

type memberAPI struct {
	ID                     string  `json:"id"`
	RoleID                 string  `json:"roleId"`
	ParticipatesInRotation bool    `json:"participatesInRotation"`
	Status                 string  `json:"status"`
	JoinedAt               *string `json:"joinedAt"`
}

type memberModel struct {
	ID       types.String `tfsdk:"id"`
	TeamID   types.String `tfsdk:"team_id"`
	UserID   types.String `tfsdk:"user_id"`
	RoleID   types.String `tfsdk:"role_id"`
	Rotation types.Bool   `tfsdk:"participates_in_rotation"`
	JoinedAt types.String `tfsdk:"joined_at"`
	Status   types.String `tfsdk:"status"`
}

func (m *memberModel) from(a memberAPI) {
	m.ID = types.StringValue(m.TeamID.ValueString() + "/" + a.ID)
	m.UserID = types.StringValue(a.ID)
	m.RoleID = types.StringValue(a.RoleID)
	m.Rotation = types.BoolValue(a.ParticipatesInRotation)
	m.JoinedAt = types.StringPointerValue(a.JoinedAt)
	m.Status = types.StringValue(a.Status)
}

type teamMemberResource struct{ base }

func newTeamMemberResource() resource.Resource { return &teamMemberResource{} }

func (r *teamMemberResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_team_member"
}

func (r *teamMemberResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	keep := []planmodifier.String{stringplanmodifier.UseStateForUnknown()}
	replace := []planmodifier.String{stringplanmodifier.RequiresReplace()}
	resp.Schema = schema.Schema{
		Description: "Vínculo de uma pessoa a uma equipe. Vínculo novo nasce como convite pendente.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{Computed: true, PlanModifiers: keep, Description: "`<team_id>/<user_id>`."},
			"team_id": schema.StringAttribute{Required: true, PlanModifiers: replace,
				Description: "Id da equipe. Mudar recria o vínculo."},
			"user_id": schema.StringAttribute{Required: true, PlanModifiers: replace,
				Description: "Id do usuário. Mudar recria o vínculo."},
			"role_id": schema.StringAttribute{Optional: true, Computed: true, PlanModifiers: keep,
				Description: "Id do papel na equipe. Omitido em um vínculo novo, usa o papel de membro."},
			"participates_in_rotation": schema.BoolAttribute{Optional: true, Computed: true,
				Description:   "Se a pessoa entra no rodízio da escala. Padrão: `true`. Tirar quem tem plantão publicado deve ser feito pela tela.",
				PlanModifiers: []planmodifier.Bool{boolplanmodifier.UseStateForUnknown()}},
			"joined_at": schema.StringAttribute{Optional: true, Computed: true, PlanModifiers: keep, Description: "Data de ingresso na equipe, no formato AAAA-MM-DD. Omitida em um vínculo novo, é a data de hoje."},
			// Muda fora do Terraform (a pessoa aceita ou recusa).
			"status": schema.StringAttribute{Computed: true,
				Description: "Situação do convite (ex.: `pending`, `accepted`). Muda fora do Terraform, quando a pessoa responde."},
		},
	}
}

func (r *teamMemberResource) put(ctx context.Context, m *memberModel, diags *diag.Diagnostics) {
	body := map[string]any{}
	if !m.RoleID.IsNull() && !m.RoleID.IsUnknown() {
		body["roleId"] = m.RoleID.ValueString()
	}
	if !m.Rotation.IsNull() && !m.Rotation.IsUnknown() {
		body["participatesInRotation"] = m.Rotation.ValueBool()
	}
	if !m.JoinedAt.IsNull() && !m.JoinedAt.IsUnknown() {
		body["joinedAt"] = m.JoinedAt.ValueString()
	}
	var out memberAPI
	url := "/api/teams/" + m.TeamID.ValueString() + "/members/" + m.UserID.ValueString()
	if err := r.c.do(ctx, "PUT", url, "", body, &out); err != nil {
		diags.AddError("Falha ao salvar membro da equipe", err.Error())
		return
	}
	m.from(out)
}

func (r *teamMemberResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var m memberModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &m)...)
	if resp.Diagnostics.HasError() {
		return
	}
	r.put(ctx, &m, &resp.Diagnostics)
	if !resp.Diagnostics.HasError() {
		resp.Diagnostics.Append(resp.State.Set(ctx, m)...)
	}
}

func (r *teamMemberResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var m memberModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &m)...)
	if resp.Diagnostics.HasError() {
		return
	}
	r.put(ctx, &m, &resp.Diagnostics)
	if !resp.Diagnostics.HasError() {
		resp.Diagnostics.Append(resp.State.Set(ctx, m)...)
	}
}

func (r *teamMemberResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var m memberModel
	resp.Diagnostics.Append(req.State.Get(ctx, &m)...)
	var members []memberAPI
	err := r.c.do(ctx, "GET", "/api/teams/"+m.TeamID.ValueString()+"/members", "", nil, &members)
	if err != nil && !notFound(err) {
		resp.Diagnostics.AddError("Falha ao listar membros", err.Error())
		return
	}
	for _, a := range members {
		if a.ID == m.UserID.ValueString() {
			m.from(a)
			resp.Diagnostics.Append(resp.State.Set(ctx, m)...)
			return
		}
	}
	resp.State.RemoveResource(ctx)
}

func (r *teamMemberResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var m memberModel
	resp.Diagnostics.Append(req.State.Get(ctx, &m)...)
	url := "/api/teams/" + m.TeamID.ValueString() + "/members/" + m.UserID.ValueString()
	if err := r.c.do(ctx, "DELETE", url, "", nil, nil); err != nil && !notFound(err) {
		resp.Diagnostics.AddError("Falha ao desvincular membro", err.Error())
	}
}

func (r *teamMemberResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	team, user, ok := strings.Cut(req.ID, "/")
	if !ok {
		resp.Diagnostics.AddError("ID inválido", "Use <team_id>/<user_id>.")
		return
	}
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), req.ID)...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("team_id"), team)...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("user_id"), user)...)
}
