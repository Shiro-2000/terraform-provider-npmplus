package provider

import (
	"context"

	"github.com/Shiro-2000/terraform-provider-npmplus/internal/client"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/listdefault"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-framework/types/basetypes"
)

// ---------------------------------------------------------------------------------------------
// Proxy host
// ---------------------------------------------------------------------------------------------

type locationModel struct {
	Path           types.String `tfsdk:"path"`
	LocationType   types.String `tfsdk:"location_type"`
	ForwardScheme  types.String `tfsdk:"forward_scheme"`
	ForwardHost    types.String `tfsdk:"forward_host"`
	ForwardPort    types.Int64  `tfsdk:"forward_port"`
	AdvancedConfig types.String `tfsdk:"advanced_config"`
	AccessListType types.String `tfsdk:"access_list_type"`
	AccessListIDs  types.List   `tfsdk:"access_list_ids"`
}

var locationAttrTypes = map[string]attr.Type{
	"path":             types.StringType,
	"location_type":    types.StringType,
	"forward_scheme":   types.StringType,
	"forward_host":     types.StringType,
	"forward_port":     types.Int64Type,
	"advanced_config":  types.StringType,
	"access_list_type": types.StringType,
	"access_list_ids":  types.ListType{ElemType: types.Int64Type},
}

type proxyHostModel struct {
	ID                  types.Int64  `tfsdk:"id"`
	DomainNames         types.Set    `tfsdk:"domain_names"`
	ForwardScheme       types.String `tfsdk:"forward_scheme"`
	ForwardHost         types.String `tfsdk:"forward_host"`
	ForwardPort         types.Int64  `tfsdk:"forward_port"`
	CertificateID       types.Int64  `tfsdk:"certificate_id"`
	SSLForced           types.Bool   `tfsdk:"ssl_forced"`
	HSTSEnabled         types.Bool   `tfsdk:"hsts_enabled"`
	HSTSSubdomains      types.Bool   `tfsdk:"hsts_subdomains"`
	HTTP3Support        types.Bool   `tfsdk:"http3_support"`
	HTTP2Support        types.Bool   `tfsdk:"http2_support"`
	AccessListIDs       types.List   `tfsdk:"access_list_ids"`
	AccessListType      types.String `tfsdk:"access_list_type"`
	Noindex             types.Bool   `tfsdk:"noindex"`
	BlockExploits       types.Bool   `tfsdk:"block_exploits"`
	TrustForwardedProto types.Bool   `tfsdk:"trust_forwarded_proto"`
	CachingEnabled      types.Bool   `tfsdk:"caching_enabled"`
	WebsocketUpgrade    types.Bool   `tfsdk:"allow_websocket_upgrade"`
	DisableURISanitise  types.Bool   `tfsdk:"disable_uri_sanitisation"`
	SpoofHostHeader     types.Bool   `tfsdk:"spoof_host_header"`
	CrowdsecAppsec      types.Bool   `tfsdk:"crowdsec_appsec_disabled"`
	ProxyRequestBuffer  types.Bool   `tfsdk:"proxy_request_buffering_disabled"`
	ProxyResponseBuffer types.Bool   `tfsdk:"proxy_response_buffering_disabled"`
	UpstreamCompression types.Bool   `tfsdk:"upstream_compression"`
	Fancyindex          types.Bool   `tfsdk:"fancyindex"`
	XFrameOptions       types.String `tfsdk:"x_frame_options"`
	AuthRequest         types.String `tfsdk:"auth_request"`
	AuthRequestUpstream types.String `tfsdk:"auth_request_upstream"`
	AdvancedConfig      types.String `tfsdk:"advanced_config"`
	LocationConfig      types.String `tfsdk:"location_config"`
	Directory           types.String `tfsdk:"directory"`
	MTLSCertificateID   types.Int64  `tfsdk:"mtls_certificate_id"`
	MTLSVerifyOptional  types.Bool   `tfsdk:"mtls_verify_client_optional"`
	Enabled             types.Bool   `tfsdk:"enabled"`
	Locations           types.List   `tfsdk:"locations"`
}

func int64OrNil(v types.Int64) any {
	if v.IsNull() || v.IsUnknown() {
		return nil
	}
	return v.ValueInt64()
}

