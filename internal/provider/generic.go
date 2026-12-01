package provider

import (
	"context"

	"github.com/Shiro-2000/terraform-provider-npmplus/internal/client"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
)

// crud implements the whole resource lifecycle for an NPMplus REST collection.
//
// M is the Terraform model, A the API object. Every write is followed by a GET so the
// state always reflects what NPMplus actually stored.
type crud[M any, A any] struct {
	base
	name   string
	kind   client.Kind
	schema schema.Schema

	// payload turns the planned model into the request body.
	payload func(ctx context.Context, m *M) (map[string]any, diag.Diagnostics)
	// apply copies the API object into the model. The model still holds the prior
	// plan/state, which is needed for write-only values such as passwords.
	apply func(ctx context.Context, m *M, a *A) diag.Diagnostics
	// id returns the NPMplus ID stored in the model (0 if unknown).
	id func(m *M) int64
	// created returns the ID of a freshly created API object.
	created func(a *A) int64
	// enabled is nil for kinds that cannot be toggled (certificates, access lists).
	enabled func(m *M) bool
}

func (r *crud[M, A]) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_" + r.name
}

func (r *crud[M, A]) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = r.schema
}

func (r *crud[M, A]) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	importByID(ctx, req, resp)
}

func (r *crud[M, A]) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan M
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	body, d := r.payload(ctx, &plan)
	resp.Diagnostics.Append(d...)
	if resp.Diagnostics.HasError() {
		return
	}

	var made A
	if err := r.client.Create(r.kind, body, &made); err != nil {
		resp.Diagnostics.AddError("Error creating "+r.name, err.Error())
		return
	}
	id := r.created(&made)

	var cur A
	if r.enabled != nil && !r.enabled(&plan) {
		if err := r.client.SetEnabled(r.kind, id, false); err != nil {
			resp.Diagnostics.AddError("Error disabling "+r.name, err.Error())
		}
	}
	if err := r.client.Get(r.kind, id, &cur); err != nil {
		resp.Diagnostics.AddError("Error reading "+r.name, err.Error())
		return
	}
	resp.Diagnostics.Append(r.apply(ctx, &plan, &cur)...)
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *crud[M, A]) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state M
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	var cur A
	if err := r.client.Get(r.kind, r.id(&state), &cur); err != nil {
		if notFoundRemove(ctx, err, resp) {
			return
		}
		resp.Diagnostics.AddError("Error reading "+r.name, err.Error())
		return
	}
	resp.Diagnostics.Append(r.apply(ctx, &state, &cur)...)
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func (r *crud[M, A]) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan, state M
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	id := r.id(&state)
	body, d := r.payload(ctx, &plan)
	resp.Diagnostics.Append(d...)
	if resp.Diagnostics.HasError() {
		return
	}
	if err := r.client.Update(r.kind, id, body, nil); err != nil {
		resp.Diagnostics.AddError("Error updating "+r.name, err.Error())
		return
	}
	if r.enabled != nil && r.enabled(&plan) != r.enabled(&state) {
		if err := r.client.SetEnabled(r.kind, id, r.enabled(&plan)); err != nil {
			resp.Diagnostics.AddError("Error toggling "+r.name, err.Error())
			return
		}
	}
	var cur A
	if err := r.client.Get(r.kind, id, &cur); err != nil {
		resp.Diagnostics.AddError("Error reading "+r.name, err.Error())
		return
	}
	resp.Diagnostics.Append(r.apply(ctx, &plan, &cur)...)
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *crud[M, A]) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state M
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if err := r.client.Delete(r.kind, r.id(&state)); err != nil {
		resp.Diagnostics.AddError("Error deleting "+r.name, err.Error())
	}
}
