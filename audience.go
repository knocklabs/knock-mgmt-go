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
	"github.com/knocklabs/knock-mgmt-go/packages/pagination"
	"github.com/knocklabs/knock-mgmt-go/packages/param"
	"github.com/knocklabs/knock-mgmt-go/packages/respjson"
	"github.com/knocklabs/knock-mgmt-go/shared/constant"
)

// Audiences define sets of users that can be targeted for notifications.
//
// AudienceService contains methods and other services that help with interacting
// with the knock mgmt API.
//
// Note, unlike clients, this service does not read variables from the environment
// automatically. You should not instantiate this service directly, and instead use
// the [NewAudienceService] method instead.
type AudienceService struct {
	Options []option.RequestOption
}

// NewAudienceService generates a new service that applies the given options to
// each request. These options are applied after the parent client's options (if
// there is one), and before any request-specific options.
func NewAudienceService(opts ...option.RequestOption) (r AudienceService) {
	r = AudienceService{}
	r.Options = opts
	return
}

// Retrieve an audience by its key in a given environment.
func (r *AudienceService) Get(ctx context.Context, audienceKey string, query AudienceGetParams, opts ...option.RequestOption) (res *AudienceUnion, err error) {
	opts = slices.Concat(r.Options, opts)
	if audienceKey == "" {
		err = errors.New("missing required audience_key parameter")
		return nil, err
	}
	path := fmt.Sprintf("v1/audiences/%s", audienceKey)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, query, &res, opts...)
	return res, err
}

// Returns a paginated list of audiences for the given environment.
func (r *AudienceService) List(ctx context.Context, query AudienceListParams, opts ...option.RequestOption) (res *pagination.EntriesCursor[AudienceUnion], err error) {
	var raw *http.Response
	opts = slices.Concat(r.Options, opts)
	opts = append([]option.RequestOption{option.WithResponseInto(&raw)}, opts...)
	path := "v1/audiences"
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

// Returns a paginated list of audiences for the given environment.
func (r *AudienceService) ListAutoPaging(ctx context.Context, query AudienceListParams, opts ...option.RequestOption) *pagination.EntriesCursorAutoPager[AudienceUnion] {
	return pagination.NewEntriesCursorAutoPager(r.List(ctx, query, opts...))
}

// Archives a given audience across all environments.
func (r *AudienceService) Archive(ctx context.Context, audienceKey string, body AudienceArchiveParams, opts ...option.RequestOption) (res *AudienceArchiveResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	if audienceKey == "" {
		err = errors.New("missing required audience_key parameter")
		return nil, err
	}
	path := fmt.Sprintf("v1/audiences/%s", audienceKey)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodDelete, path, body, &res, opts...)
	return res, err
}

// Discards the uncommitted changes to an audience in a given environment,
// returning it to its last committed version. Other environments aren't changed.
//
// Returns the audience unchanged when it has no uncommitted changes. Returns a 422
// when the audience has never been committed, or can't be changed in the
// environment. Audiences aren't branched, so passing a `branch` returns a 422.
func (r *AudienceService) Discard(ctx context.Context, audienceKey string, body AudienceDiscardParams, opts ...option.RequestOption) (res *AudienceDiscardResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	if audienceKey == "" {
		err = errors.New("missing required audience_key parameter")
		return nil, err
	}
	path := fmt.Sprintf("v1/audiences/%s/discard", audienceKey)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPut, path, body, &res, opts...)
	return res, err
}

// Unarchives the newest archive of an audience by key, with every copy archived
// alongside it in other environments.
//
// Archiving deletes an audience's members, so a static audience comes back with no
// members. Broadcasts that targeted the audience before the archive don't target
// it again.
//
// Returns a 404 when the key isn't archived, including when an earlier or
// concurrent request already restored it. Returns a 422 with the code `key_in_use`
// when a live audience uses the key. Audiences aren't branched, so passing a
// `branch` returns a 422.
func (r *AudienceService) Unarchive(ctx context.Context, audienceKey string, body AudienceUnarchiveParams, opts ...option.RequestOption) (res *AudienceUnarchiveResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	if audienceKey == "" {
		err = errors.New("missing required audience_key parameter")
		return nil, err
	}
	path := fmt.Sprintf("v1/audiences/%s/unarchive", audienceKey)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPut, path, body, &res, opts...)
	return res, err
}