func NewProxyHostResource() resource.Resource {
	attrs := hostCommonAttrs(map[string]schema.Attribute{
		"forward_scheme": schema.StringAttribute{
			Optional: true, Computed: true, Default: stringdefaultHTTP(),
			Description: "Upstream scheme: http, https, path, empty, grpc or grpcs.",
			Validators:  []validator.String{oneOf("http", "https", "path", "empty", "grpc", "grpcs")},
		},
		"forward_host": schema.StringAttribute{Required: true, Description: "Upstream host name or IP."},
		"forward_port": schema.Int64Attribute{Optional: true, Description: "Upstream port. May be omitted for the path/empty schemes."},
		"access_list_ids": schema.ListAttribute{
			ElementType: types.Int64Type, Optional: true, Computed: true,
			Default:     listdefault.StaticValue(types.ListValueMust(types.Int64Type, []attr.Value{})),
			Description: "IDs of access lists applied to the host (see npmplus_access_list).",
		},
		"access_list_type": schema.StringAttribute{
			Optional: true, Computed: true, Default: stringdefaultStatic("public"),
			Description: "public or custom (custom uses access_list_ids).",
			Validators:  []validator.String{oneOf("public", "custom")},
		},
		"noindex":                           boolAttr(false, "Send a noindex header and block some crawlers."),
		"block_exploits":                    boolAttr(false, "Block common exploits."),
		"trust_forwarded_proto":             boolAttr(false, "Trust the X-Forwarded-Proto header from the client."),
		"caching_enabled":                   boolAttr(false, "Enable asset caching."),
		"allow_websocket_upgrade":           boolAttr(false, "Allow WebSocket upgrades."),
		"disable_uri_sanitisation":          boolAttr(false, "Disable URI sanitisation."),
		"spoof_host_header":                 boolAttr(false, "Spoof the Host header towards the upstream."),
		"crowdsec_appsec_disabled":          boolAttr(false, "Disable CrowdSec AppSec for this host."),
		"proxy_request_buffering_disabled":  boolAttr(false, "Disable request buffering."),
		"proxy_response_buffering_disabled": boolAttr(false, "Disable response buffering."),
		"upstream_compression":              boolAttr(false, "Let the upstream compress responses."),
		"fancyindex":                        boolAttr(false, "Enable fancyindex."),
		"x_frame_options": schema.StringAttribute{
			Optional: true, Computed: true, Default: stringdefaultStatic("DENY"),
			Description: "DENY, SAMEORIGIN, upstream or none.",
			Validators:  []validator.String{oneOf("DENY", "SAMEORIGIN", "upstream", "none")},
		},
		"auth_request": schema.StringAttribute{
			Optional: true, Computed: true, Default: stringdefaultStatic("none"),
			Description: "none, anubis, tinyauth, oauth2proxy, voidauth, authelia, authentik or authentik-send-basic-auth.",
			Validators: []validator.String{oneOf("none", "anubis", "tinyauth", "oauth2proxy", "voidauth",
				"authelia", "authentik", "authentik-send-basic-auth")},
		},
		"auth_request_upstream": strAttr("", "Upstream URL of the auth_request provider, e.g. http://host:port."),
		"location_config":       strAttr("", "Custom nginx configuration placed in the location block."),
		"locations": schema.ListNestedAttribute{
			Optional:    true,
			Description: "Custom locations.",
			NestedObject: schema.NestedAttributeObject{Attributes: map[string]schema.Attribute{
				"path":          schema.StringAttribute{Required: true, Description: "Location path, e.g. /api."},
				"location_type": strAttr("", `Match modifier: "", "@", "= ", "~ ", "~* " or "^~ ".`),
				"forward_scheme": schema.StringAttribute{
					Required: true, Description: "Upstream scheme.",
					Validators: []validator.String{oneOf("http", "https", "path", "empty", "grpc", "grpcs")},
				},
				"forward_host":    schema.StringAttribute{Required: true, Description: "Upstream host."},
				"forward_port":    schema.Int64Attribute{Optional: true, Description: "Upstream port."},
				"advanced_config": strAttr("", "Custom nginx configuration for the location."),
				"access_list_type": schema.StringAttribute{
					Optional: true, Computed: true, Default: stringdefaultStatic("global"),
					Description: "global, public or custom.",
					Validators:  []validator.String{oneOf("global", "public", "custom")},
				},
				"access_list_ids": schema.ListAttribute{
					ElementType: types.Int64Type, Optional: true, Computed: true,
					Default:     listdefault.StaticValue(types.ListValueMust(types.Int64Type, []attr.Value{})),
					Description: "Access list IDs when access_list_type is custom.",
				},
			}},
		},
	})

	return &crud[proxyHostModel, client.ProxyHost]{
		name:    "proxy_host",
		kind:    client.KindProxyHost,
		schema:  schema.Schema{Description: "A NPMplus proxy host.", Attributes: attrs},
		id:      func(m *proxyHostModel) int64 { return m.ID.ValueInt64() },
		created: func(a *client.ProxyHost) int64 { return a.ID },
		enabled: func(m *proxyHostModel) bool { return m.Enabled.ValueBool() },
		payload: func(ctx context.Context, m *proxyHostModel) (map[string]any, diag.Diagnostics) {
			var diags diag.Diagnostics
			domains, d := setToStrings(ctx, m.DomainNames)
			diags.Append(d...)
			acl, d := listToInts(ctx, m.AccessListIDs)
			diags.Append(d...)

			locs := []map[string]any{}
			if !m.Locations.IsNull() && !m.Locations.IsUnknown() {
				var lm []locationModel
				diags.Append(m.Locations.ElementsAs(ctx, &lm, false)...)
				for _, l := range lm {
					ids, d := listToInts(ctx, l.AccessListIDs)
					diags.Append(d...)
					locs = append(locs, map[string]any{
						"path":                     l.Path.ValueString(),
						"location_type":            l.LocationType.ValueString(),
						"forward_scheme":           l.ForwardScheme.ValueString(),
						"forward_host":             l.ForwardHost.ValueString(),
						"forward_port":             int64OrNil(l.ForwardPort),
						"advanced_config":          l.AdvancedConfig.ValueString(),
						"npmplus_access_list_ids":  ids,
						"npmplus_access_list_type": l.AccessListType.ValueString(),
					})
				}
			}
			return map[string]any{
				"domain_names":                        domains,
				"forward_scheme":                      m.ForwardScheme.ValueString(),
				"forward_host":                        m.ForwardHost.ValueString(),
				"forward_port":                        int64OrNil(m.ForwardPort),
				"certificate_id":                      m.CertificateID.ValueInt64(),
				"ssl_forced":                          m.SSLForced.ValueBool(),
				"hsts_enabled":                        m.HSTSEnabled.ValueBool(),
				"hsts_subdomains":                     m.HSTSSubdomains.ValueBool(),
				"npmplus_http3_support":               m.HTTP3Support.ValueBool(),
				"http2_support":                       m.HTTP2Support.ValueBool(),
				"npmplus_access_list_ids":             acl,
				"npmplus_access_list_type":            m.AccessListType.ValueString(),
				"npmplus_noindex":                     m.Noindex.ValueBool(),
				"block_exploits":                      m.BlockExploits.ValueBool(),
				"trust_forwarded_proto":               m.TrustForwardedProto.ValueBool(),
				"caching_enabled":                     m.CachingEnabled.ValueBool(),
				"allow_websocket_upgrade":             m.WebsocketUpgrade.ValueBool(),
				"npmplus_disable_uri_sanitisation":    m.DisableURISanitise.ValueBool(),
				"npmplus_spoof_host_header":           m.SpoofHostHeader.ValueBool(),
				"npmplus_crowdsec_appsec":             m.CrowdsecAppsec.ValueBool(),
				"npmplus_proxy_request_buffering":     m.ProxyRequestBuffer.ValueBool(),
				"npmplus_proxy_response_buffering":    m.ProxyResponseBuffer.ValueBool(),
				"npmplus_upstream_compression":        m.UpstreamCompression.ValueBool(),
				"npmplus_fancyindex":                  m.Fancyindex.ValueBool(),
				"npmplus_x_frame_options":             m.XFrameOptions.ValueString(),
				"npmplus_auth_request":                m.AuthRequest.ValueString(),
				"npmplus_auth_request_upstream":       m.AuthRequestUpstream.ValueString(),
				"advanced_config":                     m.AdvancedConfig.ValueString(),
				"npmplus_location_config":             m.LocationConfig.ValueString(),
				"npmplus_directory":                   m.Directory.ValueString(),
				"npmplus_mtls_certificate_id":         m.MTLSCertificateID.ValueInt64(),
				"npmplus_mtls_verify_client_optional": m.MTLSVerifyOptional.ValueBool(),
				"locations":                           locs,
			}, diags
		},
		apply: func(ctx context.Context, m *proxyHostModel, a *client.ProxyHost) diag.Diagnostics {
			var diags, d diag.Diagnostics
			m.ID = types.Int64Value(a.ID)
			m.DomainNames, d = stringsToSet(ctx, a.DomainNames)
			diags.Append(d...)
			m.ForwardScheme = types.StringValue(a.ForwardScheme)
			m.ForwardHost = types.StringValue(a.ForwardHost)
			m.ForwardPort = types.Int64PointerValue(a.ForwardPort)
			m.CertificateID = types.Int64Value(a.CertificateID)
			m.SSLForced = types.BoolValue(a.SSLForced)
			m.HSTSEnabled = types.BoolValue(a.HSTSEnabled)
			m.HSTSSubdomains = types.BoolValue(a.HSTSSubdomains)
			m.HTTP3Support = types.BoolValue(a.HTTP3Support)
			m.HTTP2Support = types.BoolValue(a.HTTP2Support)
			m.AccessListIDs, d = intsToList(ctx, a.AccessListIDs)
			diags.Append(d...)
			m.AccessListType = types.StringValue(a.AccessListType)
			m.Noindex = types.BoolValue(a.Noindex)
			m.BlockExploits = types.BoolValue(a.BlockExploits)
			m.TrustForwardedProto = types.BoolValue(a.TrustForwardedProto)
			m.CachingEnabled = types.BoolValue(a.CachingEnabled)
			m.WebsocketUpgrade = types.BoolValue(a.WebsocketUpgrade)
			m.DisableURISanitise = types.BoolValue(a.DisableURISanitise)
			m.SpoofHostHeader = types.BoolValue(a.SpoofHostHeader)
			m.CrowdsecAppsec = types.BoolValue(a.CrowdsecAppsec)
			m.ProxyRequestBuffer = types.BoolValue(a.ProxyRequestBuffer)
			m.ProxyResponseBuffer = types.BoolValue(a.ProxyResponseBuffer)
			m.UpstreamCompression = types.BoolValue(a.UpstreamCompression)
			m.Fancyindex = types.BoolValue(a.Fancyindex)
			m.XFrameOptions = types.StringValue(a.XFrameOptions)
			m.AuthRequest = types.StringValue(a.AuthRequest)
			m.AuthRequestUpstream = types.StringValue(a.AuthRequestUpstream)
			m.AdvancedConfig = types.StringValue(a.AdvancedConfig)
			m.LocationConfig = types.StringValue(a.LocationConfig)
			m.Directory = types.StringValue(a.Directory)
			m.MTLSCertificateID = types.Int64Value(a.MTLSCertificateID)
			m.MTLSVerifyOptional = types.BoolValue(a.MTLSVerifyOptional)
			m.Enabled = types.BoolValue(a.Enabled)

			if len(a.Locations) == 0 && m.Locations.IsNull() {
				return diags
			}
			elems := make([]attr.Value, 0, len(a.Locations))
			for _, l := range a.Locations {
				ids, d := intsToList(ctx, l.AccessListIDs)
				diags.Append(d...)
				obj, d := types.ObjectValue(locationAttrTypes, map[string]attr.Value{
					"path":             types.StringValue(l.Path),
					"location_type":    types.StringValue(l.LocationType),
					"forward_scheme":   types.StringValue(l.ForwardScheme),
					"forward_host":     types.StringValue(l.ForwardHost),
					"forward_port":     types.Int64PointerValue(l.ForwardPort),
					"advanced_config":  types.StringValue(l.AdvancedConfig),
					"access_list_type": types.StringValue(l.AccessListType),
					"access_list_ids":  ids,
				})
				diags.Append(d...)
				elems = append(elems, obj)
			}
			m.Locations, d = types.ListValue(types.ObjectType{AttrTypes: locationAttrTypes}, elems)
			diags.Append(d...)
			return diags
		},
	}
}

