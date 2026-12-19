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

var _ resource.Resource = &S3IAMKeyResource{}

type S3IAMKeyResource struct {
	client *APIClient
}

type S3IAMKeyModel struct {
	ID        types.String `tfsdk:"id"`
	Label     types.String `tfsdk:"label"`
	Role      types.String `tfsdk:"role"`
	AccessKey types.String `tfsdk:"access_key"`
	SecretKey types.String `tfsdk:"secret_key"`
}

func NewS3IAMKeyResource() resource.Resource {
	return &S3IAMKeyResource{}
}

func (r *S3IAMKeyResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_s3_iam_key"
}

func (r *S3IAMKeyResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Manages a scoped S3 IAM sub-key (write_only, read_only, or read_write) on Host You Secure S3 Storage.",
		Attributes: map[string]schema.Attribute{
			"id":         schema.StringAttribute{Computed: true, PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()}},
			"label":      schema.StringAttribute{Required: true},
			"role":       schema.StringAttribute{Required: true, Description: "write_only, read_only, or read_write."},
			"access_key": schema.StringAttribute{Computed: true},
			"secret_key": schema.StringAttribute{Computed: true, Sensitive: true},
		},
	}
}

func (r *S3IAMKeyResource) Configure(_ context.Context, req resource.ConfigureRequest, _ *resource.ConfigureResponse) {
	if req.ProviderData != nil {
		r.client = req.ProviderData.(*APIClient)
	}
}

func (r *S3IAMKeyResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan S3IAMKeyModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	var out struct {
		KeyID     string `json:"key_id"`
		AccessKey string `json:"access_key"`
		SecretKey string `json:"secret_key"`
	}
	payload := map[string]any{
		"label": plan.Label.ValueString(),
		"role":  plan.Role.ValueString(),
	}
	if err := r.client.DoJSON(ctx, "POST", "/api/v1/cloud/s3/iam", payload, &out); err != nil {
		resp.Diagnostics.AddError("Failed to create S3 IAM key", err.Error())
		return
	}
	plan.ID = types.StringValue(out.KeyID)
	plan.AccessKey = types.StringValue(out.AccessKey)
	plan.SecretKey = types.StringValue(out.SecretKey)
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *S3IAMKeyResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state S3IAMKeyModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	var out struct {
		Keys []struct {
			KeyID     string `json:"key_id"`
			Label     string `json:"label"`
			Role      string `json:"role"`
			AccessKey string `json:"access_key"`
		} `json:"keys"`
	}
	if err := r.client.DoJSON(ctx, "GET", "/api/v1/cloud/s3/iam", nil, &out); err != nil {
		resp.Diagnostics.AddError("Failed to read S3 IAM keys", err.Error())
		return
	}
	for _, k := range out.Keys {
		if k.KeyID == state.ID.ValueString() {
			state.Label = types.StringValue(k.Label)
			state.Role = types.StringValue(k.Role)
			state.AccessKey = types.StringValue(k.AccessKey)
			resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
			return
		}
	}
	resp.State.RemoveResource(ctx)
}

func (r *S3IAMKeyResource) Update(_ context.Context, _ resource.UpdateRequest, resp *resource.UpdateResponse) {
	resp.Diagnostics.AddError("In-place update not supported", "Recreate the S3 IAM key to change its role or label.")
}

func (r *S3IAMKeyResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state S3IAMKeyModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	path := fmt.Sprintf("/api/v1/cloud/s3/iam/%s", state.ID.ValueString())
	if err := r.client.DoJSON(ctx, "DELETE", path, nil, nil); err != nil {
		resp.Diagnostics.AddError("Failed to revoke S3 IAM key", err.Error())
	}
}
