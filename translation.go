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

// Translations are per-locale string files that can be used in your templates.
//
// TranslationService contains methods and other services that help with
// interacting with the knock mgmt API.
//
// Note, unlike clients, this service does not read variables from the environment
// automatically. You should not instantiate this service directly, and instead use
// the [NewTranslationService] method instead.
type TranslationService struct {
	Options []option.RequestOption
}

// NewTranslationService generates a new service that applies the given options to
// each request. These options are applied after the parent client's options (if
// there is one), and before any request-specific options.
func NewTranslationService(opts ...option.RequestOption) (r TranslationService) {
	r = TranslationService{}
	r.Options = opts
	return
}

// Retrieve a translation by its locale and namespace, in a given environment.
func (r *TranslationService) Get(ctx context.Context, localeCode string, query TranslationGetParams, opts ...option.RequestOption) (res *TranslationGetResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	if localeCode == "" {
		err = errors.New("missing required locale_code parameter")
		return nil, err
	}
	path := fmt.Sprintf("v1/translations/%s", localeCode)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, query, &res, opts...)
	return res, err
}

// Returns a paginated list of translations available in a given environment. The
// translations are returned in alphabetical order by locale code.
func (r *TranslationService) List(ctx context.Context, query TranslationListParams, opts ...option.RequestOption) (res *pagination.EntriesCursor[Translation], err error) {
	var raw *http.Response
	opts = slices.Concat(r.Options, opts)
	opts = append([]option.RequestOption{option.WithResponseInto(&raw)}, opts...)
	path := "v1/translations"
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

// Returns a paginated list of translations available in a given environment. The
// translations are returned in alphabetical order by locale code.
func (r *TranslationService) ListAutoPaging(ctx context.Context, query TranslationListParams, opts ...option.RequestOption) *pagination.EntriesCursorAutoPager[Translation] {
	return pagination.NewEntriesCursorAutoPager(r.List(ctx, query, opts...))
}

// Archives a translation, identified by its locale code, namespace and tenant,
// across all environments, not only the one in the request. The token needs the
// `translations:manage` permission in every environment that holds a copy of the
// translation.
//
// Archiving renames the translation's locale code in every environment, so a new
// translation can use it. Templates that use the translation's keys fall back to
// the base language or default locale, when one exists. Restore it with the
// unarchive endpoint, using its original locale code.
//
// Returns a 404 when no live translation matches, including when it's already
// archived.
func (r *TranslationService) Delete(ctx context.Context, localeCode string, body TranslationDeleteParams, opts ...option.RequestOption) (res *TranslationDeleteResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	if localeCode == "" {
		err = errors.New("missing required locale_code parameter")
		return nil, err
	}
	path := fmt.Sprintf("v1/translations/%s", localeCode)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodDelete, path, body, &res, opts...)
	return res, err
}

// Discards the uncommitted changes to a translation in a given environment,
// returning it to its last committed version. Other environments aren't changed.
//
// Returns the translation unchanged when it has no uncommitted changes. Returns a
// 422 when the translation has never been committed, or can't be changed in the
// environment.
func (r *TranslationService) Discard(ctx context.Context, localeCode string, body TranslationDiscardParams, opts ...option.RequestOption) (res *TranslationDiscardResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	if localeCode == "" {
		err = errors.New("missing required locale_code parameter")
		return nil, err
	}
	path := fmt.Sprintf("v1/translations/%s/discard", localeCode)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPut, path, body, &res, opts...)
	return res, err
}

// Restores an archived translation by its original locale code, namespace and
// tenant, with every copy archived alongside it in other environments. The token
// needs the `translations:manage` permission in every environment that holds a
// copy of the archived translation.
//
// When the translation was archived more than once, the most recent archive in the
// environment is restored.
//
// Returns a 404 when the translation isn't archived in the environment, including
// when an earlier or concurrent request already restored it. Returns a 422 with
// the code `key_in_use` when a live translation in any environment uses the locale
// code, namespace and tenant.
func (r *TranslationService) Unarchive(ctx context.Context, localeCode string, body TranslationUnarchiveParams, opts ...option.RequestOption) (res *TranslationUnarchiveResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	if localeCode == "" {
		err = errors.New("missing required locale_code parameter")
		return nil, err
	}
	path := fmt.Sprintf("v1/translations/%s/unarchive", localeCode)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPut, path, body, &res, opts...)
	return res, err
}

