package provider

import (
	"context"
	"fmt"
	"strings"

	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/int64planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var (
	_ resource.Resource                = &firewallRuleResource{}
	_ resource.ResourceWithConfigure   = &firewallRuleResource{}
	_ resource.ResourceWithImportState = &firewallRuleResource{}
)

func NewFirewallRuleResource() resource.Resource {
	return &firewallRuleResource{}
}

type firewallRuleResource struct {
	client *client
}

type firewallRuleResourceModel struct {
	ID         types.String `tfsdk:"id"`
	GroupID    types.String `tfsdk:"firewall_group_id"`
	TeamID     types.String `tfsdk:"team_id"`
	Protocol   types.String `tfsdk:"protocol"`
	Port       types.String `tfsdk:"port"`
	Subnet     types.String `tfsdk:"subnet"`
	SubnetSize types.Int64  `tfsdk:"subnet_size"`
	Desc       types.String `tfsdk:"description"`
	IPType     types.String `tfsdk:"ip_type"`
	Action     types.String `tfsdk:"action"`
}

func (r *firewallRuleResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_firewall_rule"
}

func (r *firewallRuleResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Manages an Onidel firewall rule. Onidel has no update endpoint for rules, so any change forces replacement.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:      true,
				Description:   "Firewall rule UUID.",
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
			"firewall_group_id": schema.StringAttribute{
				Required:      true,
				Description:   "UUID of the firewall group this rule belongs to.",
				PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()},
			},
			"team_id": schema.StringAttribute{
				Optional:      true,
				Description:   "Team UUID. Defaults to the account's default team.",
				PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()},
			},
			"protocol": schema.StringAttribute{
				Required:      true,
				Description:   "One of \"tcp\", \"udp\", \"icmp\", \"ipv6-icmp\".",
				PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()},
			},
			"port": schema.StringAttribute{
				Optional:      true,
				Description:   "Single port or range, e.g. \"443\" or \"8000:9000\". Not used for ICMP.",
				PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()},
			},
			"subnet": schema.StringAttribute{
				Required:      true,
				Description:   "IP, CIDR base, or \"list:{ip_list_id}\".",
				PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()},
			},
			"subnet_size": schema.Int64Attribute{
				Required:      true,
				Description:   "CIDR prefix length.",
				PlanModifiers: []planmodifier.Int64{int64planmodifier.RequiresReplace()},
			},
			"description": schema.StringAttribute{
				Optional:      true,
				Description:   "Rule description.",
				PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()},
			},
			"ip_type": schema.StringAttribute{
				Computed:    true,
				Description: "IP type (e.g. \"v4\").",
			},
			"action": schema.StringAttribute{
				Computed:    true,
				Description: "Rule action (e.g. \"allow\").",
			},
		},
	}
}

func (r *firewallRuleResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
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

func (r *firewallRuleResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan firewallRuleResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	groupID := plan.GroupID.ValueString()
	created, err := r.client.createFirewallRule(ctx, groupID, createFirewallRuleRequest{
		TeamID:     plan.TeamID.ValueString(),
		Protocol:   plan.Protocol.ValueString(),
		Port:       plan.Port.ValueString(),
		Subnet:     plan.Subnet.ValueString(),
		SubnetSize: int(plan.SubnetSize.ValueInt64()),
		Desc:       plan.Desc.ValueString(),
	})
	if err != nil {
		resp.Diagnostics.AddError("Error Creating Firewall Rule", err.Error())
		return
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, firewallRuleModelFromAPI(groupID, plan.TeamID.ValueString(), *created))...)
}

func (r *firewallRuleResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state firewallRuleResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	fetched, err := r.client.getFirewallRule(ctx, state.GroupID.ValueString(), state.ID.ValueString())
	if err != nil {
		if isNotFound(err) {
			resp.State.RemoveResource(ctx)
			return
		}
		resp.Diagnostics.AddError("Error Reading Firewall Rule", err.Error())
		return
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, firewallRuleModelFromAPI(state.GroupID.ValueString(), state.TeamID.ValueString(), *fetched))...)
}

// Update is unreachable in practice: every attribute is RequiresReplace, so
// Terraform always destroys and recreates instead of calling Update. It's
// implemented only to satisfy the resource.Resource interface.
func (r *firewallRuleResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	resp.Diagnostics.AddError(
		"Update Not Supported",
		"onidel_firewall_rule does not support in-place updates; this should be unreachable since all attributes force replacement.",
	)
}

func (r *firewallRuleResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state firewallRuleResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	if err := r.client.deleteFirewallRule(ctx, state.GroupID.ValueString(), state.ID.ValueString()); err != nil {
		resp.Diagnostics.AddError("Error Deleting Firewall Rule", err.Error())
		return
	}
}

func (r *firewallRuleResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	parts := strings.SplitN(req.ID, "/", 2)
	if len(parts) != 2 || parts[0] == "" || parts[1] == "" {
		resp.Diagnostics.AddError(
			"Invalid Import ID",
			fmt.Sprintf("expected \"firewall_group_id/rule_id\", got %q", req.ID),
		)
		return
	}

	fetched, err := r.client.getFirewallRule(ctx, parts[0], parts[1])
	if err != nil {
		resp.Diagnostics.AddError("Error Reading Firewall Rule", err.Error())
		return
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, firewallRuleModelFromAPI(parts[0], "", *fetched))...)
}

func firewallRuleModelFromAPI(groupID, teamID string, rule firewallRule) firewallRuleResourceModel {
	return firewallRuleResourceModel{
		ID:         types.StringValue(rule.ID),
		GroupID:    types.StringValue(groupID),
		TeamID:     types.StringValue(teamID),
		Protocol:   types.StringValue(rule.Protocol),
		Port:       types.StringValue(rule.Port),
		Subnet:     types.StringValue(rule.Subnet),
		SubnetSize: types.Int64Value(int64(rule.SubnetSize)),
		Desc:       types.StringValue(rule.Desc),
		IPType:     types.StringValue(rule.IPType),
		Action:     types.StringValue(rule.Action),
	}
}
