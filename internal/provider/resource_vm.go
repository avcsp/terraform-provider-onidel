package provider

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/int64planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/listplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var (
	_ resource.Resource                = &vmResource{}
	_ resource.ResourceWithConfigure   = &vmResource{}
	_ resource.ResourceWithImportState = &vmResource{}
)

func NewVMResource() resource.Resource {
	return &vmResource{}
}

type vmResource struct {
	client *client
}

type vmResourceModel struct {
	ID              types.String `tfsdk:"id"`
	TeamID          types.String `tfsdk:"team_id"`
	Name            types.String `tfsdk:"name"`
	PaymentCycle    types.String `tfsdk:"payment_cycle"`
	InstanceType    types.String `tfsdk:"instance_type"`
	Location        types.String `tfsdk:"location"`
	CPU             types.Int64  `tfsdk:"cpu"`
	RAM             types.Int64  `tfsdk:"ram"`
	Disk            types.Int64  `tfsdk:"disk"`
	OS              types.Int64  `tfsdk:"os"`
	SSHKeys         types.List   `tfsdk:"ssh_keys"`
	VPCs            types.List   `tfsdk:"vpcs"`
	FirewallGroupID types.String `tfsdk:"firewall_group_id"`
	StartupScriptID types.String `tfsdk:"startup_script_id"`
	PublicIPv4      types.String `tfsdk:"public_ipv4"`
	PublicIPv6      types.String `tfsdk:"public_ipv6"`
	PrivateIP       types.String `tfsdk:"private_ip"`
	Status          types.String `tfsdk:"status"`
}

func (r *vmResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_virtual_machine"
}

func (r *vmResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Manages an Onidel virtual machine. Only the name can be changed in place; every other attribute forces replacement.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:      true,
				Description:   "VM UUID.",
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
				Description: "VM hostname.",
			},
			"payment_cycle": schema.StringAttribute{
				Required:      true,
				Description:   "One of \"hourly\", \"monthly\", \"quarterly\", \"semiannually\", \"annually\", \"biennially\", \"triennially\".",
				PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()},
			},
			"instance_type": schema.StringAttribute{
				Required:      true,
				Description:   "Instance type UUID (see the Onidel instance_type API).",
				PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()},
			},
			"location": schema.StringAttribute{
				Required:      true,
				Description:   "Onidel location, e.g. \"Singapore\".",
				PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()},
			},
			"cpu": schema.Int64Attribute{
				Required:      true,
				Description:   "CPU cores.",
				PlanModifiers: []planmodifier.Int64{int64planmodifier.RequiresReplace()},
			},
			"ram": schema.Int64Attribute{
				Required:      true,
				Description:   "Memory in MB.",
				PlanModifiers: []planmodifier.Int64{int64planmodifier.RequiresReplace()},
			},
			"disk": schema.Int64Attribute{
				Required:      true,
				Description:   "Storage in GB.",
				PlanModifiers: []planmodifier.Int64{int64planmodifier.RequiresReplace()},
			},
			"os": schema.Int64Attribute{
				Required:      true,
				Description:   "OS template ID (see the Onidel os_templates API).",
				PlanModifiers: []planmodifier.Int64{int64planmodifier.RequiresReplace()},
			},
			"ssh_keys": schema.ListAttribute{
				Optional:      true,
				ElementType:   types.StringType,
				Description:   "SSH key UUIDs to authorize on the VM.",
				PlanModifiers: []planmodifier.List{listplanmodifier.RequiresReplace()},
			},
			"vpcs": schema.ListAttribute{
				Optional:      true,
				ElementType:   types.StringType,
				Description:   "VPC UUIDs to attach the VM to for private networking.",
				PlanModifiers: []planmodifier.List{listplanmodifier.RequiresReplace()},
			},
			"firewall_group_id": schema.StringAttribute{
				Optional:      true,
				Description:   "Firewall group UUID.",
				PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()},
			},
			"startup_script_id": schema.StringAttribute{
				Optional:      true,
				Description:   "Startup script UUID to run on first boot.",
				PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()},
			},
			"public_ipv4": schema.StringAttribute{
				Computed:    true,
				Description: "VM's public IPv4 address.",
			},
			"public_ipv6": schema.StringAttribute{
				Computed:    true,
				Description: "VM's public IPv6 address.",
			},
			"private_ip": schema.StringAttribute{
				Computed:    true,
				Description: "VM's private IP within the first attached VPC, if any. Empty if the VM isn't attached to a VPC.",
			},
			"status": schema.StringAttribute{
				Computed:    true,
				Description: "VM status.",
			},
		},
	}
}