// ---------------------------------------------------------------------------------------------
// Redirection host
// ---------------------------------------------------------------------------------------------

type redirectionHostModel struct {
	ID                 types.Int64  `tfsdk:"id"`
	DomainNames        types.Set    `tfsdk:"domain_names"`
	ForwardHTTPCode    types.Int64  `tfsdk:"forward_http_code"`
	ForwardScheme      types.String `tfsdk:"forward_scheme"`
	ForwardDomainName  types.String `tfsdk:"forward_domain_name"`
	PreservePath       types.Bool   `tfsdk:"preserve_path"`
	BlockExploits      types.Bool   `tfsdk:"block_exploits"`
	CertificateID      types.Int64  `tfsdk:"certificate_id"`
	SSLForced          types.Bool   `tfsdk:"ssl_forced"`
	HSTSEnabled        types.Bool   `tfsdk:"hsts_enabled"`
	HSTSSubdomains     types.Bool   `tfsdk:"hsts_subdomains"`
	HTTP3Support       types.Bool   `tfsdk:"http3_support"`
	HTTP2Support       types.Bool   `tfsdk:"http2_support"`
	AdvancedConfig     types.String `tfsdk:"advanced_config"`
	Directory          types.String `tfsdk:"directory"`
	MTLSCertificateID  types.Int64  `tfsdk:"mtls_certificate_id"`
	MTLSVerifyOptional types.Bool   `tfsdk:"mtls_verify_client_optional"`
	Enabled            types.Bool   `tfsdk:"enabled"`
}

