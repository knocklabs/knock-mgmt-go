// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package knockmapi

import (
	"context"
	"encoding/json"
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
	"github.com/knocklabs/knock-mgmt-go/packages/param"
	"github.com/knocklabs/knock-mgmt-go/packages/respjson"
	"github.com/knocklabs/knock-mgmt-go/shared"
)

// Guides let you define in-app guides that can be displayed to users based on
// priority and other conditions.
//
// GuideGroupService contains methods and other services that help with interacting
// with the knock mgmt API.
//
// Note, unlike clients, this service does not read variables from the environment
// automatically. You should not instantiate this service directly, and instead use
// the [NewGuideGroupService] method instead.
type GuideGroupService struct {
	Options []option.RequestOption
}

// NewGuideGroupService generates a new service that applies the given options to
// each request. These options are applied after the parent client's options (if
// there is one), and before any request-specific options.
func NewGuideGroupService(opts ...option.RequestOption) (r GuideGroupService) {
	r = GuideGroupService{}
	r.Options = opts
	return
}

// Returns a guide group by its key. The display sequence lists every guide in the
// environment that isn't archived. Returns a 404 for any key other than `default`.
func (r *GuideGroupService) Get(ctx context.Context, guideGroupKey string, query GuideGroupGetParams, opts ...option.RequestOption) (res *GuideGroup, err error) {
	opts = slices.Concat(r.Options, opts)
	if guideGroupKey == "" {
		err = errors.New("missing required guide_group_key parameter")
		return nil, err
	}
	path := fmt.Sprintf("v1/guide_groups/%s", guideGroupKey)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, query, &res, opts...)
	return res, err
}

// Updates a guide group's display interval, preview URL, and display sequence.
// Every field is optional, and a field left out stays as it is. Pass null to clear
// the display interval or the preview URL.
//
// The display sequence replaces the whole order and needs both lists. Each key
// must name a guide in the environment that isn't archived, and may appear only
// once. Guides left out keep their relative order and go to the back as throttled.
//
// The change applies to the environment immediately, including production. It is
// not committed or promoted. Nothing changes when any field is invalid. Returns a
// 404 for any key other than `default`.
func (r *GuideGroupService) Update(ctx context.Context, guideGroupKey string, params GuideGroupUpdateParams, opts ...option.RequestOption) (res *GuideGroupUpdateResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	if guideGroupKey == "" {
		err = errors.New("missing required guide_group_key parameter")
		return nil, err
	}
	path := fmt.Sprintf("v1/guide_groups/%s", guideGroupKey)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPut, path, params, &res, opts...)
	return res, err
}

// Returns the guide groups in a given environment. Each environment has one group,
// with the key `default`.
func (r *GuideGroupService) List(ctx context.Context, query GuideGroupListParams, opts ...option.RequestOption) (res *GuideGroupListResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	path := "v1/guide_groups"
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, query, &res, opts...)
	return res, err
}

// A guide group sets the order guides are shown in and how long to wait between
// them. Each environment has one group, with the key `default`, that holds every
// guide in the environment.
type GuideGroup struct {
	// The timestamp of when the guide group was created.
	CreatedAt time.Time `json:"created_at" api:"required" format:"date-time"`
	// How long to wait after one throttled guide is shown before showing the next, as
	// a unit and a value.
	DisplayInterval GuideGroupDisplayInterval `json:"display_interval" api:"required"`
	// The order the group's guides are shown in, as lists of guide keys. Unthrottled
	// guides come first.
	DisplaySequence GuideGroupDisplaySequence `json:"display_sequence" api:"required"`
	// The key of the guide group. Always `default`.
	Key string `json:"key" api:"required"`
	// The name of the guide group.
	Name string `json:"name" api:"required"`
	// The URL that guide previews open, unless a guide sets its own.
	PreviewURL string `json:"preview_url" api:"required"`
	// The timestamp of when the guide group was last updated.
	UpdatedAt time.Time `json:"updated_at" api:"required" format:"date-time"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		CreatedAt       respjson.Field
		DisplayInterval respjson.Field
		DisplaySequence respjson.Field
		Key             respjson.Field
		Name            respjson.Field
		PreviewURL      respjson.Field
		UpdatedAt       respjson.Field
		ExtraFields     map[string]respjson.Field
		raw             string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r GuideGroup) RawJSON() string { return r.JSON.raw }
func (r *GuideGroup) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// How long to wait after one throttled guide is shown before showing the next, as
// a unit and a value.
type GuideGroupDisplayInterval struct {
	// The unit of time.
	//
	// Any of "minutes", "hours", "days".
	Unit GuideGroupDisplayIntervalUnit `json:"unit" api:"required"`
	// The number of units. Must be greater than 0.
	Value int64 `json:"value" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Unit        respjson.Field
		Value       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r GuideGroupDisplayInterval) RawJSON() string { return r.JSON.raw }
