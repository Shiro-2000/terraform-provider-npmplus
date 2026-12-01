package client

import (
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"
)

// FlexInt decodes integers that NPMplus sometimes serialises as strings (stream ports).
type FlexInt int64

func (f *FlexInt) UnmarshalJSON(b []byte) error {
	s := strings.Trim(string(b), `"`)
	if s == "" || s == "null" {
		*f = 0
		return nil
	}
	n, err := strconv.ParseInt(s, 10, 64)
	if err != nil {
		return fmt.Errorf("invalid integer %q", s)
	}
	*f = FlexInt(n)
	return nil
}

type Location struct {
	Path           string  `json:"path"`
	LocationType   string  `json:"location_type"`
	ForwardScheme  string  `json:"forward_scheme"`
	ForwardHost    string  `json:"forward_host"`
	ForwardPort    *int64  `json:"forward_port"`
	AdvancedConfig string  `json:"advanced_config"`
	AccessListIDs  []int64 `json:"npmplus_access_list_ids"`
	AccessListType string  `json:"npmplus_access_list_type"`
}

type ProxyHost struct {
	ID                  int64      `json:"id"`
	DomainNames         []string   `json:"domain_names"`
	ForwardScheme       string     `json:"forward_scheme"`
	ForwardHost         string     `json:"forward_host"`
	ForwardPort         *int64     `json:"forward_port"`
	CertificateID       int64      `json:"certificate_id"`
	SSLForced           bool       `json:"ssl_forced"`
	HSTSEnabled         bool       `json:"hsts_enabled"`
	HSTSSubdomains      bool       `json:"hsts_subdomains"`
	HTTP3Support        bool       `json:"npmplus_http3_support"`
	HTTP2Support        bool       `json:"http2_support"`
	BlockExploits       bool       `json:"block_exploits"`
	TrustForwardedProto bool       `json:"trust_forwarded_proto"`
	CachingEnabled      bool       `json:"caching_enabled"`
	WebsocketUpgrade    bool       `json:"allow_websocket_upgrade"`
	DisableURISanitise  bool       `json:"npmplus_disable_uri_sanitisation"`
	SpoofHostHeader     bool       `json:"npmplus_spoof_host_header"`
	AccessListIDs       []int64    `json:"npmplus_access_list_ids"`
	AccessListType      string     `json:"npmplus_access_list_type"`
	Noindex             bool       `json:"npmplus_noindex"`
	CrowdsecAppsec      bool       `json:"npmplus_crowdsec_appsec"`
	ProxyRequestBuffer  bool       `json:"npmplus_proxy_request_buffering"`
	ProxyResponseBuffer bool       `json:"npmplus_proxy_response_buffering"`
	UpstreamCompression bool       `json:"npmplus_upstream_compression"`
	Fancyindex          bool       `json:"npmplus_fancyindex"`
	XFrameOptions       string     `json:"npmplus_x_frame_options"`
	AuthRequest         string     `json:"npmplus_auth_request"`
	AuthRequestUpstream string     `json:"npmplus_auth_request_upstream"`
	AdvancedConfig      string     `json:"advanced_config"`
	LocationConfig      string     `json:"npmplus_location_config"`
	Directory           string     `json:"npmplus_directory"`
	MTLSCertificateID   int64      `json:"npmplus_mtls_certificate_id"`
	MTLSVerifyOptional  bool       `json:"npmplus_mtls_verify_client_optional"`
	Enabled             bool       `json:"enabled"`
	Locations           []Location `json:"locations"`
}

type RedirectionHost struct {
	ID                 int64    `json:"id"`
	DomainNames        []string `json:"domain_names"`
	ForwardHTTPCode    int64    `json:"forward_http_code"`
	ForwardScheme      string   `json:"forward_scheme"`
	ForwardDomainName  string   `json:"forward_domain_name"`
	PreservePath       bool     `json:"preserve_path"`
	CertificateID      int64    `json:"certificate_id"`
	SSLForced          bool     `json:"ssl_forced"`
	HSTSEnabled        bool     `json:"hsts_enabled"`
	HSTSSubdomains     bool     `json:"hsts_subdomains"`
	HTTP3Support       bool     `json:"npmplus_http3_support"`
	HTTP2Support       bool     `json:"http2_support"`
	BlockExploits      bool     `json:"block_exploits"`
	AdvancedConfig     string   `json:"advanced_config"`
	Directory          string   `json:"npmplus_directory"`
	MTLSCertificateID  int64    `json:"npmplus_mtls_certificate_id"`
	MTLSVerifyOptional bool     `json:"npmplus_mtls_verify_client_optional"`
	Enabled            bool     `json:"enabled"`
}