func NewRedirectionHostResource() resource.Resource {
	attrs := hostCommonAttrs(map[string]schema.Attribute{
		"forward_http_code": intAttr(301, "HTTP redirect status code (300-308)."),
		"forward_scheme": schema.StringAttribute{
			Optional: true, Computed: true, Default: stringdefaultStatic("auto"),
			Description: "auto, $scheme, http or https.",
			Validators:  []validator.String{oneOf("auto", "$scheme", "http", "https")},
		},
		"forward_domain_name": schema.StringAttribute{Required: true, Description: "Domain to redirect to."},
		"preserve_path":       boolAttr(true, "Keep the request path when redirecting."),
		"block_exploits":      boolAttr(false, "Block common exploits."),
	})
	return &crud[redirectionHostModel, client.RedirectionHost]{
		name:    "redirection_host",
		kind:    client.KindRedirectionHost,
		schema:  schema.Schema{Description: "A NPMplus redirection host.", Attributes: attrs},
		id:      func(m *redirectionHostModel) int64 { return m.ID.ValueInt64() },
		created: func(a *client.RedirectionHost) int64 { return a.ID },
		enabled: func(m *redirectionHostModel) bool { return m.Enabled.ValueBool() },
		payload: func(ctx context.Context, m *redirectionHostModel) (map[string]any, diag.Diagnostics) {
			domains, d := setToStrings(ctx, m.DomainNames)
			return map[string]any{
				"domain_names":                        domains,
				"forward_http_code":                   m.ForwardHTTPCode.ValueInt64(),
				"forward_scheme":                      m.ForwardScheme.ValueString(),
				"forward_domain_name":                 m.ForwardDomainName.ValueString(),
				"preserve_path":                       m.PreservePath.ValueBool(),
				"block_exploits":                      m.BlockExploits.ValueBool(),
				"certificate_id":                      m.CertificateID.ValueInt64(),
				"ssl_forced":                          m.SSLForced.ValueBool(),
				"hsts_enabled":                        m.HSTSEnabled.ValueBool(),
				"hsts_subdomains":                     m.HSTSSubdomains.ValueBool(),
				"npmplus_http3_support":               m.HTTP3Support.ValueBool(),
				"http2_support":                       m.HTTP2Support.ValueBool(),
				"advanced_config":                     m.AdvancedConfig.ValueString(),
				"npmplus_directory":                   m.Directory.ValueString(),
				"npmplus_mtls_certificate_id":         m.MTLSCertificateID.ValueInt64(),
				"npmplus_mtls_verify_client_optional": m.MTLSVerifyOptional.ValueBool(),
			}, d
		},
		apply: func(ctx context.Context, m *redirectionHostModel, a *client.RedirectionHost) diag.Diagnostics {
			var d diag.Diagnostics
			m.ID = types.Int64Value(a.ID)
			m.DomainNames, d = stringsToSet(ctx, a.DomainNames)
			m.ForwardHTTPCode = types.Int64Value(a.ForwardHTTPCode)
			m.ForwardScheme = types.StringValue(a.ForwardScheme)
			m.ForwardDomainName = types.StringValue(a.ForwardDomainName)
			m.PreservePath = types.BoolValue(a.PreservePath)
			m.BlockExploits = types.BoolValue(a.BlockExploits)
			m.CertificateID = types.Int64Value(a.CertificateID)
			m.SSLForced = types.BoolValue(a.SSLForced)
			m.HSTSEnabled = types.BoolValue(a.HSTSEnabled)
			m.HSTSSubdomains = types.BoolValue(a.HSTSSubdomains)
			m.HTTP3Support = types.BoolValue(a.HTTP3Support)
			m.HTTP2Support = types.BoolValue(a.HTTP2Support)
			m.AdvancedConfig = types.StringValue(a.AdvancedConfig)
			m.Directory = types.StringValue(a.Directory)
			m.MTLSCertificateID = types.Int64Value(a.MTLSCertificateID)
			m.MTLSVerifyOptional = types.BoolValue(a.MTLSVerifyOptional)
			m.Enabled = types.BoolValue(a.Enabled)
			return d
		},
	}
}

