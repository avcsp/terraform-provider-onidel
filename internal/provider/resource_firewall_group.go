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
	_ resource.Resource                = &firewallGroupResource{}
	_ resource.ResourceWithConfigure   = &firewallGroupResource{}
	_ resource.ResourceWithImportState = &firewallGroupResource{}
)

func NewFirewallGroupResource() resource.Resource {
	return &firewallGroupResource{}
}

type firewallGroupResource struct {
	client *client
}

type firewallGroupResourceModel struct {
	ID            types.String `tfsdk:"id"`
	TeamID        types.String `tfsdk:"team_id"`
	Description   types.String `tfsdk:"description"`
	Created       types.String `tfsdk:"created"`
	Updated       types.String `tfsdk:"updated"`
	InstanceCount types.Int64  `tfsdk:"instance_count"`
	RuleCount     types.Int64  `tfsdk:"rule_count"`
}

func (r *firewallGroupResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_firewall_group"
}

func (r *firewallGroupResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Manages an Onidel firewall group.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:      true,
				Description:   "Firewall group UUID.",
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
			"team_id": schema.StringAttribute{
				Optional:      true,
				Computed:      true,
				Description:   "Team UUID. Defaults to the account's default team.",
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
			"description": schema.StringAttribute{
				Required:    true,
				Description: "Firewall group description (max 255 chars).",
			},
			"created": schema.StringAttribute{
				Computed:    true,
				Description: "Creation timestamp.",
			},
			"updated": schema.StringAttribute{
				Computed:    true,
				Description: "Last update timestamp.",
			},
			"instance_count": schema.Int64Attribute{
				Computed:    true,
				Description: "Number of VMs using this group.",
			},
			"rule_count": schema.Int64Attribute{
				Computed:    true,
				Description: "Number of rules attached to this group.",
			},
		},
	}
}

func (r *firewallGroupResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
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

func (r *firewallGroupResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan firewallGroupResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	created, err := r.client.createFirewallGroup(ctx, createFirewallGroupRequest{
		TeamID:      plan.TeamID.ValueString(),
		Description: plan.Description.ValueString(),
	})
	if err != nil {
		resp.Diagnostics.AddError("Error Creating Firewall Group", err.Error())
		return
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, firewallGroupModelFromAPI(*created))...)
}

func (r *firewallGroupResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state firewallGroupResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	fetched, err := r.client.getFirewallGroup(ctx, state.ID.ValueString())
	if err != nil {
		if isNotFound(err) {
			resp.State.RemoveResource(ctx)
			return
		}
		resp.Diagnostics.AddError("Error Reading Firewall Group", err.Error())
		return
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, firewallGroupModelFromAPI(*fetched))...)
}

func (r *firewallGroupResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan firewallGroupResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	err := r.client.updateFirewallGroup(ctx, plan.ID.ValueString(), updateFirewallGroupRequest{
		TeamID:      plan.TeamID.ValueString(),
		Description: plan.Description.ValueString(),
	})
	if err != nil {
		resp.Diagnostics.AddError("Error Updating Firewall Group", err.Error())
		return
	}

	fetched, err := r.client.getFirewallGroup(ctx, plan.ID.ValueString())
	if err != nil {
		resp.Diagnostics.AddError("Error Reading Updated Firewall Group", err.Error())
		return
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, firewallGroupModelFromAPI(*fetched))...)
}

func (r *firewallGroupResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state firewallGroupResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	if err := r.client.deleteFirewallGroup(ctx, state.ID.ValueString()); err != nil {
		resp.Diagnostics.AddError("Error Deleting Firewall Group", err.Error())
		return
	}
}

func (r *firewallGroupResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	if req.ID == "" {
		resp.Diagnostics.AddError("Invalid Import ID", "expected the firewall group UUID")
		return
	}
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}

func firewallGroupModelFromAPI(g firewallGroup) firewallGroupResourceModel {
	return firewallGroupResourceModel{
		ID:            types.StringValue(g.ID),
		Description:   types.StringValue(g.Description),
		Created:       types.StringValue(g.Created),
		Updated:       types.StringValue(g.Updated),
		InstanceCount: types.Int64Value(int64(g.InstanceCount)),
		RuleCount:     types.Int64Value(int64(g.RuleCount)),
	}
}