func (r *GuideGroupDisplayInterval) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// ToParam converts this GuideGroupDisplayInterval to a
// GuideGroupDisplayIntervalParam.
//
// Warning: the fields of the param type will not be present. ToParam should only
// be used at the last possible moment before sending a request. Test for this with
// GuideGroupDisplayIntervalParam.Overrides()
func (r GuideGroupDisplayInterval) ToParam() GuideGroupDisplayIntervalParam {
	return param.Override[GuideGroupDisplayIntervalParam](json.RawMessage(r.RawJSON()))
}

// The unit of time.
type GuideGroupDisplayIntervalUnit string

const (
	GuideGroupDisplayIntervalUnitMinutes GuideGroupDisplayIntervalUnit = "minutes"
	GuideGroupDisplayIntervalUnitHours   GuideGroupDisplayIntervalUnit = "hours"
	GuideGroupDisplayIntervalUnitDays    GuideGroupDisplayIntervalUnit = "days"
)

// How long to wait after one throttled guide is shown before showing the next, as
// a unit and a value.
//
// The properties Unit, Value are required.
type GuideGroupDisplayIntervalParam struct {
	// The unit of time.
	//
	// Any of "minutes", "hours", "days".
	Unit GuideGroupDisplayIntervalUnit `json:"unit,omitzero" api:"required"`
	// The number of units. Must be greater than 0.
	Value int64 `json:"value" api:"required"`
	paramObj
}

