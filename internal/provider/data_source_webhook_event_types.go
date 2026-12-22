package provider

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/jianyuan/terraform-plugin-framework-utils/fwschema"
	"github.com/jianyuan/terraform-provider-porkbun/internal/apiclient"
	"github.com/jianyuan/terraform-provider-porkbun/internal/fwdiag"
	supertypes "github.com/orange-cloudavenue/terraform-plugin-framework-supertypes"
)

type WebhookEventTypesDataSourceModel struct {
	EventTypes supertypes.SetValueOf[string] `tfsdk:"event_types"`
}

func NewWebhookEventTypesDataSource() datasource.DataSource {
	return &WebhookEventTypesDataSource{}
}

var _ datasource.DataSource = &WebhookEventTypesDataSource{}

type WebhookEventTypesDataSource struct {
	baseDataSource
}

func (d *WebhookEventTypesDataSource) Metadata(ctx context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_webhook_event_types"
}

func (d *WebhookEventTypesDataSource) Schema(ctx context.Context, req datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = fwschema.Describe(ctx, schema.Schema{
		MarkdownDescription: "List the event types a `porkbun_webhook` can subscribe to.",
		Attributes: map[string]schema.Attribute{
			"event_types": schema.SetAttribute{
				MarkdownDescription: "The available event types, such as `domain.registered`.",
				CustomType:          supertypes.NewSetTypeOf[string](ctx),
				Computed:            true,
			},
		},
	}, fwschema.DefaultSteps()...)
}

func (d *WebhookEventTypesDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var data WebhookEventTypesDataSourceModel

	httpResp, err := d.client.WebhookEventTypesWithResponse(ctx, nil)
	if err != nil {
		resp.Diagnostics.Append(fwdiag.NewClientReadError(err))
		return
	} else if !apiclient.IsOK(httpResp) {
		resp.Diagnostics.Append(fwdiag.NewClientReadHTTPResponseError(httpResp))
		return
	} else if httpResp.JSON200.EventTypes == nil {
		resp.Diagnostics.AddError("Client error", "Unable to read, got no event types")
		return
	}

	data.EventTypes = supertypes.NewSetValueOfSlice(ctx, *httpResp.JSON200.EventTypes)

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}