type DeadHost struct {
	ID                 int64    `json:"id"`
	DomainNames        []string `json:"domain_names"`
	CertificateID      int64    `json:"certificate_id"`
	SSLForced          bool     `json:"ssl_forced"`
	HSTSEnabled        bool     `json:"hsts_enabled"`
	HSTSSubdomains     bool     `json:"hsts_subdomains"`
	HTTP3Support       bool     `json:"npmplus_http3_support"`
	HTTP2Support       bool     `json:"http2_support"`
	AdvancedConfig     string   `json:"advanced_config"`
	Directory          string   `json:"npmplus_directory"`
	MTLSCertificateID  int64    `json:"npmplus_mtls_certificate_id"`
	MTLSVerifyOptional bool     `json:"npmplus_mtls_verify_client_optional"`
	Enabled            bool     `json:"enabled"`
}

type Stream struct {
	ID                 int64   `json:"id"`
	IncomingPort       FlexInt `json:"incoming_port"`
	ForwardingHost     string  `json:"forwarding_host"`
	ForwardingPort     FlexInt `json:"forwarding_port"`
	TCPForwarding      bool    `json:"tcp_forwarding"`
	UDPForwarding      bool    `json:"udp_forwarding"`
	ProxyProtocol      int64   `json:"npmplus_proxy_protocol_forwarding"`
	ProxyTLS           bool    `json:"npmplus_proxy_tls"`
	CertificateID      int64   `json:"certificate_id"`
	AdvancedConfig     string  `json:"npmplus_advanced_config"`
	Description        string  `json:"npmplus_description"`
	Directory          string  `json:"npmplus_directory"`
	MTLSCertificateID  int64   `json:"npmplus_mtls_certificate_id"`
	MTLSVerifyOptional bool    `json:"npmplus_mtls_verify_client_optional"`
	Enabled            bool    `json:"enabled"`
}

type AccessListItem struct {
	Username string `json:"username"`
	Password string `json:"password,omitempty"`
}

type AccessListClient struct {
	Address   string `json:"address"`
	Directive string `json:"directive"`
}

type AccessList struct {
	ID         int64              `json:"id"`
	Name       string             `json:"name"`
	SatisfyAny bool               `json:"satisfy_any"`
	PassAuth   bool               `json:"pass_auth"`
	Items      []AccessListItem   `json:"items"`
	Clients    []AccessListClient `json:"clients"`
}

type Certificate struct {
	ID                 int64    `json:"id"`
	Provider           string   `json:"provider"`
	NiceName           string   `json:"nice_name"`
	DomainNames        []string `json:"domain_names"`
	ExpiresOn          string   `json:"expires_on"`
	ReuseKey           bool     `json:"npmplus_reuse_key"`
	DNSChallenge       bool     `json:"npmplus_dns_challenge"`
	DNSProvider        string   `json:"npmplus_dns_provider"`
	PropagationSeconds int64    `json:"npmplus_propagation_seconds"`
}

// Kind identifies the REST collection of a resource type.
type Kind string

const (
	KindProxyHost       Kind = "/api/nginx/proxy-hosts"
	KindRedirectionHost Kind = "/api/nginx/redirection-hosts"
	KindDeadHost        Kind = "/api/nginx/dead-hosts"
	KindStream          Kind = "/api/nginx/streams"
	KindAccessList      Kind = "/api/nginx/access-lists"
	KindCertificate     Kind = "/api/nginx/certificates"
)

func (k Kind) item(id int64) string { return fmt.Sprintf("%s/%d", k, id) }

// Create posts payload and decodes the created object into out.
func (c *Client) Create(k Kind, payload map[string]any, out any) error {
	if err := c.filter(k, http.MethodPost, false, payload); err != nil {
		return err
	}
	return c.Do(http.MethodPost, string(k), payload, out)
}

func (c *Client) Get(k Kind, id int64, out any) error {
	return c.Do(http.MethodGet, k.item(id), nil, out)
}

func (c *Client) Update(k Kind, id int64, payload map[string]any, out any) error {
	if err := c.filter(k, http.MethodPut, true, payload); err != nil {
		return err
	}
	return c.Do(http.MethodPut, k.item(id), payload, out)
}

// Delete removes an object; an already missing object is not an error.
func (c *Client) Delete(k Kind, id int64) error {
	err := c.Do(http.MethodDelete, k.item(id), nil, nil)
	if IsNotFound(err) {
		return nil
	}
	return err
}

// SetEnabled toggles hosts and streams through the /enable and /disable endpoints.
func (c *Client) SetEnabled(k Kind, id int64, enabled bool) error {
	action := "disable"
	if enabled {
		action = "enable"
	}
	return c.Do(http.MethodPost, k.item(id)+"/"+action, nil, nil)
}

func IsNotFound(err error) bool { return errors.Is(err, ErrNotFound) }