func (r *vmResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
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

func (r *vmResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan vmResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	var sshKeys, vpcs []string
	resp.Diagnostics.Append(plan.SSHKeys.ElementsAs(ctx, &sshKeys, false)...)
	resp.Diagnostics.Append(plan.VPCs.ElementsAs(ctx, &vpcs, false)...)
	if resp.Diagnostics.HasError() {
		return
	}

	createdID, err := r.client.createVM(ctx, createVMRequest{
		TeamID:          plan.TeamID.ValueString(),
		Name:            plan.Name.ValueString(),
		PaymentCycle:    plan.PaymentCycle.ValueString(),
		InstanceType:    plan.InstanceType.ValueString(),
		Location:        plan.Location.ValueString(),
		CPU:             int(plan.CPU.ValueInt64()),
		RAM:             int(plan.RAM.ValueInt64()),
		Disk:            int(plan.Disk.ValueInt64()),
		OS:              int(plan.OS.ValueInt64()),
		SSHKeys:         sshKeys,
		VPCs:            vpcs,
		FirewallGroupID: plan.FirewallGroupID.ValueString(),
		StartupScriptID: plan.StartupScriptID.ValueString(),
	})
	if err != nil {
		resp.Diagnostics.AddError("Error Creating VM", err.Error())
		return
	}

	// Save the ID as soon as we have it, before any further reads, so a
	// later failure (polling, private IP lookup) doesn't orphan a real VM
	// that Terraform has no record of. Every computed attribute must be
	// set to a known value here, even if provisional — Terraform rejects
	// a partial state write that leaves any attribute Unknown.
	plan.ID = types.StringValue(createdID)
	if plan.TeamID.IsUnknown() {
		plan.TeamID = types.StringValue("")
	}
	plan.PublicIPv4 = types.StringValue("")
	plan.PublicIPv6 = types.StringValue("")
	plan.PrivateIP = types.StringValue("")
	plan.Status = types.StringValue("building")
	resp.Diagnostics.Append(resp.State.Set(ctx, plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	// The VM may still be provisioning immediately after create, during
	// which the get endpoint 404s, so poll until it's queryable.
	fetched, err := r.client.waitForVM(ctx, createdID)
	if err != nil {
		resp.Diagnostics.AddError("Error Reading Created VM", err.Error())
		return
	}

	privateIP := ""
	if len(vpcs) > 0 {
		privateIP, err = r.client.vmPrivateIP(ctx, vpcs[0], createdID)
		if err != nil {
			resp.Diagnostics.AddError("Error Reading VM Private IP", err.Error())
			return
		}
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, vmModelFromAPI(plan, *fetched, privateIP))...)
}

func (r *vmResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state vmResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	fetched, err := r.client.getVM(ctx, state.ID.ValueString())
	if err != nil {
		if isNotFound(err) {
			resp.State.RemoveResource(ctx)
			return
		}
		resp.Diagnostics.AddError("Error Reading VM", err.Error())
		return
	}

	privateIP := ""
	var vpcs []string
	resp.Diagnostics.Append(state.VPCs.ElementsAs(ctx, &vpcs, false)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if len(vpcs) > 0 {
		privateIP, err = r.client.vmPrivateIP(ctx, vpcs[0], state.ID.ValueString())
		if err != nil {
			resp.Diagnostics.AddError("Error Reading VM Private IP", err.Error())
			return
		}
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, vmModelFromAPI(state, *fetched, privateIP))...)
}

func (r *vmResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan vmResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	// Only name can change without replacement (enforced via RequiresReplace
	// on every other attribute).
	if err := r.client.renameVM(ctx, plan.ID.ValueString(), renameVMRequest{
		TeamID: plan.TeamID.ValueString(),
		Name:   plan.Name.ValueString(),
	}); err != nil {
		resp.Diagnostics.AddError("Error Renaming VM", err.Error())
		return
	}

	fetched, err := r.client.getVM(ctx, plan.ID.ValueString())
	if err != nil {
		resp.Diagnostics.AddError("Error Reading Updated VM", err.Error())
		return
	}

	privateIP := ""
	var vpcs []string
	resp.Diagnostics.Append(plan.VPCs.ElementsAs(ctx, &vpcs, false)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if len(vpcs) > 0 {
		privateIP, err = r.client.vmPrivateIP(ctx, vpcs[0], plan.ID.ValueString())
		if err != nil {
			resp.Diagnostics.AddError("Error Reading VM Private IP", err.Error())
			return
		}
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, vmModelFromAPI(plan, *fetched, privateIP))...)
}

func (r *vmResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state vmResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	if err := r.client.deleteVM(ctx, state.ID.ValueString()); err != nil {
		if isNotFound(err) {
			return
		}
		resp.Diagnostics.AddError("Error Deleting VM", err.Error())
		return
	}
}

func (r *vmResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	if req.ID == "" {
		resp.Diagnostics.AddError("Invalid Import ID", "expected the VM UUID")
		return
	}
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}

func vmModelFromAPI(prior vmResourceModel, v vm, privateIP string) vmResourceModel {
	prior.ID = types.StringValue(v.ID)
	prior.Name = types.StringValue(v.Name)
	prior.CPU = types.Int64Value(int64(v.VCPU))
	prior.RAM = types.Int64Value(int64(v.RAM))
	prior.Disk = types.Int64Value(int64(v.Disk))
	if v.FirewallGroupID == nil {
		prior.FirewallGroupID = types.StringNull()
	} else {
		prior.FirewallGroupID = types.StringValue(*v.FirewallGroupID)
	}
	prior.PublicIPv4 = types.StringValue(v.MainIPv4)
	prior.PublicIPv6 = types.StringValue(v.MainIPv6)
	prior.PrivateIP = types.StringValue(privateIP)
	prior.Status = types.StringValue(v.Status)
	return prior
}
