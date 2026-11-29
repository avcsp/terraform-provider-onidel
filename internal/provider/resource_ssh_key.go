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
	_ resource.Resource                = &sshKeyResource{}
	_ resource.ResourceWithConfigure   = &sshKeyResource{}
	_ resource.ResourceWithImportState = &sshKeyResource{}
)

func NewSSHKeyResource() resource.Resource {
	return &sshKeyResource{}
}

type sshKeyResource struct {
	client *client
}

type sshKeyResourceModel struct {
	ID      types.String `tfsdk:"id"`
	TeamID  types.String `tfsdk:"team_id"`
	Name    types.String `tfsdk:"name"`
	SSHKey  types.String `tfsdk:"public_key"`
	Created types.String `tfsdk:"created"`
}

func (r *sshKeyResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_ssh_key"
}

func (r *sshKeyResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Manages an Onidel SSH key.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:      true,
				Description:   "SSH key UUID.",
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
			"team_id": schema.StringAttribute{
				Optional:      true,
				Computed:      true,
				Description:   "Team UUID. Defaults to the account's default team.",
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
			"name": schema.StringAttribute{
				Required:    true,
				Description: "SSH key name.",
			},
			"public_key": schema.StringAttribute{
				Required:      true,
				Description:   "The public key content, e.g. \"ssh-ed25519 AAAA...\".",
				PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()},
			},
			"created": schema.StringAttribute{
				Computed:    true,
				Description: "Creation timestamp.",
			},
		},
	}
}

func (r *sshKeyResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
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

func (r *sshKeyResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan sshKeyResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	created, err := r.client.createSSHKey(ctx, createSSHKeyRequest{
		TeamID: plan.TeamID.ValueString(),
		Name:   plan.Name.ValueString(),
		SSHKey: plan.SSHKey.ValueString(),
	})
	if err != nil {
		resp.Diagnostics.AddError("Error Creating SSH Key", err.Error())
		return
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, sshKeyModelFromAPI(*created))...)
}

func (r *sshKeyResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state sshKeyResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	fetched, err := r.client.getSSHKey(ctx, state.ID.ValueString())
	if err != nil {
		if isNotFound(err) {
			resp.State.RemoveResource(ctx)
			return
		}
		resp.Diagnostics.AddError("Error Reading SSH Key", err.Error())
		return
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, sshKeyModelFromAPI(*fetched))...)
}

func (r *sshKeyResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan sshKeyResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	err := r.client.updateSSHKey(ctx, plan.ID.ValueString(), updateSSHKeyRequest{
		TeamID: plan.TeamID.ValueString(),
		Name:   plan.Name.ValueString(),
		SSHKey: plan.SSHKey.ValueString(),
	})
	if err != nil {
		resp.Diagnostics.AddError("Error Updating SSH Key", err.Error())
		return
	}

	// Update returns 204 No Content; re-fetch to populate state.
	fetched, err := r.client.getSSHKey(ctx, plan.ID.ValueString())
	if err != nil {
		resp.Diagnostics.AddError("Error Reading Updated SSH Key", err.Error())
		return
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, sshKeyModelFromAPI(*fetched))...)
}

func (r *sshKeyResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state sshKeyResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	if err := r.client.deleteSSHKey(ctx, state.ID.ValueString()); err != nil {
		if isNotFound(err) {
			return
		}
		resp.Diagnostics.AddError("Error Deleting SSH Key", err.Error())
		return
	}
}

func (r *sshKeyResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	if req.ID == "" {
		resp.Diagnostics.AddError("Invalid Import ID", "expected the SSH key UUID")
		return
	}
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}

func sshKeyModelFromAPI(k sshKey) sshKeyResourceModel {
	return sshKeyResourceModel{
		ID:      types.StringValue(k.ID),
		Name:    types.StringValue(k.Name),
		SSHKey:  types.StringValue(k.SSHKey),
		Created: types.StringValue(k.Created),
	}
}