// Updates an audience of a given key, or creates a new one if it does not yet
// exist.
func (r *AudienceService) Upsert(ctx context.Context, audienceKey string, params AudienceUpsertParams, opts ...option.RequestOption) (res *AudienceUpsertResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	if audienceKey == "" {
		err = errors.New("missing required audience_key parameter")
		return nil, err
	}
	path := fmt.Sprintf("v1/audiences/%s", audienceKey)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPut, path, params, &res, opts...)
	return res, err
}

// Validates an audience payload without persisting it.
func (r *AudienceService) Validate(ctx context.Context, audienceKey string, params AudienceValidateParams, opts ...option.RequestOption) (res *AudienceValidateResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	if audienceKey == "" {
		err = errors.New("missing required audience_key parameter")
		return nil, err
	}
	path := fmt.Sprintf("v1/audiences/%s/validate", audienceKey)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPut, path, params, &res, opts...)
	return res, err
}

// AudienceUnion contains all possible properties and values from [StaticAudience],
// [DynamicAudience].
//
// Use the [AudienceUnion.AsAny] method to switch on the variant.
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
type AudienceUnion struct {
	CreatedAt   time.Time `json:"created_at"`
	Environment string    `json:"environment"`
	Key         string    `json:"key"`
	Name        string    `json:"name"`
	// Any of "static", "dynamic".
	Type        string    `json:"type"`
	UpdatedAt   time.Time `json:"updated_at"`
	Description string    `json:"description"`
	Sha         string    `json:"sha"`
	// This field is from variant [DynamicAudience].
	Segments []DynamicAudienceSegment `json:"segments"`
	JSON     struct {
		CreatedAt   respjson.Field
		Environment respjson.Field
		Key         respjson.Field
		Name        respjson.Field
		Type        respjson.Field
		UpdatedAt   respjson.Field
		Description respjson.Field
		Sha         respjson.Field
		Segments    respjson.Field
		raw         string
	} `json:"-"`
}

// anyAudience is implemented by each variant of [AudienceUnion] to add type safety
// for the return type of [AudienceUnion.AsAny]
type anyAudience interface {
	implAudienceUnion()
}

func (StaticAudience) implAudienceUnion()  {}
func (DynamicAudience) implAudienceUnion() {}

// Use the following switch statement to find the correct variant
//
//	switch variant := AudienceUnion.AsAny().(type) {
//	case knockmapi.StaticAudience:
//	case knockmapi.DynamicAudience:
//	default:
//	  fmt.Errorf("no variant present")
//	}
func (u AudienceUnion) AsAny() anyAudience {
	switch u.Type {
	case "static":
		return u.AsStatic()
	case "dynamic":
		return u.AsDynamic()
	}
	return nil
}

func (u AudienceUnion) AsStatic() (v StaticAudience) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u AudienceUnion) AsDynamic() (v DynamicAudience) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u AudienceUnion) RawJSON() string { return u.JSON.raw }