func (r GuideGroupDisplayIntervalParam) MarshalJSON() (data []byte, err error) {
	type shadow GuideGroupDisplayIntervalParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *GuideGroupDisplayIntervalParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The order the group's guides are shown in, as lists of guide keys. Unthrottled
// guides come first.
type GuideGroupDisplaySequence struct {
	// The keys of the guides that wait for the group's display interval, in display
	// order.
	Throttled []string `json:"throttled" api:"required"`
	// The keys of the guides that skip the group's display interval, in display order.
	Unthrottled []string `json:"unthrottled" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Throttled   respjson.Field
		Unthrottled respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r GuideGroupDisplaySequence) RawJSON() string { return r.JSON.raw }
func (r *GuideGroupDisplaySequence) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// ToParam converts this GuideGroupDisplaySequence to a
// GuideGroupDisplaySequenceParam.
//
// Warning: the fields of the param type will not be present. ToParam should only
// be used at the last possible moment before sending a request. Test for this with
// GuideGroupDisplaySequenceParam.Overrides()
func (r GuideGroupDisplaySequence) ToParam() GuideGroupDisplaySequenceParam {
	return param.Override[GuideGroupDisplaySequenceParam](json.RawMessage(r.RawJSON()))
}

// The order the group's guides are shown in, as lists of guide keys. Unthrottled
// guides come first.
//
// The properties Throttled, Unthrottled are required.
type GuideGroupDisplaySequenceParam struct {
	// The keys of the guides that wait for the group's display interval, in display
	// order.
	Throttled []string `json:"throttled,omitzero" api:"required"`
	// The keys of the guides that skip the group's display interval, in display order.
	Unthrottled []string `json:"unthrottled,omitzero" api:"required"`
	paramObj
}

func (r GuideGroupDisplaySequenceParam) MarshalJSON() (data []byte, err error) {
	type shadow GuideGroupDisplaySequenceParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *GuideGroupDisplaySequenceParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Wraps the GuideGroup response under the `guide_group` key.
type GuideGroupUpdateResponse struct {
	// A guide group sets the order guides are shown in and how long to wait between
	// them. Each environment has one group, with the key `default`, that holds every
	// guide in the environment.
	GuideGroup GuideGroup `json:"guide_group" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		GuideGroup  respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r GuideGroupUpdateResponse) RawJSON() string { return r.JSON.raw }
func (r *GuideGroupUpdateResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// A paginated list of GuideGroup. Contains a list of entries and page information.
type GuideGroupListResponse struct {
	// A list of entries.
	Entries []GuideGroup `json:"entries" api:"required"`
	// The information about a paginated result.
	PageInfo shared.PageInfo `json:"page_info" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Entries     respjson.Field
		PageInfo    respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r GuideGroupListResponse) RawJSON() string { return r.JSON.raw }
func (r *GuideGroupListResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type GuideGroupGetParams struct {
	// The slug of a branch to use. When `environment` is omitted, the branch is
	// resolved from Development after the account default is injected. When
	// `environment` is supplied, it must be `"development"`.
	Branch param.Opt[string] `query:"branch,omitzero" json:"-"`
	// The environment slug. When omitted, the account's default environment is used.
	Environment param.Opt[string] `query:"environment,omitzero" json:"-"`
	paramObj
}

// URLQuery serializes [GuideGroupGetParams]'s query parameters as `url.Values`.
func (r GuideGroupGetParams) URLQuery() (v url.Values, err error) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatBrackets,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}

type GuideGroupUpdateParams struct {
	// The guide group fields to change. Every field is optional, and a field left out
	// stays as it is.
	GuideGroup GuideGroupUpdateParamsGuideGroup `json:"guide_group,omitzero" api:"required"`
	// The slug of a branch to use. When `environment` is omitted, the branch is
	// resolved from Development after the account default is injected. When
	// `environment` is supplied, it must be `"development"`.
	Branch param.Opt[string] `query:"branch,omitzero" json:"-"`
	// The environment slug. When omitted, the account's default environment is used.
	Environment param.Opt[string] `query:"environment,omitzero" json:"-"`
	paramObj
}

func (r GuideGroupUpdateParams) MarshalJSON() (data []byte, err error) {
	type shadow GuideGroupUpdateParams
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *GuideGroupUpdateParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// URLQuery serializes [GuideGroupUpdateParams]'s query parameters as `url.Values`.
func (r GuideGroupUpdateParams) URLQuery() (v url.Values, err error) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatBrackets,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}

// The guide group fields to change. Every field is optional, and a field left out
// stays as it is.
type GuideGroupUpdateParamsGuideGroup struct {
	// An http or https URL that guide previews open, unless a guide sets its own. Pass
	// null to clear it.
	PreviewURL param.Opt[string] `json:"preview_url,omitzero"`
	// How long to wait after one throttled guide is shown before showing the next, as
	// a unit and a value.
	DisplayInterval GuideGroupDisplayIntervalParam `json:"display_interval,omitzero"`
	// The order the group's guides are shown in, as lists of guide keys. Unthrottled
	// guides come first.
	DisplaySequence GuideGroupDisplaySequenceParam `json:"display_sequence,omitzero"`
	paramObj
}

func (r GuideGroupUpdateParamsGuideGroup) MarshalJSON() (data []byte, err error) {
	type shadow GuideGroupUpdateParamsGuideGroup
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *GuideGroupUpdateParamsGuideGroup) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type GuideGroupListParams struct {
	// The slug of a branch to use. When `environment` is omitted, the branch is
	// resolved from Development after the account default is injected. When
	// `environment` is supplied, it must be `"development"`.
	Branch param.Opt[string] `query:"branch,omitzero" json:"-"`
	// The environment slug. When omitted, the account's default environment is used.
	Environment param.Opt[string] `query:"environment,omitzero" json:"-"`
	paramObj
}

// URLQuery serializes [GuideGroupListParams]'s query parameters as `url.Values`.
func (r GuideGroupListParams) URLQuery() (v url.Values, err error) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatBrackets,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}
