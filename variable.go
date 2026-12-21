// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package knockmapi

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"slices"
	"time"

	"github.com/knocklabs/knock-mgmt-go/internal/apijson"
	"github.com/knocklabs/knock-mgmt-go/internal/apiquery"
	"github.com/knocklabs/knock-mgmt-go/internal/requestconfig"
	"github.com/knocklabs/knock-mgmt-go/option"
	"github.com/knocklabs/knock-mgmt-go/packages/pagination"
	"github.com/knocklabs/knock-mgmt-go/packages/param"
	"github.com/knocklabs/knock-mgmt-go/packages/respjson"
)

// VariableService contains methods and other services that help with interacting
// with the knock mgmt API.
//
// Note, unlike clients, this service does not read variables from the environment
// automatically. You should not instantiate this service directly, and instead use
// the [NewVariableService] method instead.
type VariableService struct {
	Options []option.RequestOption
}

// NewVariableService generates a new service that applies the given options to
// each request. These options are applied after the parent client's options (if
// there is one), and before any request-specific options.
func NewVariableService(opts ...option.RequestOption) (r VariableService) {
	r = VariableService{}
	r.Options = opts
	return
}

// Returns a single variable by key with per-environment value overrides.
func (r *VariableService) Get(ctx context.Context, key string, opts ...option.RequestOption) (res *Variable, err error) {
	opts = slices.Concat(r.Options, opts)
	if key == "" {
		err = errors.New("missing required key parameter")
		return nil, err
	}
	path := fmt.Sprintf("v1/variables/%s", key)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, nil, &res, opts...)
	return res, err
}

// Returns a list of variables. When an environment is specified, returns a
// paginated list of that environment's variables, each with its `owner` and
// `environment`. Otherwise, returns every project-scoped variable with its
// per-environment overrides in `environment_values`, in a single page that ignores
// the pagination parameters.
func (r *VariableService) List(ctx context.Context, query VariableListParams, opts ...option.RequestOption) (res *pagination.EntriesCursor[Variable], err error) {
	var raw *http.Response
	opts = slices.Concat(r.Options, opts)
	opts = append([]option.RequestOption{option.WithResponseInto(&raw)}, opts...)
	path := "v1/variables"
	cfg, err := requestconfig.NewRequestConfig(ctx, http.MethodGet, path, query, &res, opts...)
	if err != nil {
		return nil, err
	}
	err = cfg.Execute()
	if err != nil {
		return nil, err
	}
	res.SetPageConfig(cfg, raw)
	return res, nil
}

// Returns a list of variables. When an environment is specified, returns a
// paginated list of that environment's variables, each with its `owner` and
// `environment`. Otherwise, returns every project-scoped variable with its
// per-environment overrides in `environment_values`, in a single page that ignores
// the pagination parameters.
func (r *VariableService) ListAutoPaging(ctx context.Context, query VariableListParams, opts ...option.RequestOption) *pagination.EntriesCursorAutoPager[Variable] {
	return pagination.NewEntriesCursorAutoPager(r.List(ctx, query, opts...))
}

// Deletes a variable and all of its environment overrides. When an environment is
// specified, only the override for that environment is cleared, so the default
// value applies there.
func (r *VariableService) Delete(ctx context.Context, key string, body VariableDeleteParams, opts ...option.RequestOption) (err error) {
	opts = slices.Concat(r.Options, opts)
	opts = append([]option.RequestOption{option.WithHeader("Accept", "*/*")}, opts...)
	if key == "" {
		err = errors.New("missing required key parameter")
		return err
	}
	path := fmt.Sprintf("v1/variables/%s", key)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodDelete, path, body, nil, opts...)
	return err
}

// Creates or updates a variable by key, along with its per-environment overrides.
// On an update, any attribute or environment that is omitted or null is left
// unchanged, and an empty string unsets it. The response never includes the value
// of a secret variable.
func (r *VariableService) Upsert(ctx context.Context, key string, body VariableUpsertParams, opts ...option.RequestOption) (res *Variable, err error) {
	opts = slices.Concat(r.Options, opts)
	if key == "" {
		err = errors.New("missing required key parameter")
		return nil, err
	}
	path := fmt.Sprintf("v1/variables/%s", key)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPut, path, body, &res, opts...)
	return res, err
}

