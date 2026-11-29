package provider

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/booldefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var (
	_ resource.Resource                = &startupScriptResource{}
	_ resource.ResourceWithConfigure   = &startupScriptResource{}
	_ resource.ResourceWithImportState = &startupScriptResource{}
)

func NewStartupScriptResource() resource.Resource {
	return &startupScriptResource{}
}

type startupScriptResource struct {
	client *client
}

type startupScriptResourceModel struct {
	ID          types.String `tfsdk:"id"`
	TeamID      types.String `tfsdk:"team_id"`
	Name        types.String `tfsdk:"name"`
	Content     types.String `tfsdk:"content"`
	RawUserData types.Bool   `tfsdk:"raw_user_data"`
	Created     types.String `tfsdk:"created"`
	Updated     types.String `tfsdk:"updated"`
}

func (r *startupScriptResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_startup_script"
}

func (r *startupScriptResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Manages an Onidel startup script (cloud-init), attachable to a VM at provisioning time. Onidel limits accounts to 10 startup scripts per team.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:      true,
				Description:   "Startup script UUID.",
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
				Description: "Script name.",
			},
			"content": schema.StringAttribute{
				Required:    true,
				Description: "Script code/commands.",
			},
			"raw_user_data": schema.BoolAttribute{
				Optional:    true,
				Computed:    true,
				Default:     booldefault.StaticBool(false),
				Description: "When true, content is sent to the instance verbatim as cloud-init user-data instead of being wrapped.",
			},
			"created": schema.StringAttribute{
				Computed:    true,
				Description: "Creation timestamp.",
			},
			"updated": schema.StringAttribute{
				Computed:    true,
				Description: "Last update timestamp.",
			},
		},
	}
}

func (r *startupScriptResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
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

func (r *startupScriptResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan startupScriptResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	created, err := r.client.createStartupScript(ctx, createStartupScriptRequest{
		TeamID:      plan.TeamID.ValueString(),
		Name:        plan.Name.ValueString(),
		Content:     plan.Content.ValueString(),
		RawUserData: plan.RawUserData.ValueBool(),
	})
	if err != nil {
		resp.Diagnostics.AddError("Error Creating Startup Script", err.Error())
		return
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, startupScriptModelFromAPI(*created))...)
}

func (r *startupScriptResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state startupScriptResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	fetched, err := r.client.getStartupScript(ctx, state.ID.ValueString())
	if err != nil {
		if isNotFound(err) {
			resp.State.RemoveResource(ctx)
			return
		}
		resp.Diagnostics.AddError("Error Reading Startup Script", err.Error())
		return
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, startupScriptModelFromAPI(*fetched))...)
}

func (r *startupScriptResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan startupScriptResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	err := r.client.updateStartupScript(ctx, plan.ID.ValueString(), updateStartupScriptRequest{
		TeamID:      plan.TeamID.ValueString(),
		Name:        plan.Name.ValueString(),
		Content:     plan.Content.ValueString(),
		RawUserData: plan.RawUserData.ValueBool(),
	})
	if err != nil {
		resp.Diagnostics.AddError("Error Updating Startup Script", err.Error())
		return
	}

	fetched, err := r.client.getStartupScript(ctx, plan.ID.ValueString())
	if err != nil {
		resp.Diagnostics.AddError("Error Reading Updated Startup Script", err.Error())
		return
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, startupScriptModelFromAPI(*fetched))...)
}

func (r *startupScriptResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state startupScriptResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	if err := r.client.deleteStartupScript(ctx, state.ID.ValueString()); err != nil {
		if isNotFound(err) {
			return
		}
		resp.Diagnostics.AddError("Error Deleting Startup Script", err.Error())
		return
	}
}

func (r *startupScriptResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	if req.ID == "" {
		resp.Diagnostics.AddError("Invalid Import ID", "expected the startup script UUID")
		return
	}
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}

func startupScriptModelFromAPI(s startupScript) startupScriptResourceModel {
	return startupScriptResourceModel{
		ID:          types.StringValue(s.ID),
		Name:        types.StringValue(s.Name),
		Content:     types.StringValue(s.Content),
		RawUserData: types.BoolValue(s.RawUserData),
		Created:     types.StringValue(s.Created),
		Updated:     types.StringValue(s.Updated),
	}
}
