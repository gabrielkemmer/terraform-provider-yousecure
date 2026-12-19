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

var _ resource.Resource = &VPCResource{}

type VPCResource struct {
	client *APIClient
}

type VPCModel struct {
	ID   types.String `tfsdk:"id"`
	Name types.String `tfsdk:"name"`
	CIDR types.String `tfsdk:"cidr"`
}

func NewVPCResource() resource.Resource {
	return &VPCResource{}
}

func (r *VPCResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_vpc"
}

func (r *VPCResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Manages a Private WireGuard VPC network on Host You Secure.",
		Attributes: map[string]schema.Attribute{
			"id":   schema.StringAttribute{Computed: true, PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()}},
			"name": schema.StringAttribute{Required: true},
			"cidr": schema.StringAttribute{Computed: true},
		},
	}
}

func (r *VPCResource) Configure(_ context.Context, req resource.ConfigureRequest, _ *resource.ConfigureResponse) {
	if req.ProviderData != nil {
		r.client = req.ProviderData.(*APIClient)
	}
}

func (r *VPCResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan VPCModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	var out struct {
		VPCs []struct {
			VPCID string `json:"vpc_id"`
			Name  string `json:"name"`
			CIDR  string `json:"cidr"`
		} `json:"vpcs"`
	}
	if err := r.client.DoJSON(ctx, "POST", "/api/v1/cloud/vpc", map[string]any{"name": plan.Name.ValueString()}, &out); err != nil {
		resp.Diagnostics.AddError("Failed to create VPC", err.Error())
		return
	}
	if len(out.VPCs) == 0 {
		resp.Diagnostics.AddError("Unexpected API response", "No VPC returned")
		return
	}
	created := out.VPCs[0]
	plan.ID = types.StringValue(created.VPCID)
	plan.CIDR = types.StringValue(created.CIDR)
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *VPCResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state VPCModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	var out struct {
		VPCs []struct {
			VPCID string `json:"vpc_id"`
			Name  string `json:"name"`
			CIDR  string `json:"cidr"`
		} `json:"vpcs"`
	}
	if err := r.client.DoJSON(ctx, "GET", "/api/v1/cloud/vpc", nil, &out); err != nil {
		resp.Diagnostics.AddError("Failed to read VPCs", err.Error())
		return
	}
	for _, v := range out.VPCs {
		if v.VPCID == state.ID.ValueString() {
			state.Name = types.StringValue(v.Name)
			state.CIDR = types.StringValue(v.CIDR)
			resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
			return
		}
	}
	resp.State.RemoveResource(ctx)
}

func (r *VPCResource) Update(_ context.Context, _ resource.UpdateRequest, resp *resource.UpdateResponse) {
	resp.Diagnostics.AddError("In-place update not supported", "Recreate the VPC to rename it.")
}

func (r *VPCResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state VPCModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	path := fmt.Sprintf("/api/v1/cloud/vpc/%s", state.ID.ValueString())
	if err := r.client.DoJSON(ctx, "DELETE", path, nil, nil); err != nil {
		resp.Diagnostics.AddError("Failed to delete VPC", err.Error())
	}
}