// An environment variable object.
type Variable struct {
	// The timestamp of when the variable was created.
	InsertedAt time.Time `json:"inserted_at" api:"required" format:"date-time"`
	// The key of the variable.
	Key string `json:"key" api:"required"`
	// The type of the variable.
	//
	// Any of "public", "secret".
	Type VariableType `json:"type" api:"required"`
	// The timestamp of when the variable was last updated.
	UpdatedAt time.Time `json:"updated_at" api:"required" format:"date-time"`
	// The description of the variable.
	Description string `json:"description" api:"nullable"`
	// The slug of the environment the value belongs to. Only present for
	// environment-scoped responses.
	Environment string `json:"environment"`
	// A map of environment slugs to their override values. Only present for
	// project-scoped responses.
	EnvironmentValues map[string]string `json:"environment_values"`
	// Whether the variable was created by a user or is managed by Knock (`system`).
	// Only present for environment-scoped responses.
	//
	// Any of "user", "system".
	Owner VariableOwner `json:"owner"`
	// The default value of the variable. For secret variables, this is obfuscated.
	Value string `json:"value" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		InsertedAt        respjson.Field
		Key               respjson.Field
		Type              respjson.Field
		UpdatedAt         respjson.Field
		Description       respjson.Field
		Environment       respjson.Field
		EnvironmentValues respjson.Field
		Owner             respjson.Field
		Value             respjson.Field
		ExtraFields       map[string]respjson.Field
		raw               string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r Variable) RawJSON() string { return r.JSON.raw }
func (r *Variable) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The type of the variable.
type VariableType string

const (
	VariableTypePublic VariableType = "public"
	VariableTypeSecret VariableType = "secret"
)

// Whether the variable was created by a user or is managed by Knock (`system`).
// Only present for environment-scoped responses.
type VariableOwner string

const (
	VariableOwnerUser   VariableOwner = "user"
	VariableOwnerSystem VariableOwner = "system"
)

type VariableListParams struct {
	// The cursor to fetch entries after.
	After param.Opt[string] `query:"after,omitzero" json:"-"`
	// The cursor to fetch entries before.
	Before param.Opt[string] `query:"before,omitzero" json:"-"`
	// The slug of a branch to use. When `environment` is omitted, the branch is
	// resolved from Development after the account default is injected. When
	// `environment` is supplied, it must be `"development"`.
	Branch param.Opt[string] `query:"branch,omitzero" json:"-"`
	// The environment slug. When omitted, the account's default environment is used
	// for authorization while the response remains project-scoped.
	Environment param.Opt[string] `query:"environment,omitzero" json:"-"`
	// The number of entries to fetch per-page.
	Limit param.Opt[int64] `query:"limit,omitzero" json:"-"`
	// Filter variables by type. Supports 'public' or 'secret'.
	//
	// Any of "public", "secret".
	Type VariableListParamsType `query:"type,omitzero" json:"-"`
	paramObj
}

// URLQuery serializes [VariableListParams]'s query parameters as `url.Values`.
func (r VariableListParams) URLQuery() (v url.Values, err error) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatBrackets,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}

// Filter variables by type. Supports 'public' or 'secret'.
type VariableListParamsType string

const (
	VariableListParamsTypePublic VariableListParamsType = "public"
	VariableListParamsTypeSecret VariableListParamsType = "secret"
)

type VariableDeleteParams struct {
	// The environment slug. When provided, only the variable's override for this
	// environment is cleared. When omitted, the whole variable is deleted, which
	// requires `variables:manage` in the account's default environment and in every
	// environment with an override.
	Environment param.Opt[string] `query:"environment,omitzero" json:"-"`
	paramObj
}

// URLQuery serializes [VariableDeleteParams]'s query parameters as `url.Values`.
func (r VariableDeleteParams) URLQuery() (v url.Values, err error) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatBrackets,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}

type VariableUpsertParams struct {
	// The type of the variable. Required, and it cannot be changed after the variable
	// is created.
	//
	// Any of "public", "secret".
	Type VariableUpsertParamsType `json:"type,omitzero" api:"required"`
	// The description of the variable. When omitted or null on an update, the existing
	// description is kept. An empty string clears it.
	Description param.Opt[string] `json:"description,omitzero"`
	// The default value of the variable. Required when creating a variable, unless
	// `environment_values` sets a value for at least one environment. When omitted or
	// null on an update, the existing value is kept. An empty string clears the
	// default value.
	Value param.Opt[string] `json:"value,omitzero"`
	// A map of root environment slugs to override values. An environment that is
	// omitted or null is left unchanged. An empty string clears the override, so the
	// default value applies.
	EnvironmentValues map[string]string `json:"environment_values,omitzero"`
	paramObj
}

func (r VariableUpsertParams) MarshalJSON() (data []byte, err error) {
	type shadow VariableUpsertParams
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *VariableUpsertParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The type of the variable. Required, and it cannot be changed after the variable
// is created.
type VariableUpsertParamsType string

const (
	VariableUpsertParamsTypePublic VariableUpsertParamsType = "public"
	VariableUpsertParamsTypeSecret VariableUpsertParamsType = "secret"
)
