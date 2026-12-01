package provider

import (
	"context"
	"os"
	"strconv"

	"github.com/Shiro-2000/terraform-provider-npmplus/internal/client"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/provider"
	"github.com/hashicorp/terraform-plugin-framework/provider/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var _ provider.Provider = &npmplusProvider{}

type npmplusProvider struct{ version string }

func New(version string) func() provider.Provider {
	return func() provider.Provider { return &npmplusProvider{version: version} }
}

type providerModel struct {
	URL      types.String `tfsdk:"url"`
	Username types.String `tfsdk:"username"`
	Password types.String `tfsdk:"password"`
	TOTPCode types.String `tfsdk:"totp_code"`
	Insecure types.Bool   `tfsdk:"insecure"`
	CACert   types.String `tfsdk:"ca_cert"`
}

func (p *npmplusProvider) Metadata(_ context.Context, _ provider.MetadataRequest, resp *provider.MetadataResponse) {
	resp.TypeName = "npmplus"
	resp.Version = p.version
}

func (p *npmplusProvider) Schema(_ context.Context, _ provider.SchemaRequest, resp *provider.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Manages NPMplus (https://github.com/ZoeyVid/NPMplus). The provider logs in with the user's " +
			"credentials and authenticates every request with the httpOnly session cookie NPMplus issues.",
		Attributes: map[string]schema.Attribute{
			"url": schema.StringAttribute{
				Optional:    true,
				Description: "Base URL of NPMplus, e.g. https://npm.example.com:81. Defaults to env NPMPLUS_URL. NPMplus only issues its session cookie over https.",
			},
			"username": schema.StringAttribute{
				Optional:    true,
				Description: "Login e-mail address. Defaults to env NPMPLUS_USERNAME.",
			},
			"password": schema.StringAttribute{
				Optional:    true,
				Sensitive:   true,
				Description: "Login password. Defaults to env NPMPLUS_PASSWORD.",
			},
			"totp_code": schema.StringAttribute{
				Optional:    true,
				Sensitive:   true,
				Description: "Current TOTP code, only needed if the user has 2FA enabled. Defaults to env NPMPLUS_TOTP_CODE.",
			},
			"insecure": schema.BoolAttribute{
				Optional:    true,
				Description: "Skip TLS certificate verification (self-signed NPMplus certificate). Defaults to env NPMPLUS_INSECURE.",
			},
			"ca_cert": schema.StringAttribute{
				Optional:    true,
				Description: "PEM encoded CA certificate to trust in addition to the system roots.",
			},
		},
	}
}

func envOr(v types.String, env string) string {
	if !v.IsNull() && !v.IsUnknown() {
		return v.ValueString()
	}
	return os.Getenv(env)
}

func (p *npmplusProvider) Configure(ctx context.Context, req provider.ConfigureRequest, resp *provider.ConfigureResponse) {
	var cfg providerModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &cfg)...)
	if resp.Diagnostics.HasError() {
		return
	}

	c := client.Config{
		URL:      envOr(cfg.URL, "NPMPLUS_URL"),
		Username: envOr(cfg.Username, "NPMPLUS_USERNAME"),
		Password: envOr(cfg.Password, "NPMPLUS_PASSWORD"),
		TOTPCode: envOr(cfg.TOTPCode, "NPMPLUS_TOTP_CODE"),
	}
	if !cfg.Insecure.IsNull() && !cfg.Insecure.IsUnknown() {
		c.InsecureSkipVerify = cfg.Insecure.ValueBool()
	} else if b, err := strconv.ParseBool(os.Getenv("NPMPLUS_INSECURE")); err == nil {
		c.InsecureSkipVerify = b
	}
	if !cfg.CACert.IsNull() && !cfg.CACert.IsUnknown() {
		c.CACertPEM = []byte(cfg.CACert.ValueString())
	}

	if c.URL == "" || c.Username == "" || c.Password == "" {
		resp.Diagnostics.AddError("Missing configuration",
			"url, username and password (or NPMPLUS_URL, NPMPLUS_USERNAME, NPMPLUS_PASSWORD) are required.")
		return
	}

	cl, err := client.New(c)
	if err != nil {
		resp.Diagnostics.AddError("Invalid configuration", err.Error())
		return
	}
	if err := cl.Login(); err != nil {
		resp.Diagnostics.AddError("Unable to authenticate against NPMplus", err.Error())
		return
	}
	resp.ResourceData = cl
	resp.DataSourceData = cl
}

func (p *npmplusProvider) Resources(_ context.Context) []func() resource.Resource {
	return []func() resource.Resource{
		NewProxyHostResource,
		NewRedirectionHostResource,
		NewDeadHostResource,
		NewStreamResource,
		NewAccessListResource,
		NewCertificateResource,
	}
}

func (p *npmplusProvider) DataSources(_ context.Context) []func() datasource.DataSource {
	return nil
}
