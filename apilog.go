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

// API logs record the requests made to the Knock API in an environment and the
// responses they got.
//
// APILogService contains methods and other services that help with interacting
// with the knock mgmt API.
//
// Note, unlike clients, this service does not read variables from the environment
// automatically. You should not instantiate this service directly, and instead use
// the [NewAPILogService] method instead.
type APILogService struct {
	Options []option.RequestOption
}

// NewAPILogService generates a new service that applies the given options to each
// request. These options are applied after the parent client's options (if there
// is one), and before any request-specific options.
func NewAPILogService(opts ...option.RequestOption) (r APILogService) {
	r = APILogService{}
	r.Options = opts
	return
}

// Returns the log of one request to the Knock API in the environment, by the
// request id returned in the request's `x-request-id` response header.
//
// Logs are accessible up to your account's retention policy. Customer data is
// hidden as in the list endpoint.
func (r *APILogService) Get(ctx context.Context, requestID string, query APILogGetParams, opts ...option.RequestOption) (res *APILog, err error) {
	opts = slices.Concat(r.Options, opts)
	if requestID == "" {
		err = errors.New("missing required request_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("v1/api_logs/%s", requestID)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, query, &res, opts...)
	return res, err
}

// Returns the requests made to the Knock API in one environment, most recent
// first, with the response each got.
//
// Logs are accessible up to your account's retention policy. Key names in the
// account's log obfuscation terms are filtered when a log is written. When the
// environment hides customer data from the caller, values in request and response
// bodies are replaced with `[filtered]`.
func (r *APILogService) List(ctx context.Context, query APILogListParams, opts ...option.RequestOption) (res *pagination.EntriesCursor[APILog], err error) {
	var raw *http.Response
	opts = slices.Concat(r.Options, opts)
	opts = append([]option.RequestOption{option.WithResponseInto(&raw)}, opts...)
	path := "v1/api_logs"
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

// Returns the requests made to the Knock API in one environment, most recent
// first, with the response each got.
//
// Logs are accessible up to your account's retention policy. Key names in the
// account's log obfuscation terms are filtered when a log is written. When the
// environment hides customer data from the caller, values in request and response
// bodies are replaced with `[filtered]`.
func (r *APILogService) ListAutoPaging(ctx context.Context, query APILogListParams, opts ...option.RequestOption) *pagination.EntriesCursorAutoPager[APILog] {
	return pagination.NewEntriesCursorAutoPager(r.List(ctx, query, opts...))
}

// A log of a request to the Knock API and the response it got. When the
// environment hides customer data from the caller, values in the request and
// response bodies are replaced with `[filtered]`. Large bodies are truncated when
// the log is written.
type APILog struct {
	// Whether the response was replayed from an earlier request with the same
	// idempotency key.
	IdempotentReplayed bool `json:"idempotent_replayed" api:"required"`
	// When the request was logged.
	InsertedAt time.Time `json:"inserted_at" api:"required" format:"date-time"`
	// Details that only apply to some requests. Set for requests that trigger a
	// workflow, and `null` otherwise.
	Metadata APILogMetadata `json:"metadata" api:"required"`
	// The request as Knock received it.
	Request APILogRequest `json:"request" api:"required"`
	// The unique id of the request, returned to the caller in the `x-request-id`
	// response header.
	RequestID string `json:"request_id" api:"required"`
	// The response Knock sent.
	Response APILogResponse `json:"response" api:"required"`
	// The HTTP status code of the response.
	StatusCode int64 `json:"status_code" api:"required"`
	// The `idempotency-key` header the request was sent with, if any.
	IdempotencyKey string `json:"idempotency_key" api:"nullable"`
	// The id of the earlier request whose response was replayed, if any.
	OriginalRequestID string `json:"original_request_id" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		IdempotentReplayed respjson.Field
		InsertedAt         respjson.Field
		Metadata           respjson.Field
		Request            respjson.Field
		RequestID          respjson.Field
		Response           respjson.Field
		StatusCode         respjson.Field
		IdempotencyKey     respjson.Field
		OriginalRequestID  respjson.Field
		ExtraFields        map[string]respjson.Field
		raw                string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r APILog) RawJSON() string { return r.JSON.raw }
func (r *APILog) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Details that only apply to some requests. Set for requests that trigger a
// workflow, and `null` otherwise.
type APILogMetadata struct {
	// The number of workflow runs the request started.
	WorkflowRunCount int64 `json:"workflow_run_count" api:"required"`
	// The errors across the workflow runs the request started, leaving out errors from
	// failed steps that a replay replaced.
	WorkflowRunCurrentErrorCount int64 `json:"workflow_run_current_error_count" api:"required"`
	// The errors across the workflow runs the request started, including errors from
	// earlier executions of steps that were replayed.
	WorkflowRunErrorCount int64 `json:"workflow_run_error_count" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		WorkflowRunCount             respjson.Field
		WorkflowRunCurrentErrorCount respjson.Field
		WorkflowRunErrorCount        respjson.Field
		ExtraFields                  map[string]respjson.Field
		raw                          string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r APILogMetadata) RawJSON() string { return r.JSON.raw }
func (r *APILogMetadata) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The request as Knock received it.
type APILogRequest struct {
	// The parsed request body.
	Body map[string]any `json:"body" api:"nullable"`
	// The headers, keyed by lowercase name. Credentials and other sensitive headers
	// are replaced with `[filtered]`.
	Headers map[string]string `json:"headers"`
	// The HTTP method.
	Method string `json:"method"`
	// The request path.
	Path string `json:"path"`
	// The parameters taken from the request path.
	PathParams map[string]any `json:"path_params" api:"nullable"`
	// The query string parameters.
	QueryParams map[string]any `json:"query_params" api:"nullable"`
	// The full request URL, including the query string.
	URL string `json:"url" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Body        respjson.Field
		Headers     respjson.Field
		Method      respjson.Field
		Path        respjson.Field
		PathParams  respjson.Field
		QueryParams respjson.Field
		URL         respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r APILogRequest) RawJSON() string { return r.JSON.raw }
func (r *APILogRequest) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The response Knock sent.
type APILogResponse struct {
	// The response body, parsed as JSON when it is JSON and otherwise returned as a
	// string.
	Body any `json:"body"`
	// The headers, keyed by lowercase name. Credentials and other sensitive headers
	// are replaced with `[filtered]`.
	Headers map[string]string `json:"headers"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Body        respjson.Field
		Headers     respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r APILogResponse) RawJSON() string { return r.JSON.raw }
func (r *APILogResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type APILogGetParams struct {
	// The slug of a branch to use. When `environment` is omitted, the branch is
	// resolved from Development after the account default is injected. When
	// `environment` is supplied, it must be `"development"`.
	Branch param.Opt[string] `query:"branch,omitzero" json:"-"`
	// The environment slug. When omitted, the account's default environment is used.
	Environment param.Opt[string] `query:"environment,omitzero" json:"-"`
	paramObj
}

// URLQuery serializes [APILogGetParams]'s query parameters as `url.Values`.
func (r APILogGetParams) URLQuery() (v url.Values, err error) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatBrackets,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}

type APILogListParams struct {
	// The cursor to fetch entries after.
	After param.Opt[string] `query:"after,omitzero" json:"-"`
	// The cursor to fetch entries before.
	Before param.Opt[string] `query:"before,omitzero" json:"-"`
	// The slug of a branch to use. When `environment` is omitted, the branch is
	// resolved from Development after the account default is injected. When
	// `environment` is supplied, it must be `"development"`.
	Branch param.Opt[string] `query:"branch,omitzero" json:"-"`
	// Only return requests logged before this RFC 3339 timestamp.
	EndingAt param.Opt[time.Time] `query:"ending_at,omitzero" format:"date-time" json:"-"`
	// The environment slug. When omitted, the account's default environment is used.
	Environment param.Opt[string] `query:"environment,omitzero" json:"-"`
	// The number of entries to fetch per page, at most 50. Defaults to 50.
	Limit param.Opt[int64] `query:"limit,omitzero" json:"-"`
	// Only return requests logged at or after this RFC 3339 timestamp.
	StartingAt param.Opt[time.Time] `query:"starting_at,omitzero" format:"date-time" json:"-"`
	// Only return requests to these groups of endpoints, named by the first segment of
	// the path after `/v1`. Accepts one value or an array.
	EndpointType APILogListParamsEndpointTypeUnion `query:"endpoint_type,omitzero" json:"-"`
	// Only return requests to these exact paths, such as
	// `/v1/workflows/new-comment/trigger`. Only workflow endpoint paths can be
	// filtered on, so `endpoint_type` must be omitted or `workflows`. Accepts one
	// value or an array.
	Path APILogListParamsPathUnion `query:"path,omitzero" json:"-"`
	// Only return requests that succeeded (status code below 400) or failed (400 or
	// above).
	//
	// Any of "succeeded", "failed".
	Status APILogListParamsStatus `query:"status,omitzero" json:"-"`
	paramObj
}

// URLQuery serializes [APILogListParams]'s query parameters as `url.Values`.
func (r APILogListParams) URLQuery() (v url.Values, err error) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatBrackets,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}

// Only one field can be non-zero.
//
// Use [param.IsOmitted] to confirm if a field is set.
type APILogListParamsEndpointTypeUnion struct {
	// Check if union is this variant with
	// !param.IsOmitted(union.OfAPILogListsEndpointTypeString)
	OfAPILogListsEndpointTypeString         param.Opt[string] `query:",omitzero,inline"`
	OfAPILogListsEndpointTypeArrayItemArray []string          `query:",omitzero,inline"`
	paramUnion
}

func (u *APILogListParamsEndpointTypeUnion) asAny() any {
	if !param.IsOmitted(u.OfAPILogListsEndpointTypeString) {
		return &u.OfAPILogListsEndpointTypeString
	} else if !param.IsOmitted(u.OfAPILogListsEndpointTypeArrayItemArray) {
		return &u.OfAPILogListsEndpointTypeArrayItemArray
	}
	return nil
}

type APILogListParamsEndpointTypeString string

const (
	APILogListParamsEndpointTypeStringAudiences      APILogListParamsEndpointTypeString = "audiences"
	APILogListParamsEndpointTypeStringBulkOperations APILogListParamsEndpointTypeString = "bulk_operations"
	APILogListParamsEndpointTypeStringFeeds          APILogListParamsEndpointTypeString = "feeds"
	APILogListParamsEndpointTypeStringIntegrations   APILogListParamsEndpointTypeString = "integrations"
	APILogListParamsEndpointTypeStringMessages       APILogListParamsEndpointTypeString = "messages"
	APILogListParamsEndpointTypeStringObjects        APILogListParamsEndpointTypeString = "objects"
	APILogListParamsEndpointTypeStringPreferences    APILogListParamsEndpointTypeString = "preferences"
	APILogListParamsEndpointTypeStringProviders      APILogListParamsEndpointTypeString = "providers"
	APILogListParamsEndpointTypeStringSchedules      APILogListParamsEndpointTypeString = "schedules"
	APILogListParamsEndpointTypeStringTenants        APILogListParamsEndpointTypeString = "tenants"
	APILogListParamsEndpointTypeStringUsers          APILogListParamsEndpointTypeString = "users"
	APILogListParamsEndpointTypeStringWorkflows      APILogListParamsEndpointTypeString = "workflows"
)

// Only one field can be non-zero.
//
// Use [param.IsOmitted] to confirm if a field is set.
type APILogListParamsPathUnion struct {
	OfString      param.Opt[string] `query:",omitzero,inline"`
	OfStringArray []string          `query:",omitzero,inline"`
	paramUnion
}

func (u *APILogListParamsPathUnion) asAny() any {
	if !param.IsOmitted(u.OfString) {
		return &u.OfString.Value
	} else if !param.IsOmitted(u.OfStringArray) {
		return &u.OfStringArray
	}
	return nil
}

// Only return requests that succeeded (status code below 400) or failed (400 or
// above).
type APILogListParamsStatus string

const (
	APILogListParamsStatusSucceeded APILogListParamsStatus = "succeeded"
	APILogListParamsStatusFailed    APILogListParamsStatus = "failed"
)