// Updates a translation of a given locale code + namespace, or creates a new one
// if it does not yet exist.
//
// The write targets the environment in the request. Accounts that allow writes in
// every environment can create and update in that environment. Pass force to write
// outside the request's origin environment. When writes are limited to
// development, this endpoint accepts the development environment unless force is
// set.
func (r *TranslationService) Upsert(ctx context.Context, localeCode string, params TranslationUpsertParams, opts ...option.RequestOption) (res *TranslationUpsertResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	if localeCode == "" {
		err = errors.New("missing required locale_code parameter")
		return nil, err
	}
	path := fmt.Sprintf("v1/translations/%s", localeCode)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPut, path, params, &res, opts...)
	return res, err
}

// Validates a translation payload without persisting it.
//
// Validation uses the environment in the request. Accounts that allow writes in
// every environment can validate in that environment. When writes are limited to
// development, this endpoint accepts the development environment.
func (r *TranslationService) Validate(ctx context.Context, localeCode string, params TranslationValidateParams, opts ...option.RequestOption) (res *TranslationValidateResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	if localeCode == "" {
		err = errors.New("missing required locale_code parameter")
		return nil, err
	}
	path := fmt.Sprintf("v1/translations/%s/validate", localeCode)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPut, path, params, &res, opts...)
	return res, err
}

// A translation object.
type Translation struct {
	// A JSON encoded string containing the key-value pairs of translation references
	// and translation strings.
	Content string `json:"content" api:"required"`
	// The timestamp of when the translation was created.
	CreatedAt time.Time `json:"created_at" api:"required" format:"date-time"`
	// Indicates whether content is a JSON encoded object string or a string in the PO
	// format.
	//
	// Any of "json", "po".
	Format TranslationFormat `json:"format" api:"required"`
	// The locale code for the translation object.
	LocaleCode string `json:"locale_code" api:"required"`
	// The timestamp of when the translation was last updated.
	UpdatedAt time.Time `json:"updated_at" api:"required" format:"date-time"`
	// The slug of the environment in which the translation exists.
	Environment string `json:"environment"`
	// An optional namespace for the translation to help categorize your translations.
	Namespace string `json:"namespace"`
	// The SHA hash of the translation data.
	Sha string `json:"sha"`
	// An optional tenant identifier to scope the translation to a specific tenant.
	Tenant string `json:"tenant"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Content     respjson.Field
		CreatedAt   respjson.Field
		Format      respjson.Field
		LocaleCode  respjson.Field
		UpdatedAt   respjson.Field
		Environment respjson.Field
		Namespace   respjson.Field
		Sha         respjson.Field
		Tenant      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r Translation) RawJSON() string { return r.JSON.raw }
func (r *Translation) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Indicates whether content is a JSON encoded object string or a string in the PO
// format.
type TranslationFormat string

const (
	TranslationFormatJson TranslationFormat = "json"
	TranslationFormatPo   TranslationFormat = "po"
)

// A translation object with a content attribute used to update or create a
// translation.
//
// The properties Content, Format are required.
type TranslationRequestParam struct {
	// A JSON encoded string containing the key-value pairs of translation references
	// and translation strings.
	Content string `json:"content" api:"required"`
	// Indicates whether content is a JSON encoded object string or a string in the PO
	// format.
	//
	// Any of "json", "po".
	Format TranslationRequestFormat `json:"format,omitzero" api:"required"`
	paramObj
}

func (r TranslationRequestParam) MarshalJSON() (data []byte, err error) {
	type shadow TranslationRequestParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *TranslationRequestParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Indicates whether content is a JSON encoded object string or a string in the PO
// format.
type TranslationRequestFormat string

const (
	TranslationRequestFormatJson TranslationRequestFormat = "json"
	TranslationRequestFormatPo   TranslationRequestFormat = "po"
)

// Wraps the Translation response under the `translation` key.
type TranslationGetResponse struct {
	// A translation object.
	Translation Translation `json:"translation" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Translation respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r TranslationGetResponse) RawJSON() string { return r.JSON.raw }
