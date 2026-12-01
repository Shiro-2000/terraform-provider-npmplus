package provider

import (
	"context"

	"github.com/Shiro-2000/terraform-provider-npmplus/internal/client"
	"github.com/hashicorp/terraform-plugin-framework-validators/int64validator"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/int64planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/setplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringdefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

func oneOf(v ...string) validator.String { return stringvalidator.OneOf(v...) }

// ---------------------------------------------------------------------------------------------
// Stream
// ---------------------------------------------------------------------------------------------

type streamModel struct {
	ID                 types.Int64  `tfsdk:"id"`
	IncomingPort       types.Int64  `tfsdk:"incoming_port"`
	ForwardingHost     types.String `tfsdk:"forwarding_host"`
	ForwardingPort     types.Int64  `tfsdk:"forwarding_port"`
	TCPForwarding      types.Bool   `tfsdk:"tcp_forwarding"`
	UDPForwarding      types.Bool   `tfsdk:"udp_forwarding"`
	ProxyProtocol      types.Int64  `tfsdk:"proxy_protocol_forwarding"`
	ProxyTLS           types.Bool   `tfsdk:"proxy_tls"`
	CertificateID      types.Int64  `tfsdk:"certificate_id"`
	AdvancedConfig     types.String `tfsdk:"advanced_config"`
	Description        types.String `tfsdk:"description"`
	Directory          types.String `tfsdk:"directory"`
	MTLSCertificateID  types.Int64  `tfsdk:"mtls_certificate_id"`
	MTLSVerifyOptional types.Bool   `tfsdk:"mtls_verify_client_optional"`
	Enabled            types.Bool   `tfsdk:"enabled"`
}

func NewStreamResource() resource.Resource {
	port := []validator.Int64{int64validator.Between(1, 65535)}
	attrs := map[string]schema.Attribute{
		"id":              idAttr(),
		"incoming_port":   schema.Int64Attribute{Required: true, Description: "Port NPMplus listens on.", Validators: port},
		"forwarding_host": schema.StringAttribute{Required: true, Description: "Upstream host or IP."},
		"forwarding_port": schema.Int64Attribute{Required: true, Description: "Upstream port.", Validators: port},
		"tcp_forwarding":  boolAttr(true, "Forward TCP."),
		"udp_forwarding":  boolAttr(false, "Forward UDP."),
		"proxy_protocol_forwarding": schema.Int64Attribute{
			Optional: true, Computed: true, Default: int64DefaultStatic(0),
			Description: "PROXY protocol: 0 off, 1 v1, 2 v2.",
			Validators:  []validator.Int64{int64validator.OneOf(0, 1, 2)},
		},
		"proxy_tls":                   boolAttr(false, "Use TLS towards the upstream."),
		"certificate_id":              intAttr(0, "Certificate used for TLS termination. 0 disables it."),
		"advanced_config":             strAttr("", "Custom nginx stream configuration."),
		"description":                 strAttr("", "Free-form description."),
		"directory":                   strAttr("", "Directory used to group this stream in the UI."),
		"mtls_certificate_id":         intAttr(0, "mTLS client CA certificate ID. 0 disables mTLS."),
		"mtls_verify_client_optional": boolAttr(false, "Make mTLS client verification optional."),
		"enabled":                     boolAttr(true, "Whether the stream is enabled."),
	}
	return &crud[streamModel, client.Stream]{
		name:    "stream",
		kind:    client.KindStream,
		schema:  schema.Schema{Description: "A NPMplus TCP/UDP stream.", Attributes: attrs},
		id:      func(m *streamModel) int64 { return m.ID.ValueInt64() },
		created: func(a *client.Stream) int64 { return a.ID },
		enabled: func(m *streamModel) bool { return m.Enabled.ValueBool() },
		payload: func(_ context.Context, m *streamModel) (map[string]any, diag.Diagnostics) {
			return map[string]any{
				"incoming_port":                       m.IncomingPort.ValueInt64(),
				"forwarding_host":                     m.ForwardingHost.ValueString(),
				"forwarding_port":                     m.ForwardingPort.ValueInt64(),
				"tcp_forwarding":                      m.TCPForwarding.ValueBool(),
				"udp_forwarding":                      m.UDPForwarding.ValueBool(),
				"npmplus_proxy_protocol_forwarding":   m.ProxyProtocol.ValueInt64(),
				"npmplus_proxy_tls":                   m.ProxyTLS.ValueBool(),
				"certificate_id":                      m.CertificateID.ValueInt64(),
				"npmplus_advanced_config":             m.AdvancedConfig.ValueString(),
				"npmplus_description":                 m.Description.ValueString(),
				"npmplus_directory":                   m.Directory.ValueString(),
				"npmplus_mtls_certificate_id":         m.MTLSCertificateID.ValueInt64(),
				"npmplus_mtls_verify_client_optional": m.MTLSVerifyOptional.ValueBool(),
			}, nil
		},
		apply: func(_ context.Context, m *streamModel, a *client.Stream) diag.Diagnostics {
			m.ID = types.Int64Value(a.ID)
			m.IncomingPort = types.Int64Value(int64(a.IncomingPort))
			m.ForwardingHost = types.StringValue(a.ForwardingHost)
			m.ForwardingPort = types.Int64Value(int64(a.ForwardingPort))
			m.TCPForwarding = types.BoolValue(a.TCPForwarding)
			m.UDPForwarding = types.BoolValue(a.UDPForwarding)
			m.ProxyProtocol = types.Int64Value(a.ProxyProtocol)
			m.ProxyTLS = types.BoolValue(a.ProxyTLS)
			m.CertificateID = types.Int64Value(a.CertificateID)
			m.AdvancedConfig = types.StringValue(a.AdvancedConfig)
			m.Description = types.StringValue(a.Description)
			m.Directory = types.StringValue(a.Directory)
			m.MTLSCertificateID = types.Int64Value(a.MTLSCertificateID)
			m.MTLSVerifyOptional = types.BoolValue(a.MTLSVerifyOptional)
			m.Enabled = types.BoolValue(a.Enabled)
			return nil
		},
	}
}

// ---------------------------------------------------------------------------------------------
// Access list
// ---------------------------------------------------------------------------------------------

type accessListItemModel struct {
	Username types.String `tfsdk:"username"`
	Password types.String `tfsdk:"password"`
}

type accessListClientModel struct {
	Address   types.String `tfsdk:"address"`
	Directive types.String `tfsdk:"directive"`
}

type accessListModel struct {
	ID         types.Int64  `tfsdk:"id"`
	Name       types.String `tfsdk:"name"`
	SatisfyAny types.Bool   `tfsdk:"satisfy_any"`
	PassAuth   types.Bool   `tfsdk:"pass_auth"`
	Items      types.List   `tfsdk:"basic_auth"`
	Clients    types.List   `tfsdk:"clients"`
}

var (
	itemAttrTypes   = map[string]attr.Type{"username": types.StringType, "password": types.StringType}
	clientAttrTypes = map[string]attr.Type{"address": types.StringType, "directive": types.StringType}
)

func NewAccessListResource() resource.Resource {
	attrs := map[string]schema.Attribute{
		"id":          idAttr(),
		"name":        schema.StringAttribute{Required: true, Description: "Name of the access list."},
		"satisfy_any": boolAttr(false, "Grant access if any rule matches (otherwise all must match)."),
		"pass_auth":   boolAttr(false, "Pass the Authorization header to the upstream."),
		"basic_auth": schema.ListNestedAttribute{
			Optional:    true,
			Description: "HTTP basic auth users. NPMplus never returns passwords, so they are kept from configuration.",
			NestedObject: schema.NestedAttributeObject{Attributes: map[string]schema.Attribute{
				"username": schema.StringAttribute{Required: true},
				"password": schema.StringAttribute{Required: true, Sensitive: true},
			}},
		},
		"clients": schema.ListNestedAttribute{
			Optional:    true,
			Description: "IP based allow/deny rules.",
			NestedObject: schema.NestedAttributeObject{Attributes: map[string]schema.Attribute{
				"address":   schema.StringAttribute{Required: true, Description: "IP or CIDR."},
				"directive": schema.StringAttribute{Required: true, Validators: []validator.String{oneOf("allow", "deny")}},
			}},
		},
	}
	return &crud[accessListModel, client.AccessList]{
		name:    "access_list",
		kind:    client.KindAccessList,
		schema:  schema.Schema{Description: "A NPMplus access list.", Attributes: attrs},
		id:      func(m *accessListModel) int64 { return m.ID.ValueInt64() },
		created: func(a *client.AccessList) int64 { return a.ID },
		payload: func(ctx context.Context, m *accessListModel) (map[string]any, diag.Diagnostics) {
			var diags diag.Diagnostics
			items := []map[string]string{}
			if !m.Items.IsNull() && !m.Items.IsUnknown() {
				var im []accessListItemModel
				diags.Append(m.Items.ElementsAs(ctx, &im, false)...)
				for _, i := range im {
					items = append(items, map[string]string{"username": i.Username.ValueString(), "password": i.Password.ValueString()})
				}
			}
			clients := []map[string]string{}
			if !m.Clients.IsNull() && !m.Clients.IsUnknown() {
				var cm []accessListClientModel
				diags.Append(m.Clients.ElementsAs(ctx, &cm, false)...)
				for _, c := range cm {
					clients = append(clients, map[string]string{"address": c.Address.ValueString(), "directive": c.Directive.ValueString()})
				}
			}
			return map[string]any{
				"name":        m.Name.ValueString(),
				"satisfy_any": m.SatisfyAny.ValueBool(),
				"pass_auth":   m.PassAuth.ValueBool(),
				"items":       items,
				"clients":     clients,
			}, diags
		},
		apply: func(ctx context.Context, m *accessListModel, a *client.AccessList) diag.Diagnostics {
			var diags diag.Diagnostics
			m.ID = types.Int64Value(a.ID)
			m.Name = types.StringValue(a.Name)
			m.SatisfyAny = types.BoolValue(a.SatisfyAny)
			m.PassAuth = types.BoolValue(a.PassAuth)

			// Passwords are write-only: carry them over from the prior plan/state by username.
			known := map[string]string{}
			if !m.Items.IsNull() && !m.Items.IsUnknown() {
				var prev []accessListItemModel
				diags.Append(m.Items.ElementsAs(ctx, &prev, false)...)
				for _, p := range prev {
					known[p.Username.ValueString()] = p.Password.ValueString()
				}
			}
			if len(a.Items) > 0 || !m.Items.IsNull() {
				elems := []attr.Value{}
				for _, i := range a.Items {
					o, d := types.ObjectValue(itemAttrTypes, map[string]attr.Value{
						"username": types.StringValue(i.Username),
						"password": types.StringValue(known[i.Username]),
					})
					diags.Append(d...)
					elems = append(elems, o)
				}
				var d diag.Diagnostics
				m.Items, d = types.ListValue(types.ObjectType{AttrTypes: itemAttrTypes}, elems)
				diags.Append(d...)
			}
			if len(a.Clients) > 0 || !m.Clients.IsNull() {
				elems := []attr.Value{}
				for _, c := range a.Clients {
					o, d := types.ObjectValue(clientAttrTypes, map[string]attr.Value{
						"address":   types.StringValue(c.Address),
						"directive": types.StringValue(c.Directive),
					})
					diags.Append(d...)
					elems = append(elems, o)
				}
				var d diag.Diagnostics
				m.Clients, d = types.ListValue(types.ObjectType{AttrTypes: clientAttrTypes}, elems)
				diags.Append(d...)
			}
			return diags
		},
	}
}

// ---------------------------------------------------------------------------------------------
// Certificate (Let's Encrypt)
// ---------------------------------------------------------------------------------------------

type certificateModel struct {
	ID                 types.Int64  `tfsdk:"id"`
	NiceName           types.String `tfsdk:"nice_name"`
	DomainNames        types.Set    `tfsdk:"domain_names"`
	ReuseKey           types.Bool   `tfsdk:"reuse_key"`
	DNSChallenge       types.Bool   `tfsdk:"dns_challenge"`
	DNSProvider        types.String `tfsdk:"dns_provider"`
	DNSCredentials     types.String `tfsdk:"dns_provider_credentials"`
	PropagationSeconds types.Int64  `tfsdk:"propagation_seconds"`
	ExpiresOn          types.String `tfsdk:"expires_on"`
}

func NewCertificateResource() resource.Resource {
	attrs := map[string]schema.Attribute{
		"id":        idAttr(),
		"nice_name": schema.StringAttribute{Optional: true, Computed: true, Description: "Display name.", PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown(), stringplanmodifier.RequiresReplace()}},
		"domain_names": schema.SetAttribute{
			ElementType: types.StringType, Required: true,
			Description:   "Domains on the certificate. Changing them replaces the certificate.",
			PlanModifiers: []planmodifier.Set{setplanmodifier.RequiresReplace()},
		},
		"reuse_key":     boolAttrReplace(false, "Reuse the private key on renewal."),
		"dns_challenge": boolAttrReplace(false, "Use the DNS-01 challenge."),
		"dns_provider": schema.StringAttribute{
			Optional: true, Computed: true, Default: stringdefault.StaticString(""),
			Description:   "certbot DNS plugin name, e.g. cloudflare.",
			PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()},
		},
		"dns_provider_credentials": schema.StringAttribute{
			Optional: true, Sensitive: true,
			Description:   "certbot credentials file content for the DNS provider.",
			PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()},
		},
		"propagation_seconds": schema.Int64Attribute{
			Optional: true, Computed: true, Default: int64DefaultStatic(0),
			Description:   "Seconds to wait for DNS propagation. 0 uses the plugin default.",
			PlanModifiers: []planmodifier.Int64{int64planmodifier.RequiresReplace()},
		},
		"expires_on": schema.StringAttribute{Computed: true, Description: "Expiry timestamp reported by NPMplus."},
	}
	return &crud[certificateModel, client.Certificate]{
		name:    "certificate",
		kind:    client.KindCertificate,
		schema:  schema.Schema{Description: "A Let's Encrypt certificate requested through NPMplus. Certificates cannot be edited in place, so every change replaces them.", Attributes: attrs},
		id:      func(m *certificateModel) int64 { return m.ID.ValueInt64() },
		created: func(a *client.Certificate) int64 { return a.ID },
		payload: func(ctx context.Context, m *certificateModel) (map[string]any, diag.Diagnostics) {
			domains, d := setToStrings(ctx, m.DomainNames)
			body := map[string]any{
				"provider":                    "letsencrypt",
				"domain_names":                domains,
				"npmplus_reuse_key":           m.ReuseKey.ValueBool(),
				"npmplus_dns_challenge":       m.DNSChallenge.ValueBool(),
				"npmplus_dns_provider":        m.DNSProvider.ValueString(),
				"npmplus_propagation_seconds": m.PropagationSeconds.ValueInt64(),
			}
			if !m.NiceName.IsNull() && !m.NiceName.IsUnknown() {
				body["nice_name"] = m.NiceName.ValueString()
			}
			if !m.DNSCredentials.IsNull() {
				body["npmplus_dns_provider_credentials"] = m.DNSCredentials.ValueString()
			}
			return body, d
		},
		apply: func(ctx context.Context, m *certificateModel, a *client.Certificate) diag.Diagnostics {
			var d diag.Diagnostics
			m.ID = types.Int64Value(a.ID)
			m.NiceName = types.StringValue(a.NiceName)
			m.DomainNames, d = stringsToSet(ctx, a.DomainNames)
			m.ReuseKey = types.BoolValue(a.ReuseKey)
			m.DNSChallenge = types.BoolValue(a.DNSChallenge)
			m.DNSProvider = types.StringValue(a.DNSProvider)
			m.PropagationSeconds = types.Int64Value(a.PropagationSeconds)
			m.ExpiresOn = types.StringValue(a.ExpiresOn)
			return d
		},
	}
}