func (r *AudienceUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// A condition to evaluate for audience membership.
type AudienceCondition struct {
	// The operator to use when evaluating the condition. `is_audience_member` and
	// `is_not_audience_member` can't be used when creating or updating an audience.
	//
	// Any of "equal_to", "not_equal_to", "greater_than", "less_than",
	// "greater_than_or_equal_to", "less_than_or_equal_to", "contains", "not_contains",
	// "contains_all", "not_contains_all", "is_timestamp_before",
	// "is_timestamp_on_or_after", "is_timestamp_between", "is_between", "empty",
	// "not_empty", "exists", "not_exists", "is_timestamp", "is_timestamp_before_now",
	// "is_timestamp_on_or_after_now", "is_audience_member", "is_not_audience_member".
	Operator AudienceConditionOperator `json:"operator" api:"required"`
	// The property to be evaluated. Properties are dynamic values using path
	// expressions like `recipient.plan` or `recipient.created_at`.
	Property string `json:"property" api:"required"`
	// The argument to compare against. Can be a static value (string, number, boolean)
	// or a dynamic path expression. For `is_timestamp_between`, a JSON object with ISO
	// 8601 `start` and `end` datetimes, where `start` is before `end`.
	Argument string `json:"argument" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Operator    respjson.Field
		Property    respjson.Field
		Argument    respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r AudienceCondition) RawJSON() string { return r.JSON.raw }
func (r *AudienceCondition) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// ToParam converts this AudienceCondition to a AudienceConditionParam.
//
// Warning: the fields of the param type will not be present. ToParam should only
// be used at the last possible moment before sending a request. Test for this with
// AudienceConditionParam.Overrides()
func (r AudienceCondition) ToParam() AudienceConditionParam {
	return param.Override[AudienceConditionParam](json.RawMessage(r.RawJSON()))
}

// The operator to use when evaluating the condition. `is_audience_member` and
// `is_not_audience_member` can't be used when creating or updating an audience.
type AudienceConditionOperator string

const (
	AudienceConditionOperatorEqualTo                 AudienceConditionOperator = "equal_to"
	AudienceConditionOperatorNotEqualTo              AudienceConditionOperator = "not_equal_to"
	AudienceConditionOperatorGreaterThan             AudienceConditionOperator = "greater_than"
	AudienceConditionOperatorLessThan                AudienceConditionOperator = "less_than"
	AudienceConditionOperatorGreaterThanOrEqualTo    AudienceConditionOperator = "greater_than_or_equal_to"
	AudienceConditionOperatorLessThanOrEqualTo       AudienceConditionOperator = "less_than_or_equal_to"
	AudienceConditionOperatorContains                AudienceConditionOperator = "contains"
	AudienceConditionOperatorNotContains             AudienceConditionOperator = "not_contains"
	AudienceConditionOperatorContainsAll             AudienceConditionOperator = "contains_all"
	AudienceConditionOperatorNotContainsAll          AudienceConditionOperator = "not_contains_all"
	AudienceConditionOperatorIsTimestampBefore       AudienceConditionOperator = "is_timestamp_before"
	AudienceConditionOperatorIsTimestampOnOrAfter    AudienceConditionOperator = "is_timestamp_on_or_after"
	AudienceConditionOperatorIsTimestampBetween      AudienceConditionOperator = "is_timestamp_between"
	AudienceConditionOperatorIsBetween               AudienceConditionOperator = "is_between"
	AudienceConditionOperatorEmpty                   AudienceConditionOperator = "empty"
	AudienceConditionOperatorNotEmpty                AudienceConditionOperator = "not_empty"
	AudienceConditionOperatorExists                  AudienceConditionOperator = "exists"
	AudienceConditionOperatorNotExists               AudienceConditionOperator = "not_exists"
	AudienceConditionOperatorIsTimestamp             AudienceConditionOperator = "is_timestamp"
	AudienceConditionOperatorIsTimestampBeforeNow    AudienceConditionOperator = "is_timestamp_before_now"
	AudienceConditionOperatorIsTimestampOnOrAfterNow AudienceConditionOperator = "is_timestamp_on_or_after_now"
	AudienceConditionOperatorIsAudienceMember        AudienceConditionOperator = "is_audience_member"
	AudienceConditionOperatorIsNotAudienceMember     AudienceConditionOperator = "is_not_audience_member"
)

// A condition to evaluate for audience membership.
//
// The properties Operator, Property are required.
type AudienceConditionParam struct {
	// The operator to use when evaluating the condition. `is_audience_member` and
	// `is_not_audience_member` can't be used when creating or updating an audience.
	//
	// Any of "equal_to", "not_equal_to", "greater_than", "less_than",
	// "greater_than_or_equal_to", "less_than_or_equal_to", "contains", "not_contains",
	// "contains_all", "not_contains_all", "is_timestamp_before",
	// "is_timestamp_on_or_after", "is_timestamp_between", "is_between", "empty",
	// "not_empty", "exists", "not_exists", "is_timestamp", "is_timestamp_before_now",
	// "is_timestamp_on_or_after_now", "is_audience_member", "is_not_audience_member".
	Operator AudienceConditionOperator `json:"operator,omitzero" api:"required"`
	// The property to be evaluated. Properties are dynamic values using path
	// expressions like `recipient.plan` or `recipient.created_at`.
	Property string `json:"property" api:"required"`
	// The argument to compare against. Can be a static value (string, number, boolean)
	// or a dynamic path expression. For `is_timestamp_between`, a JSON object with ISO
	// 8601 `start` and `end` datetimes, where `start` is before `end`.
	Argument param.Opt[string] `json:"argument,omitzero"`
	paramObj
}

func (r AudienceConditionParam) MarshalJSON() (data []byte, err error) {
	type shadow AudienceConditionParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *AudienceConditionParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func AudienceRequestParamOfStatic(name string) AudienceRequestUnionParam {
	var static AudienceRequestStaticParam
	static.Name = name
	return AudienceRequestUnionParam{OfStatic: &static}
}

func AudienceRequestParamOfDynamic(name string) AudienceRequestUnionParam {
	var dynamic AudienceRequestDynamicParam
	dynamic.Name = name
	return AudienceRequestUnionParam{OfDynamic: &dynamic}
}

// Only one field can be non-zero.
//
// Use [param.IsOmitted] to confirm if a field is set.
type AudienceRequestUnionParam struct {
	OfStatic  *AudienceRequestStaticParam  `json:",omitzero,inline"`
	OfDynamic *AudienceRequestDynamicParam `json:",omitzero,inline"`
	paramUnion
}

func (u AudienceRequestUnionParam) MarshalJSON() ([]byte, error) {
	return param.MarshalUnion(u, u.OfStatic, u.OfDynamic)
}
func (u *AudienceRequestUnionParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, u)
}

func (u *AudienceRequestUnionParam) asAny() any {
	if !param.IsOmitted(u.OfStatic) {
		return u.OfStatic
	} else if !param.IsOmitted(u.OfDynamic) {
		return u.OfDynamic
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u AudienceRequestUnionParam) GetSegments() []AudienceRequestDynamicSegmentParam {
	if vt := u.OfDynamic; vt != nil {
		return vt.Segments
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u AudienceRequestUnionParam) GetName() *string {
	if vt := u.OfStatic; vt != nil {
		return (*string)(&vt.Name)
	} else if vt := u.OfDynamic; vt != nil {
		return (*string)(&vt.Name)
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u AudienceRequestUnionParam) GetType() *string {
	if vt := u.OfStatic; vt != nil {
		return (*string)(&vt.Type)
	} else if vt := u.OfDynamic; vt != nil {
		return (*string)(&vt.Type)
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u AudienceRequestUnionParam) GetDescription() *string {
	if vt := u.OfStatic; vt != nil && vt.Description.Valid() {
		return &vt.Description.Value
	} else if vt := u.OfDynamic; vt != nil && vt.Description.Valid() {
		return &vt.Description.Value
	}
	return nil
}

func init() {
	apijson.RegisterUnion[AudienceRequestUnionParam](
		"type",
		apijson.Discriminator[AudienceRequestStaticParam]("static"),
		apijson.Discriminator[AudienceRequestDynamicParam]("dynamic"),
	)
}

// Request body for creating/updating a static audience.
//
// The properties Name, Type are required.
type AudienceRequestStaticParam struct {
	// The name of the audience.
	Name string `json:"name" api:"required"`
	// A description of the audience.
	Description param.Opt[string] `json:"description,omitzero"`
	// The type of audience. Set to `static` for static audiences.
	//
	// This field can be elided, and will marshal its zero value as "static".
	Type constant.Static `json:"type" default:"static"`
	paramObj
}

func (r AudienceRequestStaticParam) MarshalJSON() (data []byte, err error) {
	type shadow AudienceRequestStaticParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *AudienceRequestStaticParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Request body for creating/updating a dynamic audience.
//
// The properties Name, Type are required.
type AudienceRequestDynamicParam struct {
	// The name of the audience.
	Name string `json:"name" api:"required"`
	// A description of the audience.
	Description param.Opt[string] `json:"description,omitzero"`
	// A list of segments that define the dynamic audience membership criteria. Each
	// segment contains one or more conditions joined by AND. Multiple segments are
	// joined by OR. At most 10 segments.
	Segments []AudienceRequestDynamicSegmentParam `json:"segments,omitzero"`
	// The type of audience. Set to `dynamic` for dynamic audiences.
	//
	// This field can be elided, and will marshal its zero value as "dynamic".
	Type constant.Dynamic `json:"type" default:"dynamic"`
	paramObj
}

func (r AudienceRequestDynamicParam) MarshalJSON() (data []byte, err error) {
	type shadow AudienceRequestDynamicParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *AudienceRequestDynamicParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The property Conditions is required.
type AudienceRequestDynamicSegmentParam struct {
	// A list of conditions within this segment, joined by AND. At most 10 conditions.
	Conditions []AudienceConditionParam `json:"conditions,omitzero" api:"required"`
	paramObj
}

func (r AudienceRequestDynamicSegmentParam) MarshalJSON() (data []byte, err error) {
	type shadow AudienceRequestDynamicSegmentParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *AudienceRequestDynamicSegmentParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// A dynamic audience where membership is determined by segment conditions
// evaluated at runtime.
type DynamicAudience struct {
	// The timestamp of when the audience was created.
	CreatedAt time.Time `json:"created_at" api:"required" format:"date-time"`
	// The slug of the environment in which the audience exists.
	Environment string `json:"environment" api:"required"`
	// The unique key of the audience.
	Key string `json:"key" api:"required"`
	// The name of the audience.
	Name string `json:"name" api:"required"`
	// The type of audience. Always `dynamic` for dynamic audiences.
	//
	// Any of "dynamic".
	Type DynamicAudienceType `json:"type" api:"required"`
	// The timestamp of when the audience was last updated.
	UpdatedAt time.Time `json:"updated_at" api:"required" format:"date-time"`
	// A description of the audience.
	Description string `json:"description" api:"nullable"`
	// A list of segments that define the dynamic audience membership criteria. Each
	// segment contains one or more conditions joined by AND. Multiple segments are
	// joined by OR.
	Segments []DynamicAudienceSegment `json:"segments"`
	// The SHA hash of the audience data.
	Sha string `json:"sha" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		CreatedAt   respjson.Field
		Environment respjson.Field
		Key         respjson.Field
		Name        respjson.Field
		Type        respjson.Field
		UpdatedAt   respjson.Field
		Description respjson.Field
		Segments    respjson.Field
		Sha         respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r DynamicAudience) RawJSON() string { return r.JSON.raw }
func (r *DynamicAudience) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The type of audience. Always `dynamic` for dynamic audiences.
type DynamicAudienceType string

const (
	DynamicAudienceTypeDynamic DynamicAudienceType = "dynamic"
)

type DynamicAudienceSegment struct {
	// A list of conditions within this segment, joined by AND.
	Conditions []AudienceCondition `json:"conditions" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Conditions  respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r DynamicAudienceSegment) RawJSON() string { return r.JSON.raw }
func (r *DynamicAudienceSegment) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// A static audience where members are explicitly added or removed via the API.
type StaticAudience struct {
	// The timestamp of when the audience was created.
	CreatedAt time.Time `json:"created_at" api:"required" format:"date-time"`
	// The slug of the environment in which the audience exists.
	Environment string `json:"environment" api:"required"`
	// The unique key of the audience.
	Key string `json:"key" api:"required"`
	// The name of the audience.
	Name string `json:"name" api:"required"`
	// The type of audience. Always `static` for static audiences.
	//
	// Any of "static".
	Type StaticAudienceType `json:"type" api:"required"`
	// The timestamp of when the audience was last updated.
	UpdatedAt time.Time `json:"updated_at" api:"required" format:"date-time"`
	// A description of the audience.
	Description string `json:"description" api:"nullable"`
	// The SHA hash of the audience data.
	Sha string `json:"sha" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		CreatedAt   respjson.Field
		Environment respjson.Field
		Key         respjson.Field
		Name        respjson.Field
		Type        respjson.Field
		UpdatedAt   respjson.Field
		Description respjson.Field
		Sha         respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r StaticAudience) RawJSON() string { return r.JSON.raw }
func (r *StaticAudience) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The type of audience. Always `static` for static audiences.
type StaticAudienceType string

const (
	StaticAudienceTypeStatic StaticAudienceType = "static"
)

// The response from archiving an audience.
type AudienceArchiveResponse struct {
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
func (r AudienceArchiveResponse) RawJSON() string { return r.JSON.raw }
func (r *AudienceArchiveResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Wraps the Audience response under the `audience` key.
type AudienceDiscardResponse struct {
	// An audience defines a set of users that can be targeted for notifications. Can
	// be either a `StaticAudience` (members explicitly added/removed) or a
	// `DynamicAudience` (members determined by segment conditions).
	Audience AudienceUnion `json:"audience" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Audience    respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r AudienceDiscardResponse) RawJSON() string { return r.JSON.raw }
func (r *AudienceDiscardResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Wraps the Audience response under the `audience` key.
type AudienceUnarchiveResponse struct {
	// An audience defines a set of users that can be targeted for notifications. Can
	// be either a `StaticAudience` (members explicitly added/removed) or a
	// `DynamicAudience` (members determined by segment conditions).
	Audience AudienceUnion `json:"audience" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Audience    respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r AudienceUnarchiveResponse) RawJSON() string { return r.JSON.raw }
func (r *AudienceUnarchiveResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Wraps the Audience response under the `audience` key.
type AudienceUpsertResponse struct {
	// An audience defines a set of users that can be targeted for notifications. Can
	// be either a `StaticAudience` (members explicitly added/removed) or a
	// `DynamicAudience` (members determined by segment conditions).
	Audience AudienceUnion `json:"audience" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Audience    respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r AudienceUpsertResponse) RawJSON() string { return r.JSON.raw }
func (r *AudienceUpsertResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Wraps the Audience response under the `audience` key.
type AudienceValidateResponse struct {
	// An audience defines a set of users that can be targeted for notifications. Can
	// be either a `StaticAudience` (members explicitly added/removed) or a
	// `DynamicAudience` (members determined by segment conditions).
	Audience AudienceUnion `json:"audience" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Audience    respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r AudienceValidateResponse) RawJSON() string { return r.JSON.raw }
func (r *AudienceValidateResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type AudienceGetParams struct {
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
	paramObj
}

// URLQuery serializes [AudienceGetParams]'s query parameters as `url.Values`.
func (r AudienceGetParams) URLQuery() (v url.Values, err error) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatBrackets,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}

type AudienceListParams struct {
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
	paramObj
}

// URLQuery serializes [AudienceListParams]'s query parameters as `url.Values`.
func (r AudienceListParams) URLQuery() (v url.Values, err error) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatBrackets,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}

type AudienceArchiveParams struct {
	// The environment slug. When omitted, the account's default environment is used.
	Environment param.Opt[string] `query:"environment,omitzero" json:"-"`
	paramObj
}

// URLQuery serializes [AudienceArchiveParams]'s query parameters as `url.Values`.
func (r AudienceArchiveParams) URLQuery() (v url.Values, err error) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatBrackets,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}

type AudienceDiscardParams struct {
	// The environment slug. When omitted, the account's default environment is used.
	Environment param.Opt[string] `query:"environment,omitzero" json:"-"`
	paramObj
}

// URLQuery serializes [AudienceDiscardParams]'s query parameters as `url.Values`.
func (r AudienceDiscardParams) URLQuery() (v url.Values, err error) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatBrackets,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}

type AudienceUnarchiveParams struct {
	// The environment slug. When omitted, the account's default environment is used.
	Environment param.Opt[string] `query:"environment,omitzero" json:"-"`
	paramObj
}

// URLQuery serializes [AudienceUnarchiveParams]'s query parameters as
// `url.Values`.
func (r AudienceUnarchiveParams) URLQuery() (v url.Values, err error) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatBrackets,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}

