package provider

import (
	"context"
	"fmt"
	"strconv"

	"github.com/Shiro-2000/terraform-provider-npmplus/internal/client"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/booldefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/boolplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/defaults"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/int64default"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/int64planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringdefault"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// base is embedded by every resource and receives the configured API client.
type base struct{ client *client.Client }

func (b *base) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}
	c, ok := req.ProviderData.(*client.Client)
	if !ok {
		resp.Diagnostics.AddError("Unexpected provider data", fmt.Sprintf("got %T, expected *client.Client", req.ProviderData))
		return
	}
	b.client = c
}

func importByID(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	id, err := strconv.ParseInt(req.ID, 10, 64)
	if err != nil {
		resp.Diagnostics.AddError("Invalid import ID", "expected the numeric NPMplus ID, got "+req.ID)
		return
	}
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), id)...)
}

// ---- schema helpers -------------------------------------------------------------------------

func idAttr() schema.Attribute {
	return schema.Int64Attribute{
		Computed:      true,
		Description:   "NPMplus ID of the object.",
		PlanModifiers: []planmodifier.Int64{int64planmodifier.UseStateForUnknown()},
	}
}

func boolAttr(def bool, desc string) schema.Attribute {
	return schema.BoolAttribute{Optional: true, Computed: true, Default: booldefault.StaticBool(def), Description: desc}
}

func intAttr(def int64, desc string) schema.Attribute {
	return schema.Int64Attribute{Optional: true, Computed: true, Default: int64default.StaticInt64(def), Description: desc}
}

func strAttr(def string, desc string) schema.Attribute {
	return schema.StringAttribute{Optional: true, Computed: true, Default: stringdefault.StaticString(def), Description: desc}
}

// hostCommonAttrs are shared by proxy, redirection and dead hosts.
func hostCommonAttrs(attrs map[string]schema.Attribute) map[string]schema.Attribute {
	attrs["id"] = idAttr()
	attrs["domain_names"] = schema.SetAttribute{ElementType: types.StringType, Required: true, Description: "Domain names served by this host."}
	attrs["certificate_id"] = intAttr(0, "ID of the certificate (npmplus_certificate.x.id). 0 means no TLS.")
	attrs["ssl_forced"] = boolAttr(false, "Redirect HTTP to HTTPS.")
	attrs["hsts_enabled"] = boolAttr(false, "Send the HSTS header.")
	attrs["hsts_subdomains"] = boolAttr(false, "Apply HSTS to subdomains.")
	attrs["http3_support"] = boolAttr(false, "Enable HTTP/3 (QUIC).")
	attrs["http2_support"] = boolAttr(false, "Enable HTTP/2.")
	attrs["advanced_config"] = strAttr("", "Custom nginx configuration.")
	attrs["directory"] = strAttr("", "Directory used to group this host in the UI.")
	attrs["mtls_certificate_id"] = intAttr(0, "ID of the mTLS client CA certificate. 0 disables mTLS.")
	attrs["mtls_verify_client_optional"] = boolAttr(false, "Make mTLS client verification optional.")
	attrs["enabled"] = boolAttr(true, "Whether the object is enabled.")
	return attrs
}

// ---- value helpers --------------------------------------------------------------------------

func stringsToSet(ctx context.Context, in []string) (types.Set, diag.Diagnostics) {
	return types.SetValueFrom(ctx, types.StringType, in)
}

func setToStrings(ctx context.Context, in types.Set) ([]string, diag.Diagnostics) {
	out := []string{}
	if in.IsNull() || in.IsUnknown() {
		return out, nil
	}
	d := in.ElementsAs(ctx, &out, false)
	return out, d
}

func intsToList(ctx context.Context, in []int64) (types.List, diag.Diagnostics) {
	if in == nil {
		in = []int64{}
	}
	return types.ListValueFrom(ctx, types.Int64Type, in)
}

func listToInts(ctx context.Context, in types.List) ([]int64, diag.Diagnostics) {
	out := []int64{}
	if in.IsNull() || in.IsUnknown() {
		return out, nil
	}
	d := in.ElementsAs(ctx, &out, false)
	return out, d
}

// notFoundRemove drops the resource from state when NPMplus no longer has it.
func notFoundRemove(ctx context.Context, err error, resp *resource.ReadResponse) bool {
	if client.IsNotFound(err) {
		resp.State.RemoveResource(ctx)
		return true
	}
	return false
}

func stringdefaultStatic(s string) defaults.String { return stringdefault.StaticString(s) }
func stringdefaultHTTP() defaults.String           { return stringdefault.StaticString("http") }
func int64DefaultStatic(i int64) defaults.Int64    { return int64default.StaticInt64(i) }

func boolAttrReplace(def bool, desc string) schema.Attribute {
	return schema.BoolAttribute{
		Optional: true, Computed: true, Default: booldefault.StaticBool(def), Description: desc,
		PlanModifiers: []planmodifier.Bool{boolplanmodifier.RequiresReplace()},
	}
}