// ---------------------------------------------------------------------------------------------
// Dead (404) host
// ---------------------------------------------------------------------------------------------

type deadHostModel struct {
	ID                 types.Int64  `tfsdk:"id"`
	DomainNames        types.Set    `tfsdk:"domain_names"`
	CertificateID      types.Int64  `tfsdk:"certificate_id"`
	SSLForced          types.Bool   `tfsdk:"ssl_forced"`
	HSTSEnabled        types.Bool   `tfsdk:"hsts_enabled"`
	HSTSSubdomains     types.Bool   `tfsdk:"hsts_subdomains"`
	HTTP3Support       types.Bool   `tfsdk:"http3_support"`
	HTTP2Support       types.Bool   `tfsdk:"http2_support"`
	AdvancedConfig     types.String `tfsdk:"advanced_config"`
	Directory          types.String `tfsdk:"directory"`
	MTLSCertificateID  types.Int64  `tfsdk:"mtls_certificate_id"`
	MTLSVerifyOptional types.Bool   `tfsdk:"mtls_verify_client_optional"`
	Enabled            types.Bool   `tfsdk:"enabled"`
}

func NewDeadHostResource() resource.Resource {
	attrs := hostCommonAttrs(map[string]schema.Attribute{})
	return &crud[deadHostModel, client.DeadHost]{
		name:    "dead_host",
		kind:    client.KindDeadHost,
		schema:  schema.Schema{Description: "A NPMplus 404 host.", Attributes: attrs},
		id:      func(m *deadHostModel) int64 { return m.ID.ValueInt64() },
		created: func(a *client.DeadHost) int64 { return a.ID },
		enabled: func(m *deadHostModel) bool { return m.Enabled.ValueBool() },
		payload: func(ctx context.Context, m *deadHostModel) (map[string]any, diag.Diagnostics) {
			domains, d := setToStrings(ctx, m.DomainNames)
			return map[string]any{
				"domain_names":                        domains,
				"certificate_id":                      m.CertificateID.ValueInt64(),
				"ssl_forced":                          m.SSLForced.ValueBool(),
				"hsts_enabled":                        m.HSTSEnabled.ValueBool(),
				"hsts_subdomains":                     m.HSTSSubdomains.ValueBool(),
				"npmplus_http3_support":               m.HTTP3Support.ValueBool(),
				"http2_support":                       m.HTTP2Support.ValueBool(),
				"advanced_config":                     m.AdvancedConfig.ValueString(),
				"npmplus_directory":                   m.Directory.ValueString(),
				"npmplus_mtls_certificate_id":         m.MTLSCertificateID.ValueInt64(),
				"npmplus_mtls_verify_client_optional": m.MTLSVerifyOptional.ValueBool(),
			}, d
		},
		apply: func(ctx context.Context, m *deadHostModel, a *client.DeadHost) diag.Diagnostics {
			var d diag.Diagnostics
			m.ID = types.Int64Value(a.ID)
			m.DomainNames, d = stringsToSet(ctx, a.DomainNames)
			m.CertificateID = types.Int64Value(a.CertificateID)
			m.SSLForced = types.BoolValue(a.SSLForced)
			m.HSTSEnabled = types.BoolValue(a.HSTSEnabled)
			m.HSTSSubdomains = types.BoolValue(a.HSTSSubdomains)
			m.HTTP3Support = types.BoolValue(a.HTTP3Support)
			m.HTTP2Support = types.BoolValue(a.HTTP2Support)
			m.AdvancedConfig = types.StringValue(a.AdvancedConfig)
			m.Directory = types.StringValue(a.Directory)
			m.MTLSCertificateID = types.Int64Value(a.MTLSCertificateID)
			m.MTLSVerifyOptional = types.BoolValue(a.MTLSVerifyOptional)
			m.Enabled = types.BoolValue(a.Enabled)
			return d
		},
	}
}

var _ = basetypes.StringValue{}
