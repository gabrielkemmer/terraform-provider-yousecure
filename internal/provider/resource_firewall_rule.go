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

var _ resource.Resource = &FirewallRuleResource{}

type FirewallRuleResource struct {
	client *APIClient
}

type FirewallRuleModel struct {
	ID         types.String `tfsdk:"id"`
	Proto      types.String `tfsdk:"proto"`
	Port       types.String `tfsdk:"port"`
	SourceCIDR types.String `tfsdk:"source_cidr"`
	Action     types.String `tfsdk:"action"`
	Comment    types.String `tfsdk:"comment"`
}

func NewFirewallRuleResource() resource.Resource {
	return &FirewallRuleResource{}
}

func (r *FirewallRuleResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_firewall_rule"
}

func (r *FirewallRuleResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Manages an edge Cloud Firewall rule for your You Secure VPS.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:      true,
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
			"proto":       schema.StringAttribute{Required: true, Description: "Protocol: tcp, udp, or icmp."},
			"port":        schema.StringAttribute{Required: true, Description: "Port or range (e.g. 443 or 8000:8080)."},
			"source_cidr": schema.StringAttribute{Optional: true, Computed: true, Description: "Source IPv4/CIDR (default 0.0.0.0/0)."},
			"action":      schema.StringAttribute{Required: true, Description: "ALLOW or DROP."},
			"comment":     schema.StringAttribute{Optional: true, Description: "Optional rule description."},
		},
	}
}

func (r *FirewallRuleResource) Configure(_ context.Context, req resource.ConfigureRequest, _ *resource.ConfigureResponse) {
	if req.ProviderData != nil {
		r.client = req.ProviderData.(*APIClient)
	}
}

func (r *FirewallRuleResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan FirewallRuleModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	src := "0.0.0.0/0"
	if !plan.SourceCIDR.IsNull() && plan.SourceCIDR.ValueString() != "" {
		src = plan.SourceCIDR.ValueString()
	}
	payload := map[string]any{
		"proto":       plan.Proto.ValueString(),
		"port":        plan.Port.ValueString(),
		"source_cidr": src,
		"action":      plan.Action.ValueString(),
		"comment":     plan.Comment.ValueString(),
	}
	var out struct {
		Rules []struct {
			RuleID     string `json:"rule_id"`
			SourceCIDR string `json:"source_cidr"`
		} `json:"rules"`
	}
	if err := r.client.DoJSON(ctx, "POST", "/api/v1/cloud/firewall/rules", payload, &out); err != nil {
		resp.Diagnostics.AddError("Failed to create firewall rule", err.Error())
		return
	}
	if len(out.Rules) == 0 {
		resp.Diagnostics.AddError("Unexpected API response", "No rules returned after create")
		return
	}
	last := out.Rules[len(out.Rules)-1]
	plan.ID = types.StringValue(last.RuleID)
	plan.SourceCIDR = types.StringValue(last.SourceCIDR)
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *FirewallRuleResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state FirewallRuleModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	var out struct {
		Rules []struct {
			RuleID     string `json:"rule_id"`
			Proto      string `json:"proto"`
			Port       string `json:"port"`
			SourceCIDR string `json:"source_cidr"`
			Action     string `json:"action"`
			Comment    string `json:"comment"`
		} `json:"rules"`
	}
	if err := r.client.DoJSON(ctx, "GET", "/api/v1/cloud/firewall/rules", nil, &out); err != nil {
		resp.Diagnostics.AddError("Failed to read firewall rules", err.Error())
		return
	}
	for _, rule := range out.Rules {
		if rule.RuleID == state.ID.ValueString() {
			state.Proto = types.StringValue(rule.Proto)
			state.Port = types.StringValue(rule.Port)
			state.SourceCIDR = types.StringValue(rule.SourceCIDR)
			state.Action = types.StringValue(rule.Action)
			state.Comment = types.StringValue(rule.Comment)
			resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
			return
		}
	}
	resp.State.RemoveResource(ctx)
}

func (r *FirewallRuleResource) Update(_ context.Context, _ resource.UpdateRequest, resp *resource.UpdateResponse) {
	resp.Diagnostics.AddError("In-place update not supported", "Recreate the firewall rule to change its parameters.")
}

func (r *FirewallRuleResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state FirewallRuleModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	path := fmt.Sprintf("/api/v1/cloud/firewall/rules/%s", state.ID.ValueString())
	if err := r.client.DoJSON(ctx, "DELETE", path, nil, nil); err != nil {
		resp.Diagnostics.AddError("Failed to delete firewall rule", err.Error())
	}
}