type AudienceUpsertParams struct {
	// An audience object with attributes to create or update an audience. Use
	// `type: static` for audiences with explicitly managed members, or `type: dynamic`
	// for audiences with segment-based membership.
	Audience AudienceRequestUnionParam `json:"audience,omitzero" api:"required"`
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
	paramObj
}

func (r AudienceUpsertParams) MarshalJSON() (data []byte, err error) {
	type shadow AudienceUpsertParams
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *AudienceUpsertParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// URLQuery serializes [AudienceUpsertParams]'s query parameters as `url.Values`.
func (r AudienceUpsertParams) URLQuery() (v url.Values, err error) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatBrackets,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}

type AudienceValidateParams struct {
	// An audience object with attributes to create or update an audience. Use
	// `type: static` for audiences with explicitly managed members, or `type: dynamic`
	// for audiences with segment-based membership.
	Audience AudienceRequestUnionParam `json:"audience,omitzero" api:"required"`
	// The slug of a branch to use. When `environment` is omitted, the branch is
	// resolved from Development after the account default is injected. When
	// `environment` is supplied, it must be `"development"`.
	Branch param.Opt[string] `query:"branch,omitzero" json:"-"`
	// The environment slug. When omitted, the account's default environment is used.
	Environment param.Opt[string] `query:"environment,omitzero" json:"-"`
	paramObj
}

func (r AudienceValidateParams) MarshalJSON() (data []byte, err error) {
	type shadow AudienceValidateParams
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *AudienceValidateParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// URLQuery serializes [AudienceValidateParams]'s query parameters as `url.Values`.
func (r AudienceValidateParams) URLQuery() (v url.Values, err error) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatBrackets,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}
