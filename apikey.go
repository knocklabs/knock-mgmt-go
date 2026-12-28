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

// API keys authenticate requests to the Knock API in an environment.
//
// APIKeyService contains methods and other services that help with interacting
// with the knock mgmt API.
//
// Note, unlike clients, this service does not read variables from the environment
// automatically. You should not instantiate this service directly, and instead use
// the [NewAPIKeyService] method instead.
type APIKeyService struct {
	Options []option.RequestOption
}

// NewAPIKeyService generates a new service that applies the given options to each
// request. These options are applied after the parent client's options (if there
// is one), and before any request-specific options.
func NewAPIKeyService(opts ...option.RequestOption) (r APIKeyService) {
	r = APIKeyService{}
	r.Options = opts
	return
}

// Creates an API key in an environment. The response includes the `key` itself,
// which is only returned this once. A `public` key gets the `user` scope when the
// environment has a signing key or already has a `user`-scoped public key, and the
// `environment` scope otherwise.
func (r *APIKeyService) New(ctx context.Context, params APIKeyNewParams, opts ...option.RequestOption) (res *APIKey, err error) {
	opts = slices.Concat(r.Options, opts)
	path := "v1/api_keys"
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, params, &res, opts...)
	return res, err
}

// Returns a paginated list of the API keys in an environment, most recent first.
// The keys themselves are never returned, only an obfuscated form of each.
// Branches use the API keys of the environment they're based on.
func (r *APIKeyService) List(ctx context.Context, query APIKeyListParams, opts ...option.RequestOption) (res *pagination.EntriesCursor[APIKey], err error) {
	var raw *http.Response
	opts = slices.Concat(r.Options, opts)
	opts = append([]option.RequestOption{option.WithResponseInto(&raw)}, opts...)
	path := "v1/api_keys"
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

// Returns a paginated list of the API keys in an environment, most recent first.
// The keys themselves are never returned, only an obfuscated form of each.
// Branches use the API keys of the environment they're based on.
func (r *APIKeyService) ListAutoPaging(ctx context.Context, query APIKeyListParams, opts ...option.RequestOption) *pagination.EntriesCursorAutoPager[APIKey] {
	return pagination.NewEntriesCursorAutoPager(r.List(ctx, query, opts...))
}

// Permanently deletes an API key. The key stops working immediately, so any
// integration still using it will fail. A revoked key can't be restored.
func (r *APIKeyService) Delete(ctx context.Context, id string, body APIKeyDeleteParams, opts ...option.RequestOption) (err error) {
	opts = slices.Concat(r.Options, opts)
	opts = append([]option.RequestOption{option.WithHeader("Accept", "*/*")}, opts...)
	if id == "" {
		err = errors.New("missing required id parameter")
		return err
	}
	path := fmt.Sprintf("v1/api_keys/%s", id)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodDelete, path, body, nil, opts...)
	return err
}

// Given an authenticated service token, exchanges it for an API key that can be
// used to make requests to the public API. Returns the environment's secret key by
// default. Pass `type=public` to get its public key instead, for client-side
// integrations.
func (r *APIKeyService) Exchange(ctx context.Context, body APIKeyExchangeParams, opts ...option.RequestOption) (res *APIKeyExchangeResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	path := "v1/api_keys/exchange"
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, body, &res, opts...)
	return res, err
}

// An API key that authenticates requests to the Knock API in an environment.
type APIKey struct {
	// The unique identifier for the API key.
	ID string `json:"id" api:"required" format:"uuid"`
	// The timestamp of when the API key was created.
	CreatedAt time.Time `json:"created_at" api:"required" format:"date-time"`
	// The name of the API key. `null` when the key was created without one.
	Name string `json:"name" api:"required"`
	// The API key with everything but its prefix and last 4 characters hidden, to help
	// you recognize it.
	ObfuscatedKey string `json:"obfuscated_key" api:"required"`
	// What the API key can access. An `environment` key can be used without a user
	// token. A `user` key needs a user token signed with the environment's signing
	// key, and can only act for that user. Secret keys are always `environment`.
	//
	// Any of "environment", "user".
	Scope APIKeyScope `json:"scope" api:"required"`
	// The type of the API key. Use `secret` keys on your server only, and `public`
	// keys in client-side code.
	//
	// Any of "secret", "public".
	Type APIKeyType `json:"type" api:"required"`
	// The timestamp of when the API key was last updated.
	UpdatedAt time.Time `json:"updated_at" api:"required" format:"date-time"`
	// The API key itself, to send as the bearer token in requests to the Knock API.
	// Only returned when the API key is created.
	Key string `json:"key"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID            respjson.Field
		CreatedAt     respjson.Field
		Name          respjson.Field
		ObfuscatedKey respjson.Field
		Scope         respjson.Field
		Type          respjson.Field
		UpdatedAt     respjson.Field
		Key           respjson.Field
		ExtraFields   map[string]respjson.Field
		raw           string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r APIKey) RawJSON() string { return r.JSON.raw }
func (r *APIKey) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// What the API key can access. An `environment` key can be used without a user
// token. A `user` key needs a user token signed with the environment's signing
// key, and can only act for that user. Secret keys are always `environment`.
type APIKeyScope string

const (
	APIKeyScopeEnvironment APIKeyScope = "environment"
	APIKeyScopeUser        APIKeyScope = "user"
)

// The type of the API key. Use `secret` keys on your server only, and `public`
// keys in client-side code.
type APIKeyType string

const (
	APIKeyTypeSecret APIKeyType = "secret"
	APIKeyTypePublic APIKeyType = "public"
)

// Returns an API key that can be used to make requests to the public API.
type APIKeyExchangeResponse struct {
	// The API key exchanged from the service token, of the requested `type`.
	APIKey string `json:"api_key" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		APIKey      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r APIKeyExchangeResponse) RawJSON() string { return r.JSON.raw }
