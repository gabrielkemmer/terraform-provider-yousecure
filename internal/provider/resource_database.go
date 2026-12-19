package provider

import (
	"context"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var _ resource.Resource = &DatabaseResource{}

type DatabaseResource struct {
	client *APIClient
}

type DatabaseModel struct {
	ID            types.String `tfsdk:"id"`
	Name          types.String `tfsdk:"name"`
	Engine        types.String `tfsdk:"engine"`
	Plan          types.String `tfsdk:"plan"`
	Host          types.String `tfsdk:"host"`
	Port          types.Int64  `tfsdk:"port"`
	ConnectionURI types.String `tfsdk:"connection_uri"`
}

func NewDatabaseResource() resource.Resource {
	return &DatabaseResource{}
}

func (r *DatabaseResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_database"
}

func (r *DatabaseResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Manages a TLS-enabled Managed Database (DBaaS: PostgreSQL, MySQL, Redis, MongoDB) on Host You Secure.",
		Attributes: map[string]schema.Attribute{
			"id":             schema.StringAttribute{Computed: true, PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()}},
			"name":           schema.StringAttribute{Required: true},
			"engine":         schema.StringAttribute{Required: true, Description: "postgresql, mysql, redis, or mongodb."},
			"plan":           schema.StringAttribute{Required: true, Description: "starter, pro, or scale."},
			"host":           schema.StringAttribute{Computed: true},
			"port":           schema.Int64Attribute{Computed: true},
			"connection_uri": schema.StringAttribute{Computed: true, Sensitive: true},
		},
	}
}

func (r *DatabaseResource) Configure(_ context.Context, req resource.ConfigureRequest, _ *resource.ConfigureResponse) {
	if req.ProviderData != nil {
		r.client = req.ProviderData.(*APIClient)
	}
}

func (r *DatabaseResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan DatabaseModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	var out struct {
		Database struct {
			DBID          string `json:"db_id"`
			Host          string `json:"host"`
			Port          int64  `json:"port"`
			ConnectionURI string `json:"connection_uri"`
		} `json:"database"`
	}
	payload := map[string]any{
		"name":   plan.Name.ValueString(),
		"engine": plan.Engine.ValueString(),
		"plan":   plan.Plan.ValueString(),
	}
	if err := r.client.DoJSON(ctx, "POST", "/api/v1/cloud/dbaas", payload, &out); err != nil {
		resp.Diagnostics.AddError("Failed to create managed database", err.Error())
		return
	}
	plan.ID = types.StringValue(out.Database.DBID)
	plan.Host = types.StringValue(out.Database.Host)
	plan.Port = types.Int64Value(out.Database.Port)
	plan.ConnectionURI = types.StringValue(out.Database.ConnectionURI)
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *DatabaseResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state DatabaseModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	var out struct {
		Databases []struct {
			DBID          string `json:"db_id"`
			Name          string `json:"name"`
			Engine        string `json:"engine"`
			Plan          string `json:"plan"`
			Host          string `json:"host"`
			Port          int64  `json:"port"`
			ConnectionURI string `json:"connection_uri"`
		} `json:"databases"`
	}
	if err := r.client.DoJSON(ctx, "GET", "/api/v1/cloud/dbaas", nil, &out); err != nil {
		resp.Diagnostics.AddError("Failed to read managed databases", err.Error())
		return
	}
	for _, d := range out.Databases {
		if d.DBID == state.ID.ValueString() {
			state.Name = types.StringValue(d.Name)
			state.Engine = types.StringValue(d.Engine)
			state.Plan = types.StringValue(d.Plan)
			state.Host = types.StringValue(d.Host)
			state.Port = types.Int64Value(d.Port)
			state.ConnectionURI = types.StringValue(d.ConnectionURI)
			resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
			return
		}
	}
	resp.State.RemoveResource(ctx)
}

func (r *DatabaseResource) Update(_ context.Context, _ resource.UpdateRequest, resp *resource.UpdateResponse) {
	resp.Diagnostics.AddError("In-place update not supported", "Recreate the database resource to change engine or plan.")
}

func (r *DatabaseResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state DatabaseModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	path := fmt.Sprintf("/api/v1/cloud/dbaas/%s", state.ID.ValueString())
	if err := r.client.DoJSON(ctx, "DELETE", path, nil, nil); err != nil {
		resp.Diagnostics.AddError("Failed to delete managed database", err.Error())
	}
}
