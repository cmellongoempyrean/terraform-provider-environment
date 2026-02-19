package provider

import (
	"context"
	"os"

	"github.com/hashicorp/terraform-plugin-framework/ephemeral"
	"github.com/hashicorp/terraform-plugin-framework/ephemeral/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var _ ephemeral.EphemeralResource = &variableEphemeralResource{}

func NewVariableEphemeralResource() ephemeral.EphemeralResource {
	return &variableEphemeralResource{}
}

type variableEphemeralResource struct {
}

type variableEphemeralResourceModel struct {
	Name  types.String `tfsdk:"name"`
	Value types.String `tfsdk:"value"`
}

func (r *variableEphemeralResource) Metadata(_ context.Context, req ephemeral.MetadataRequest, resp *ephemeral.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_variable"
}

func (r *variableEphemeralResource) Schema(ctx context.Context, _ ephemeral.SchemaRequest, resp *ephemeral.SchemaResponse) {
	resp.Schema = schema.Schema{
		// This description is used by the documentation generator and the language server.
		MarkdownDescription: "Reads the named environment variable into an ephemeral resource.",

		Attributes: map[string]schema.Attribute{
			"name": schema.StringAttribute{
				MarkdownDescription: "The name of the shell environment variable to read.",
				Required:            true,
			},
			"value": schema.StringAttribute{
				Computed: true,
				// Sensitive:           true, // If applicable, mark the attribute as sensitive.
				MarkdownDescription: "The value of the shell environment variable.",
			},
		},
	}
}

func (r *variableEphemeralResource) Open(ctx context.Context, req ephemeral.OpenRequest, resp *ephemeral.OpenResponse) {
	var data variableEphemeralResourceModel

	// Read Terraform config data into the model
	resp.Diagnostics.Append(req.Config.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	// same implementation as the datasource, but we can't just delegate
	// because of the different request/response types

	v, ok := os.LookupEnv(data.Name.ValueString())
	if !ok {
		resp.Diagnostics.AddError(
			"Not found",
			"The environment variable is not present.",
		)
	}
	data.Value = types.StringValue(v)

	// Save data into ephemeral result data
	resp.Diagnostics.Append(resp.Result.Set(ctx, &data)...)
}