func (r *APIKeyExchangeResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type APIKeyNewParams struct {
	// A name that helps you recognize the API key.
	Name string `json:"name" api:"required"`
	// The type of API key to create. Use `secret` keys on your server only, and
	// `public` keys in client-side code.
	//
	// Any of "secret", "public".
	Type APIKeyNewParamsType `json:"type,omitzero" api:"required"`
	// The environment slug. When omitted, the account's default environment is used.
	Environment param.Opt[string] `query:"environment,omitzero" json:"-"`
	paramObj
}

func (r APIKeyNewParams) MarshalJSON() (data []byte, err error) {
	type shadow APIKeyNewParams
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *APIKeyNewParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// URLQuery serializes [APIKeyNewParams]'s query parameters as `url.Values`.
func (r APIKeyNewParams) URLQuery() (v url.Values, err error) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatBrackets,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}

// The type of API key to create. Use `secret` keys on your server only, and
// `public` keys in client-side code.
type APIKeyNewParamsType string

const (
	APIKeyNewParamsTypeSecret APIKeyNewParamsType = "secret"
	APIKeyNewParamsTypePublic APIKeyNewParamsType = "public"
)

type APIKeyListParams struct {
	// The cursor to fetch entries after.
	After param.Opt[string] `query:"after,omitzero" json:"-"`
	// The cursor to fetch entries before.
	Before param.Opt[string] `query:"before,omitzero" json:"-"`
	// The environment slug. When omitted, the account's default environment is used.
	Environment param.Opt[string] `query:"environment,omitzero" json:"-"`
	// The number of entries to fetch per-page.
	Limit param.Opt[int64] `query:"limit,omitzero" json:"-"`
	// Filter API keys by type: `secret` or `public`.
	//
	// Any of "secret", "public".
	Type APIKeyListParamsType `query:"type,omitzero" json:"-"`
	paramObj
}

// URLQuery serializes [APIKeyListParams]'s query parameters as `url.Values`.
func (r APIKeyListParams) URLQuery() (v url.Values, err error) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatBrackets,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}

// Filter API keys by type: `secret` or `public`.
type APIKeyListParamsType string

const (
	APIKeyListParamsTypeSecret APIKeyListParamsType = "secret"
	APIKeyListParamsTypePublic APIKeyListParamsType = "public"
)

type APIKeyDeleteParams struct {
	// The environment slug. When omitted, the account's default environment is used.
	Environment param.Opt[string] `query:"environment,omitzero" json:"-"`
	paramObj
}

// URLQuery serializes [APIKeyDeleteParams]'s query parameters as `url.Values`.
func (r APIKeyDeleteParams) URLQuery() (v url.Values, err error) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatBrackets,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}

type APIKeyExchangeParams struct {
	// The environment slug. When omitted, the account's default environment is used.
	Environment param.Opt[string] `query:"environment,omitzero" json:"-"`
	// The type of API key to return: `secret` or `public`.
	//
	// Any of "secret", "public".
	Type APIKeyExchangeParamsType `query:"type,omitzero" json:"-"`
	paramObj
}

// URLQuery serializes [APIKeyExchangeParams]'s query parameters as `url.Values`.
func (r APIKeyExchangeParams) URLQuery() (v url.Values, err error) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatBrackets,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}

// The type of API key to return: `secret` or `public`.
type APIKeyExchangeParamsType string

const (
	APIKeyExchangeParamsTypeSecret APIKeyExchangeParamsType = "secret"
	APIKeyExchangeParamsTypePublic APIKeyExchangeParamsType = "public"
)
