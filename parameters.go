package main

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/boolplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/int64planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

type parametersAPI struct {
	AllowConsecutiveShifts *bool  `json:"allowConsecutiveShifts,omitempty"`
	IncludePendingMembers  *bool  `json:"includePendingMembers,omitempty"`
	GenerationWindowDays   *int64 `json:"generationWindowDays,omitempty"`
}

type parametersModel struct {
	TeamID      types.String `tfsdk:"team_id"`
	Consecutive types.Bool   `tfsdk:"allow_consecutive_shifts"`
	Pending     types.Bool   `tfsdk:"include_pending_members"`
	Window      types.Int64  `tfsdk:"generation_window_days"`
}

func (m *parametersModel) from(p parametersAPI) {
	m.Consecutive = types.BoolPointerValue(p.AllowConsecutiveShifts)
	m.Pending = types.BoolPointerValue(p.IncludePendingMembers)
	m.Window = types.Int64PointerValue(p.GenerationWindowDays)
}

type teamParametersResource struct{ base }

func newTeamParametersResource() resource.Resource { return &teamParametersResource{} }

func (r *teamParametersResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_team_parameters"
}

func (r *teamParametersResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	flag := func(description string) schema.BoolAttribute {
		return schema.BoolAttribute{Optional: true, Computed: true, Description: description,
			PlanModifiers: []planmodifier.Bool{boolplanmodifier.UseStateForUnknown()}}
	}
	resp.Schema = schema.Schema{
		Description: "Parâmetros da equipe. Atributo omitido mantém o valor atual da aplicação. `destroy` só remove do estado; os valores ficam na aplicação.",
		Attributes: map[string]schema.Attribute{
			"team_id": schema.StringAttribute{Required: true, Description: "Id da equipe.",
				PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()}},
			"allow_consecutive_shifts": flag("Se `false`, a mesma pessoa não é escalada em dois dias seguidos. Padrão da aplicação: `true`."),
			"include_pending_members":  flag("Se `true`, quem ainda não aceitou o convite entra na geração da escala. Padrão da aplicação: `false`."),
			"generation_window_days": schema.Int64Attribute{Optional: true, Computed: true,
				Description:   "A escala só pode ser gerada até hoje + N dias. De 1 a 365. Padrão da aplicação: 30.",
				PlanModifiers: []planmodifier.Int64{int64planmodifier.UseStateForUnknown()}},
		},
	}
}

func (r *teamParametersResource) put(ctx context.Context, m *parametersModel, diags *diag.Diagnostics) {
	in := parametersAPI{}
	if !m.Consecutive.IsUnknown() {
		in.AllowConsecutiveShifts = m.Consecutive.ValueBoolPointer()
	}
	if !m.Pending.IsUnknown() {
		in.IncludePendingMembers = m.Pending.ValueBoolPointer()
	}
	if !m.Window.IsUnknown() {
		in.GenerationWindowDays = m.Window.ValueInt64Pointer()
	}
	var out parametersAPI
	method, body := "PUT", any(in)
	// A API recusa PUT vazio: sem nenhum valor configurado, só lê os atuais.
	if in == (parametersAPI{}) {
		method, body = "GET", nil
	}
	if err := r.c.do(ctx, method, "/api/parameters", m.TeamID.ValueString(), body, &out); err != nil {
		diags.AddError("Falha ao salvar parâmetros", err.Error())
		return
	}
	m.from(out)
}

func (r *teamParametersResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var m parametersModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &m)...)
	if resp.Diagnostics.HasError() {
		return
	}
	r.put(ctx, &m, &resp.Diagnostics)
	if !resp.Diagnostics.HasError() {
		resp.Diagnostics.Append(resp.State.Set(ctx, m)...)
	}
}

func (r *teamParametersResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var m parametersModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &m)...)
	if resp.Diagnostics.HasError() {
		return
	}
	r.put(ctx, &m, &resp.Diagnostics)
	if !resp.Diagnostics.HasError() {
		resp.Diagnostics.Append(resp.State.Set(ctx, m)...)
	}
}

func (r *teamParametersResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var m parametersModel
	resp.Diagnostics.Append(req.State.Get(ctx, &m)...)
	var out parametersAPI
	err := r.c.do(ctx, "GET", "/api/parameters", m.TeamID.ValueString(), nil, &out)
	if notFound(err) {
		resp.State.RemoveResource(ctx)
		return
	}
	if err != nil {
		resp.Diagnostics.AddError("Falha ao ler parâmetros", err.Error())
		return
	}
	m.from(out)
	resp.Diagnostics.Append(resp.State.Set(ctx, m)...)
}

func (r *teamParametersResource) Delete(context.Context, resource.DeleteRequest, *resource.DeleteResponse) {
}

func (r *teamParametersResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("team_id"), req, resp)
}

type retentionModel struct {
	Days types.Int64 `tfsdk:"days"`
}

type retentionAPI struct {
	Days int64 `json:"days"`
}

// Retenção da auditoria: configuração única e global.
type auditRetentionResource struct{ base }

func newAuditRetentionResource() resource.Resource { return &auditRetentionResource{} }

func (r *auditRetentionResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_audit_retention"
}

func (r *auditRetentionResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Retenção da auditoria. Configuração única e global: declare no máximo uma. `destroy` só remove do estado.",
		Attributes: map[string]schema.Attribute{"days": schema.Int64Attribute{Required: true,
			Description: "Dias de retenção, de 1 a 365. O padrão da aplicação é 90."}},
	}
}

func (r *auditRetentionResource) put(ctx context.Context, m retentionModel, diags *diag.Diagnostics) {
	if err := r.c.do(ctx, "PUT", "/api/parameters/audit-retention", "", retentionAPI{m.Days.ValueInt64()}, nil); err != nil {
		diags.AddError("Falha ao salvar a retenção", err.Error())
	}
}

func (r *auditRetentionResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var m retentionModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &m)...)
	if resp.Diagnostics.HasError() {
		return
	}
	r.put(ctx, m, &resp.Diagnostics)
	if !resp.Diagnostics.HasError() {
		resp.Diagnostics.Append(resp.State.Set(ctx, m)...)
	}
}

func (r *auditRetentionResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var m retentionModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &m)...)
	if resp.Diagnostics.HasError() {
		return
	}
	r.put(ctx, m, &resp.Diagnostics)
	if !resp.Diagnostics.HasError() {
		resp.Diagnostics.Append(resp.State.Set(ctx, m)...)
	}
}

func (r *auditRetentionResource) Read(ctx context.Context, _ resource.ReadRequest, resp *resource.ReadResponse) {
	var out retentionAPI
	if err := r.c.do(ctx, "GET", "/api/parameters/audit-retention", "", nil, &out); err != nil {
		resp.Diagnostics.AddError("Falha ao ler a retenção", err.Error())
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, retentionModel{types.Int64Value(out.Days)})...)
}

func (r *auditRetentionResource) Delete(context.Context, resource.DeleteRequest, *resource.DeleteResponse) {
}
