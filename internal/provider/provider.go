package provider

import (
	"context"
	"os"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/function"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/provider"
	"github.com/hashicorp/terraform-plugin-framework/provider/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-log/tflog"

	"github.com/mento/terraform-provider-stytch-b2b/internal/provider/datasources"
	"github.com/mento/terraform-provider-stytch-b2b/internal/provider/resources"
	"github.com/mento/terraform-provider-stytch-b2b/internal/provider/shared"
)

var _ provider.Provider = (*StytchB2BProvider)(nil)

// StytchB2BProvider implements the Terraform provider wiring for the Stytch B2B API.
type StytchB2BProvider struct {
	version string
}

// Provider configuration model.
type stytchB2BProviderModel struct {
	B2BLiveSecret types.String `tfsdk:"b2b_live_secret"`
	B2BTestSecret types.String `tfsdk:"b2b_test_secret"`
}

func (p *StytchB2BProvider) Metadata(ctx context.Context, req provider.MetadataRequest, resp *provider.MetadataResponse) {
	resp.TypeName = "stytchb2b"
	resp.Version = p.version
}

func (p *StytchB2BProvider) Schema(ctx context.Context, req provider.SchemaRequest, resp *provider.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Interact with Stytch's B2B Auth API for organizations.",
		Attributes: map[string]schema.Attribute{
			"b2b_live_secret": schema.StringAttribute{
				Description: "Stytch B2B live project secret. Optional if provided via STYTCH_B2B_LIVE_SECRET or per-resource project_secret.",
				Optional:    true,
				Sensitive:   true,
			},
			"b2b_test_secret": schema.StringAttribute{
				Description: "Stytch B2B test project secret. Optional if provided via STYTCH_B2B_TEST_SECRET or per-resource project_secret.",
				Optional:    true,
				Sensitive:   true,
			},
		},
	}
}

func (p *StytchB2BProvider) Configure(ctx context.Context, req provider.ConfigureRequest, resp *provider.ConfigureResponse) {
	tflog.Info(ctx, "Configuring the Stytch B2B provider")

	var config stytchB2BProviderModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)

	if config.B2BLiveSecret.IsUnknown() {
		resp.Diagnostics.AddAttributeError(
			path.Root("b2b_live_secret"),
			"Unknown live secret",
			"The provider cannot use an unknown value for b2b_live_secret. Remove the dependency or provide a concrete value.",
		)
	}
	if config.B2BTestSecret.IsUnknown() {
		resp.Diagnostics.AddAttributeError(
			path.Root("b2b_test_secret"),
			"Unknown test secret",
			"The provider cannot use an unknown value for b2b_test_secret. Remove the dependency or provide a concrete value.",
		)
	}

	if resp.Diagnostics.HasError() {
		return
	}

	liveSecret := os.Getenv("STYTCH_B2B_LIVE_SECRET")
	testSecret := os.Getenv("STYTCH_B2B_TEST_SECRET")

	if !config.B2BLiveSecret.IsNull() {
		liveSecret = config.B2BLiveSecret.ValueString()
	}
	if !config.B2BTestSecret.IsNull() {
		testSecret = config.B2BTestSecret.ValueString()
	}

	if liveSecret != "" {
		ctx = tflog.SetField(ctx, "b2b_live_secret", "set")
		ctx = tflog.MaskFieldValuesWithFieldKeys(ctx, "b2b_live_secret")
	}
	if testSecret != "" {
		ctx = tflog.SetField(ctx, "b2b_test_secret", "set")
		ctx = tflog.MaskFieldValuesWithFieldKeys(ctx, "b2b_test_secret")
	}

	cfg := &shared.ProviderConfig{
		B2BLiveSecret: liveSecret,
		B2BTestSecret: testSecret,
	}

	resp.DataSourceData = cfg
	resp.ResourceData = cfg
}

func (p *StytchB2BProvider) Resources(ctx context.Context) []func() resource.Resource {
	return []func() resource.Resource{
		resources.NewOrganizationResource,
	}
}

func (p *StytchB2BProvider) DataSources(ctx context.Context) []func() datasource.DataSource {
	return []func() datasource.DataSource{
		datasources.NewOrganizationDataSource,
		datasources.NewOrganizationsDataSource,
	}
}

func (p *StytchB2BProvider) Functions(ctx context.Context) []func() function.Function {
	return nil
}

func New(version string) func() provider.Provider {
	return func() provider.Provider {
		return &StytchB2BProvider{version: version}
	}
}