func (r *TranslationGetResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The response from archiving a translation.
type TranslationDeleteResponse struct {
	// The result of the archive operation.
	Result string `json:"result" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Result      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r TranslationDeleteResponse) RawJSON() string { return r.JSON.raw }
func (r *TranslationDeleteResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Wraps the Translation response under the `translation` key.
type TranslationDiscardResponse struct {
	// A translation object.
	Translation Translation `json:"translation" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Translation respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r TranslationDiscardResponse) RawJSON() string { return r.JSON.raw }
func (r *TranslationDiscardResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Wraps the Translation response under the `translation` key.
type TranslationUnarchiveResponse struct {
	// A translation object.
	Translation Translation `json:"translation" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Translation respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r TranslationUnarchiveResponse) RawJSON() string { return r.JSON.raw }
func (r *TranslationUnarchiveResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Wraps the Translation response under the `translation` key.
type TranslationUpsertResponse struct {
	// A translation object.
	Translation Translation `json:"translation" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Translation respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r TranslationUpsertResponse) RawJSON() string { return r.JSON.raw }
func (r *TranslationUpsertResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Wraps the Translation response under the `translation` key.
type TranslationValidateResponse struct {
	// A translation object.
	Translation Translation `json:"translation" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Translation respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r TranslationValidateResponse) RawJSON() string { return r.JSON.raw }
func (r *TranslationValidateResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type TranslationGetParams struct {
	// Whether to annotate the resource. Only used in the Knock CLI.
	Annotate param.Opt[bool] `query:"annotate,omitzero" json:"-"`
	// The slug of a branch to use. When `environment` is omitted, the branch is
	// resolved from Development after the account default is injected. When
	// `environment` is supplied, it must be `"development"`.
	Branch param.Opt[string] `query:"branch,omitzero" json:"-"`
	// The environment slug. When omitted, the account's default environment is used.
	Environment param.Opt[string] `query:"environment,omitzero" json:"-"`
	// Whether to hide uncommitted changes. When true, only committed changes will be
	// returned. When false, both committed and uncommitted changes will be returned.
	HideUncommittedChanges param.Opt[bool] `query:"hide_uncommitted_changes,omitzero" json:"-"`
	// A specific namespace to filter translations for.
	Namespace param.Opt[string] `query:"namespace,omitzero" json:"-"`
	// A specific tenant to scope the translation to.
	Tenant param.Opt[string] `query:"tenant,omitzero" json:"-"`
	// Optionally specify the returned content format. Supports 'json' and 'po'.
	// Defaults to 'json'.
	//
	// Any of "json", "po".
	Format TranslationGetParamsFormat `query:"format,omitzero" json:"-"`
	paramObj
}

// URLQuery serializes [TranslationGetParams]'s query parameters as `url.Values`.
func (r TranslationGetParams) URLQuery() (v url.Values, err error) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatBrackets,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}

// Optionally specify the returned content format. Supports 'json' and 'po'.
// Defaults to 'json'.
type TranslationGetParamsFormat string

const (
	TranslationGetParamsFormatJson TranslationGetParamsFormat = "json"
	TranslationGetParamsFormatPo   TranslationGetParamsFormat = "po"
)

type TranslationListParams struct {
	// The cursor to fetch entries after.
	After param.Opt[string] `query:"after,omitzero" json:"-"`
	// Whether to annotate the resource. Only used in the Knock CLI.
	Annotate param.Opt[bool] `query:"annotate,omitzero" json:"-"`
	// The cursor to fetch entries before.
	Before param.Opt[string] `query:"before,omitzero" json:"-"`
	// The slug of a branch to use. When `environment` is omitted, the branch is
	// resolved from Development after the account default is injected. When
	// `environment` is supplied, it must be `"development"`.
	Branch param.Opt[string] `query:"branch,omitzero" json:"-"`
	// The environment slug. When omitted, the account's default environment is used.
	Environment param.Opt[string] `query:"environment,omitzero" json:"-"`
	// Whether to hide uncommitted changes. When true, only committed changes will be
	// returned. When false, both committed and uncommitted changes will be returned.
	HideUncommittedChanges param.Opt[bool] `query:"hide_uncommitted_changes,omitzero" json:"-"`
	// The number of entries to fetch per-page.
	Limit param.Opt[int64] `query:"limit,omitzero" json:"-"`
	// A specific locale code to filter translations for.
	LocaleCode param.Opt[string] `query:"locale_code,omitzero" json:"-"`
	// A specific namespace to filter translations for.
	Namespace param.Opt[string] `query:"namespace,omitzero" json:"-"`
	// A specific tenant to filter translations for.
	Tenant param.Opt[string] `query:"tenant,omitzero" json:"-"`
	// Optionally specify the returned content format. Supports 'json' and 'po'.
	// Defaults to 'json'.
	//
	// Any of "json", "po".
	Format TranslationListParamsFormat `query:"format,omitzero" json:"-"`
	paramObj
}

// URLQuery serializes [TranslationListParams]'s query parameters as `url.Values`.
func (r TranslationListParams) URLQuery() (v url.Values, err error) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatBrackets,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}

// Optionally specify the returned content format. Supports 'json' and 'po'.
// Defaults to 'json'.
type TranslationListParamsFormat string

const (
	TranslationListParamsFormatJson TranslationListParamsFormat = "json"
	TranslationListParamsFormatPo   TranslationListParamsFormat = "po"
)

type TranslationDeleteParams struct {
	// The environment slug. When omitted, the account's default environment is used.
	Environment param.Opt[string] `query:"environment,omitzero" json:"-"`
	// The namespace of the translation. Omit it for a translation without one.
	Namespace param.Opt[string] `query:"namespace,omitzero" json:"-"`
	// The tenant of the translation. Omit it for a translation without one.
	Tenant param.Opt[string] `query:"tenant,omitzero" json:"-"`
	paramObj
}

// URLQuery serializes [TranslationDeleteParams]'s query parameters as
// `url.Values`.
func (r TranslationDeleteParams) URLQuery() (v url.Values, err error) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatBrackets,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}

type TranslationDiscardParams struct {
	// The slug of a branch to use. When `environment` is omitted, the branch is
	// resolved from Development after the account default is injected. When
	// `environment` is supplied, it must be `"development"`.
	Branch param.Opt[string] `query:"branch,omitzero" json:"-"`
	// The environment slug. When omitted, the account's default environment is used.
	Environment param.Opt[string] `query:"environment,omitzero" json:"-"`
	// The namespace of the translation. Omit it for a translation without one.
	Namespace param.Opt[string] `query:"namespace,omitzero" json:"-"`
	// The tenant of the translation. Omit it for a translation without one.
	Tenant param.Opt[string] `query:"tenant,omitzero" json:"-"`
	// Optionally specify the returned content format. Supports 'json' and 'po'.
	// Defaults to 'json'.
	//
	// Any of "json", "po".
	Format TranslationDiscardParamsFormat `query:"format,omitzero" json:"-"`
	paramObj
}

// URLQuery serializes [TranslationDiscardParams]'s query parameters as
// `url.Values`.
func (r TranslationDiscardParams) URLQuery() (v url.Values, err error) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatBrackets,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}

// Optionally specify the returned content format. Supports 'json' and 'po'.
// Defaults to 'json'.
type TranslationDiscardParamsFormat string

const (
	TranslationDiscardParamsFormatJson TranslationDiscardParamsFormat = "json"
	TranslationDiscardParamsFormatPo   TranslationDiscardParamsFormat = "po"
)

type TranslationUnarchiveParams struct {
	// The environment slug. When omitted, the account's default environment is used.
	Environment param.Opt[string] `query:"environment,omitzero" json:"-"`
	// The namespace of the translation. Omit it for a translation without one.
	Namespace param.Opt[string] `query:"namespace,omitzero" json:"-"`
	// The tenant of the translation. Omit it for a translation without one.
	Tenant param.Opt[string] `query:"tenant,omitzero" json:"-"`
	// Optionally specify the returned content format. Supports 'json' and 'po'.
	// Defaults to 'json'.
	//
	// Any of "json", "po".
	Format TranslationUnarchiveParamsFormat `query:"format,omitzero" json:"-"`
	paramObj
}

// URLQuery serializes [TranslationUnarchiveParams]'s query parameters as
// `url.Values`.
func (r TranslationUnarchiveParams) URLQuery() (v url.Values, err error) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatBrackets,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}

// Optionally specify the returned content format. Supports 'json' and 'po'.
// Defaults to 'json'.
type TranslationUnarchiveParamsFormat string

const (
	TranslationUnarchiveParamsFormatJson TranslationUnarchiveParamsFormat = "json"
	TranslationUnarchiveParamsFormatPo   TranslationUnarchiveParamsFormat = "po"
)

type TranslationUpsertParams struct {
	// An optional namespace that identifies the translation.
	Namespace string `query:"namespace" api:"required" json:"-"`
	// A translation object with a content attribute used to update or create a
	// translation.
	Translation TranslationRequestParam `json:"translation,omitzero" api:"required"`
	// When used with commit, creates a new version with identical content and commits
	// it if there are no unpublished changes.
	AllowEmpty param.Opt[bool] `query:"allow_empty,omitzero" json:"-"`
	// Whether to annotate the resource. Only used in the Knock CLI.
	Annotate param.Opt[bool] `query:"annotate,omitzero" json:"-"`
	// The slug of a branch to use. When `environment` is omitted, the branch is
	// resolved from Development after the account default is injected. When
	// `environment` is supplied, it must be `"development"`.
	Branch param.Opt[string] `query:"branch,omitzero" json:"-"`
	// Whether to commit the resource at the same time as modifying it.
	Commit param.Opt[bool] `query:"commit,omitzero" json:"-"`
	// The message to commit the resource with, only used if `commit` is `true`.
	CommitMessage param.Opt[string] `query:"commit_message,omitzero" json:"-"`
	// The environment slug. When omitted, the account's default environment is used.
	Environment param.Opt[string] `query:"environment,omitzero" json:"-"`
	// When set to true, forces the upsert to override existing content regardless of
	// environment restrictions. This bypasses the development-only environment check
	// and origin environment checks.
	Force param.Opt[bool] `query:"force,omitzero" json:"-"`
	// An optional tenant to scope the translation to.
	Tenant param.Opt[string] `query:"tenant,omitzero" json:"-"`
	// Optionally specify the returned content format. Supports 'json' and 'po'.
	// Defaults to 'json'.
	//
	// Any of "json", "po".
	Format TranslationUpsertParamsFormat `query:"format,omitzero" json:"-"`
	paramObj
}

func (r TranslationUpsertParams) MarshalJSON() (data []byte, err error) {
	type shadow TranslationUpsertParams
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *TranslationUpsertParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// URLQuery serializes [TranslationUpsertParams]'s query parameters as
// `url.Values`.
func (r TranslationUpsertParams) URLQuery() (v url.Values, err error) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatBrackets,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}

// Optionally specify the returned content format. Supports 'json' and 'po'.
// Defaults to 'json'.
type TranslationUpsertParamsFormat string

const (
	TranslationUpsertParamsFormatJson TranslationUpsertParamsFormat = "json"
	TranslationUpsertParamsFormatPo   TranslationUpsertParamsFormat = "po"
)

type TranslationValidateParams struct {
	// A translation object with a content attribute used to update or create a
	// translation.
	Translation TranslationRequestParam `json:"translation,omitzero" api:"required"`
	// The slug of a branch to use. When `environment` is omitted, the branch is
	// resolved from Development after the account default is injected. When
	// `environment` is supplied, it must be `"development"`.
	Branch param.Opt[string] `query:"branch,omitzero" json:"-"`
	// The environment slug. When omitted, the account's default environment is used.
	Environment param.Opt[string] `query:"environment,omitzero" json:"-"`
	paramObj
}

func (r TranslationValidateParams) MarshalJSON() (data []byte, err error) {
	type shadow TranslationValidateParams
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *TranslationValidateParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// URLQuery serializes [TranslationValidateParams]'s query parameters as
// `url.Values`.
func (r TranslationValidateParams) URLQuery() (v url.Values, err error) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatBrackets,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}
