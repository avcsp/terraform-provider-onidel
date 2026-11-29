package provider

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var (
	_ resource.Resource                = &vpcResource{}
	_ resource.ResourceWithConfigure   = &vpcResource{}
	_ resource.ResourceWithImportState = &vpcResource{}
)

func NewVPCResource() resource.Resource {
	return &vpcResource{}
}

type vpcResource struct {
	client *client
}

type vpcResourceModel struct {
	ID               types.String `tfsdk:"id"`
	TeamID           types.String `tfsdk:"team_id"`
	Location         types.String `tfsdk:"location"`
	Name             types.String `tfsdk:"name"`
	Description      types.String `tfsdk:"description"`
	V4Subnet         types.String `tfsdk:"v4_subnet"`
	V4SubnetMask     types.String `tfsdk:"v4_subnet_mask"`
	Status           types.String `tfsdk:"status"`
	OwnerTeamID      types.String `tfsdk:"owner_team_id"`
	AttachedVMsCount types.Int64  `tfsdk:"attached_vms_count"`
}

func (r *vpcResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_vpc"
}

func (r *vpcResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Manages an Onidel VPC.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:      true,
				Description:   "VPC UUID.",
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
			"team_id": schema.StringAttribute{
				Optional:      true,
				Computed:      true,
				Description:   "Team UUID. Defaults to the account's default team.",
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
			"location": schema.StringAttribute{
				Required:      true,
				Description:   "Onidel location slug, e.g. \"singapore\".",
				PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()},
			},
			"name": schema.StringAttribute{
				Required:    true,
				Description: "VPC name (max 200 chars).",
			},
			"description": schema.StringAttribute{
				Required:    true,
				Description: "VPC description (max 200 chars).",
			},
			"v4_subnet": schema.StringAttribute{
				Required:      true,
				Description:   "IPv4 subnet base, e.g. \"10.0.0.0\".",
				PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()},
			},
			"v4_subnet_mask": schema.StringAttribute{
				Required:      true,
				Description:   "IPv4 subnet mask, e.g. \"24\".",
				PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()},
			},
			"status": schema.StringAttribute{
				Computed:    true,
				Description: "VPC status (active, building, deleting).",
			},
			"owner_team_id": schema.StringAttribute{
				Computed:    true,
				Description: "Owning team UUID.",
			},
			"attached_vms_count": schema.Int64Attribute{
				Computed:    true,
				Description: "Number of VMs attached to this VPC.",
			},
		},
	}
}

func (r *vpcResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}
	c, ok := req.ProviderData.(*client)
	if !ok {
		resp.Diagnostics.AddError("Unexpected Resource Configure Type", "expected *client")
		return
	}
	r.client = c
}

func (r *vpcResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan vpcResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	created, err := r.client.createVPC(ctx, createVPCRequest{
		TeamID:       plan.TeamID.ValueString(),
		Location:     plan.Location.ValueString(),
		Name:         plan.Name.ValueString(),
		Description:  plan.Description.ValueString(),
		V4Subnet:     plan.V4Subnet.ValueString(),
		V4SubnetMask: plan.V4SubnetMask.ValueString(),
	})
	if err != nil {
		resp.Diagnostics.AddError("Error Creating VPC", err.Error())
		return
	}

	// Save the ID as soon as we have it, before waiting for the VPC to
	// become queryable. If the wait below fails or times out, Terraform
	// still knows this resource exists (via its ID) instead of leaving an
	// orphaned, untracked VPC that a retried apply would try to recreate.
	plan.ID = types.StringValue(created.ID)
	resp.Diagnostics.Append(resp.State.Set(ctx, plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	// The create response body isn't documented to include the full VPC
	// object, so fetch it to populate computed fields reliably. The VPC
	// may still be "building" immediately after create, during which the
	// get endpoint 404s, so poll until it's queryable.
	fetched, err := r.client.waitForVPC(ctx, created.ID)
	if err != nil {
		resp.Diagnostics.AddError("Error Reading Created VPC", err.Error())
		return
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, vpcModelFromAPI(*fetched))...)
}

func (r *vpcResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state vpcResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	fetched, err := r.client.getVPC(ctx, state.ID.ValueString())
	if err != nil {
		if isNotFound(err) {
			resp.State.RemoveResource(ctx)
			return
		}
		resp.Diagnostics.AddError("Error Reading VPC", err.Error())
		return
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, vpcModelFromAPI(*fetched))...)
}

func (r *vpcResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan vpcResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	_, err := r.client.updateVPC(ctx, plan.ID.ValueString(), updateVPCRequest{
		TeamID:      plan.TeamID.ValueString(),
		Name:        plan.Name.ValueString(),
		Description: plan.Description.ValueString(),
	})
	if err != nil {
		resp.Diagnostics.AddError("Error Updating VPC", err.Error())
		return
	}

	// Update response body shape is undocumented; re-fetch to be sure
	// the state reflects what the API actually persisted.
	fetched, err := r.client.getVPC(ctx, plan.ID.ValueString())
	if err != nil {
		resp.Diagnostics.AddError("Error Reading Updated VPC", err.Error())
		return
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, vpcModelFromAPI(*fetched))...)
}

func (r *vpcResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state vpcResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	if err := r.client.deleteVPC(ctx, state.ID.ValueString()); err != nil {
		if isNotFound(err) {
			return
		}
		resp.Diagnostics.AddError("Error Deleting VPC", err.Error())
		return
	}
}

func (r *vpcResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	if req.ID == "" {
		resp.Diagnostics.AddError("Invalid Import ID", "expected the VPC UUID")
		return
	}
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}

func vpcModelFromAPI(v vpc) vpcResourceModel {
	return vpcResourceModel{
		ID:               types.StringValue(v.ID),
		TeamID:           types.StringValue(v.OwnerTeam.ID),
		Location:         types.StringValue(v.Location),
		Name:             types.StringValue(v.Name),
		Description:      types.StringValue(v.Description),
		V4Subnet:         types.StringValue(v.V4Subnet),
		V4SubnetMask:     types.StringValue(string(v.V4SubnetMask)),
		Status:           types.StringValue(v.Status),
		OwnerTeamID:      types.StringValue(v.OwnerTeam.ID),
		AttachedVMsCount: types.Int64Value(int64(v.AttachedVMsCount)),
	}
}
