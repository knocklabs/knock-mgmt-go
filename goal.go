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
)

// Goals define event conditions that are tracked and attributed to messaging
// resources.
//
// GoalService contains methods and other services that help with interacting with
// the knock mgmt API.
//
// Note, unlike clients, this service does not read variables from the environment
// automatically. You should not instantiate this service directly, and instead use
// the [NewGoalService] method instead.
type GoalService struct {
	Options []option.RequestOption
	// Goals define event conditions that are tracked and attributed to messaging
	// resources.
	Attachments GoalAttachmentService
}

// NewGoalService generates a new service that applies the given options to each
// request. These options are applied after the parent client's options (if there
// is one), and before any request-specific options.
func NewGoalService(opts ...option.RequestOption) (r GoalService) {
	r = GoalService{}
	r.Options = opts
	r.Attachments = NewGoalAttachmentService(opts...)
	return
}

// Retrieve a goal by its key in a given environment.
func (r *GoalService) Get(ctx context.Context, goalKey string, query GoalGetParams, opts ...option.RequestOption) (res *Goal, err error) {
	opts = slices.Concat(r.Options, opts)
	if goalKey == "" {
		err = errors.New("missing required goal_key parameter")
		return nil, err
	}
	path := fmt.Sprintf("v1/goals/%s", goalKey)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, query, &res, opts...)
	return res, err
}

// Returns a paginated list of goals for the given environment.
func (r *GoalService) List(ctx context.Context, query GoalListParams, opts ...option.RequestOption) (res *pagination.EntriesCursor[Goal], err error) {
	var raw *http.Response
	opts = slices.Concat(r.Options, opts)
	opts = append([]option.RequestOption{option.WithResponseInto(&raw)}, opts...)
	path := "v1/goals"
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

// Returns a paginated list of goals for the given environment.
func (r *GoalService) ListAutoPaging(ctx context.Context, query GoalListParams, opts ...option.RequestOption) *pagination.EntriesCursorAutoPager[Goal] {
	return pagination.NewEntriesCursorAutoPager(r.List(ctx, query, opts...))
}

// Archives a given goal in this environment. Refuses if a workflow, guide, or
// broadcast in this environment is attached to the goal.
func (r *GoalService) Archive(ctx context.Context, goalKey string, body GoalArchiveParams, opts ...option.RequestOption) (res *GoalArchiveResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	if goalKey == "" {
		err = errors.New("missing required goal_key parameter")
		return nil, err
	}
	path := fmt.Sprintf("v1/goals/%s", goalKey)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodDelete, path, body, &res, opts...)
	return res, err
}

// Clones a goal into a destination environment.
func (r *GoalService) Clone(ctx context.Context, goalKey string, params GoalCloneParams, opts ...option.RequestOption) (res *GoalCloneResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	if goalKey == "" {
		err = errors.New("missing required goal_key parameter")
		return nil, err
	}
	path := fmt.Sprintf("v1/goals/%s/clone", goalKey)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, params, &res, opts...)
	return res, err
}

// Updates a goal of a given key, or creates a new one if it does not yet exist.
// The goal is published immediately; this endpoint does not accept a commit
// parameter.
func (r *GoalService) Upsert(ctx context.Context, goalKey string, params GoalUpsertParams, opts ...option.RequestOption) (res *GoalUpsertResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	if goalKey == "" {
		err = errors.New("missing required goal_key parameter")
		return nil, err
	}
	path := fmt.Sprintf("v1/goals/%s", goalKey)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPut, path, params, &res, opts...)
	return res, err
}

// Validates a goal payload without persisting it.
func (r *GoalService) Validate(ctx context.Context, goalKey string, params GoalValidateParams, opts ...option.RequestOption) (res *GoalValidateResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	if goalKey == "" {
		err = errors.New("missing required goal_key parameter")
		return nil, err
	}
	path := fmt.Sprintf("v1/goals/%s/validate", goalKey)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPut, path, params, &res, opts...)
	return res, err
}

// A goal defines an event condition that is tracked and attributed to messaging
// resources.
type Goal struct {
	// A goal condition consisting of a polymorphic event and optional match
	// conditions.
	Condition GoalCondition `json:"condition" api:"required"`
	// The timestamp of when the goal was created. (read-only).
	CreatedAt time.Time `json:"created_at" api:"required" format:"date-time"`
	// The slug of the environment in which the goal exists. (read-only).
	Environment string `json:"environment" api:"required"`
	// The unique key string for the goal. Must be at minimum 1 character and at
	// maximum 255 characters in length.
	Key string `json:"key" api:"required"`
	// A name for the goal. Must be at minimum 1 character and at maximum 255
	// characters in length.
	Name string `json:"name" api:"required"`
	// The SHA hash of the goal data. (read-only).
	Sha string `json:"sha" api:"required"`
	// The timestamp of when the goal was last updated. (read-only).
	UpdatedAt time.Time `json:"updated_at" api:"required" format:"date-time"`
	// An optional description for the goal. Maximum of 280 characters allowed.
	Description string `json:"description" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Condition   respjson.Field
		CreatedAt   respjson.Field
		Environment respjson.Field
		Key         respjson.Field
		Name        respjson.Field
		Sha         respjson.Field
		UpdatedAt   respjson.Field
		Description respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r Goal) RawJSON() string { return r.JSON.raw }
func (r *Goal) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// A goal condition consisting of a polymorphic event and optional match
// conditions.
type GoalCondition struct {
	// The event to track. Supports integration_source and audience event types.
	Event GoalConditionEventUnion `json:"event" api:"required"`
	// Optional list of condition groups; each group uses an operator (and/or) with
	// nested conditions.
	MatchConditions []ConditionGroupUnion `json:"match_conditions"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Event           respjson.Field
		MatchConditions respjson.Field
		ExtraFields     map[string]respjson.Field
		raw             string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r GoalCondition) RawJSON() string { return r.JSON.raw }
func (r *GoalCondition) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// ToParam converts this GoalCondition to a GoalConditionParam.
//
// Warning: the fields of the param type will not be present. ToParam should only
// be used at the last possible moment before sending a request. Test for this with
// GoalConditionParam.Overrides()
func (r GoalCondition) ToParam() GoalConditionParam {
	return param.Override[GoalConditionParam](json.RawMessage(r.RawJSON()))
}

// GoalConditionEventUnion contains all possible properties and values from
// [WorkflowWaitForEventIntegrationSourceEvent],
// [WorkflowWaitForEventAudienceEvent].
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
type GoalConditionEventUnion struct {
	EventKey  string `json:"event_key"`
	EventType string `json:"event_type"`
	// This field is from variant [WorkflowWaitForEventIntegrationSourceEvent].
	IntegrationSourceKey string `json:"integration_source_key"`
	// This field is from variant [WorkflowWaitForEventIntegrationSourceEvent].
	RecipientPath string `json:"recipient_path"`
	// This field is from variant [WorkflowWaitForEventAudienceEvent].
	AudienceKey string `json:"audience_key"`
	JSON        struct {
		EventKey             respjson.Field
		EventType            respjson.Field
		IntegrationSourceKey respjson.Field
		RecipientPath        respjson.Field
		AudienceKey          respjson.Field
		raw                  string
	} `json:"-"`
}

func (u GoalConditionEventUnion) AsWorkflowWaitForEventIntegrationSourceEvent() (v WorkflowWaitForEventIntegrationSourceEvent) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u GoalConditionEventUnion) AsWorkflowWaitForEventAudienceEvent() (v WorkflowWaitForEventAudienceEvent) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u GoalConditionEventUnion) RawJSON() string { return u.JSON.raw }

func (r *GoalConditionEventUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// A goal condition consisting of a polymorphic event and optional match
// conditions.
//
// The property Event is required.
type GoalConditionParam struct {
	// The event to track. Supports integration_source and audience event types.
	Event GoalConditionEventUnionParam `json:"event,omitzero" api:"required"`
	// Optional list of condition groups; each group uses an operator (and/or) with
	// nested conditions.
	MatchConditions []ConditionGroupUnionParam `json:"match_conditions,omitzero"`
	paramObj
}

func (r GoalConditionParam) MarshalJSON() (data []byte, err error) {
	type shadow GoalConditionParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *GoalConditionParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Only one field can be non-zero.
//
// Use [param.IsOmitted] to confirm if a field is set.
type GoalConditionEventUnionParam struct {
	OfWorkflowWaitForEventIntegrationSourceEvent *WorkflowWaitForEventIntegrationSourceEventParam `json:",omitzero,inline"`
	OfWorkflowWaitForEventAudienceEvent          *WorkflowWaitForEventAudienceEventParam          `json:",omitzero,inline"`
	paramUnion
}

func (u GoalConditionEventUnionParam) MarshalJSON() ([]byte, error) {
	return param.MarshalUnion(u, u.OfWorkflowWaitForEventIntegrationSourceEvent, u.OfWorkflowWaitForEventAudienceEvent)
}
func (u *GoalConditionEventUnionParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, u)
}

func (u *GoalConditionEventUnionParam) asAny() any {
	if !param.IsOmitted(u.OfWorkflowWaitForEventIntegrationSourceEvent) {
		return u.OfWorkflowWaitForEventIntegrationSourceEvent
	} else if !param.IsOmitted(u.OfWorkflowWaitForEventAudienceEvent) {
		return u.OfWorkflowWaitForEventAudienceEvent
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u GoalConditionEventUnionParam) GetIntegrationSourceKey() *string {
	if vt := u.OfWorkflowWaitForEventIntegrationSourceEvent; vt != nil {
		return &vt.IntegrationSourceKey
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u GoalConditionEventUnionParam) GetRecipientPath() *string {
	if vt := u.OfWorkflowWaitForEventIntegrationSourceEvent; vt != nil && vt.RecipientPath.Valid() {
		return &vt.RecipientPath.Value
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u GoalConditionEventUnionParam) GetAudienceKey() *string {
	if vt := u.OfWorkflowWaitForEventAudienceEvent; vt != nil {
		return &vt.AudienceKey
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u GoalConditionEventUnionParam) GetEventKey() *string {
	if vt := u.OfWorkflowWaitForEventIntegrationSourceEvent; vt != nil {
		return (*string)(&vt.EventKey)
	} else if vt := u.OfWorkflowWaitForEventAudienceEvent; vt != nil {
		return (*string)(&vt.EventKey)
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u GoalConditionEventUnionParam) GetEventType() *string {
	if vt := u.OfWorkflowWaitForEventIntegrationSourceEvent; vt != nil {
		return (*string)(&vt.EventType)
	} else if vt := u.OfWorkflowWaitForEventAudienceEvent; vt != nil {
		return (*string)(&vt.EventType)
	}
	return nil
}

// A goal payload for upsert or validate.
//
// The properties Condition, Name are required.
type GoalRequestParam struct {
	// A goal condition consisting of a polymorphic event and optional match
	// conditions.
	Condition GoalConditionParam `json:"condition,omitzero" api:"required"`
	// A name for the goal. Must be at minimum 1 character and at maximum 255
	// characters in length.
	Name string `json:"name" api:"required"`
	// An optional description for the goal. Maximum of 280 characters allowed.
	Description param.Opt[string] `json:"description,omitzero"`
	paramObj
}

func (r GoalRequestParam) MarshalJSON() (data []byte, err error) {
	type shadow GoalRequestParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *GoalRequestParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// An audience membership event to wait for when a recipient enters or exits an
// audience.
type WorkflowWaitForEventAudienceEvent struct {
	// The key of the audience to wait for membership changes.
	AudienceKey string `json:"audience_key" api:"required"`
	// The audience membership transition to wait for.
	//
	// Any of "enter", "exit".
	EventKey WorkflowWaitForEventAudienceEventEventKey `json:"event_key" api:"required"`
	// The type of event to wait for.
	//
	// Any of "audience".
	EventType WorkflowWaitForEventAudienceEventEventType `json:"event_type" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		AudienceKey respjson.Field
		EventKey    respjson.Field
		EventType   respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkflowWaitForEventAudienceEvent) RawJSON() string { return r.JSON.raw }
func (r *WorkflowWaitForEventAudienceEvent) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// ToParam converts this WorkflowWaitForEventAudienceEvent to a
// WorkflowWaitForEventAudienceEventParam.
//
// Warning: the fields of the param type will not be present. ToParam should only
// be used at the last possible moment before sending a request. Test for this with
// WorkflowWaitForEventAudienceEventParam.Overrides()
func (r WorkflowWaitForEventAudienceEvent) ToParam() WorkflowWaitForEventAudienceEventParam {
	return param.Override[WorkflowWaitForEventAudienceEventParam](json.RawMessage(r.RawJSON()))
}

// The audience membership transition to wait for.
type WorkflowWaitForEventAudienceEventEventKey string

const (
	WorkflowWaitForEventAudienceEventEventKeyEnter WorkflowWaitForEventAudienceEventEventKey = "enter"
	WorkflowWaitForEventAudienceEventEventKeyExit  WorkflowWaitForEventAudienceEventEventKey = "exit"
)

// The type of event to wait for.
type WorkflowWaitForEventAudienceEventEventType string

const (
	WorkflowWaitForEventAudienceEventEventTypeAudience WorkflowWaitForEventAudienceEventEventType = "audience"
)

// An audience membership event to wait for when a recipient enters or exits an
// audience.
//
// The properties AudienceKey, EventKey, EventType are required.
type WorkflowWaitForEventAudienceEventParam struct {
	// The key of the audience to wait for membership changes.
	AudienceKey string `json:"audience_key" api:"required"`
	// The audience membership transition to wait for.
	//
	// Any of "enter", "exit".
	EventKey WorkflowWaitForEventAudienceEventEventKey `json:"event_key,omitzero" api:"required"`
	// The type of event to wait for.
	//
	// Any of "audience".
	EventType WorkflowWaitForEventAudienceEventEventType `json:"event_type,omitzero" api:"required"`
	paramObj
}

func (r WorkflowWaitForEventAudienceEventParam) MarshalJSON() (data []byte, err error) {
	type shadow WorkflowWaitForEventAudienceEventParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *WorkflowWaitForEventAudienceEventParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// An integration source event to wait for.
type WorkflowWaitForEventIntegrationSourceEvent struct {
	// The name of the event to wait for.
	EventKey string `json:"event_key" api:"required"`
	// The type of event to wait for.
	//
	// Any of "integration_source".
	EventType WorkflowWaitForEventIntegrationSourceEventEventType `json:"event_type" api:"required"`
	// The key of the integration source that emits the event to wait for.
	IntegrationSourceKey string `json:"integration_source_key" api:"required"`
	// JSON path into the source event that yields the recipient user ID, for example,
	// body.userId. For legacy sources, use the field name without prefixing body. When
	// omitted, a default will be automatically set.
	RecipientPath string `json:"recipient_path" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		EventKey             respjson.Field
		EventType            respjson.Field
		IntegrationSourceKey respjson.Field
		RecipientPath        respjson.Field
		ExtraFields          map[string]respjson.Field
		raw                  string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkflowWaitForEventIntegrationSourceEvent) RawJSON() string { return r.JSON.raw }
func (r *WorkflowWaitForEventIntegrationSourceEvent) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// ToParam converts this WorkflowWaitForEventIntegrationSourceEvent to a
// WorkflowWaitForEventIntegrationSourceEventParam.
//
// Warning: the fields of the param type will not be present. ToParam should only
// be used at the last possible moment before sending a request. Test for this with
// WorkflowWaitForEventIntegrationSourceEventParam.Overrides()
func (r WorkflowWaitForEventIntegrationSourceEvent) ToParam() WorkflowWaitForEventIntegrationSourceEventParam {
	return param.Override[WorkflowWaitForEventIntegrationSourceEventParam](json.RawMessage(r.RawJSON()))
}

// The type of event to wait for.
type WorkflowWaitForEventIntegrationSourceEventEventType string

const (
	WorkflowWaitForEventIntegrationSourceEventEventTypeIntegrationSource WorkflowWaitForEventIntegrationSourceEventEventType = "integration_source"
)

// An integration source event to wait for.
//
// The properties EventKey, EventType, IntegrationSourceKey are required.
type WorkflowWaitForEventIntegrationSourceEventParam struct {
	// The name of the event to wait for.
	EventKey string `json:"event_key" api:"required"`
	// The type of event to wait for.
	//
	// Any of "integration_source".
	EventType WorkflowWaitForEventIntegrationSourceEventEventType `json:"event_type,omitzero" api:"required"`
	// The key of the integration source that emits the event to wait for.
	IntegrationSourceKey string `json:"integration_source_key" api:"required"`
	// JSON path into the source event that yields the recipient user ID, for example,
	// body.userId. For legacy sources, use the field name without prefixing body. When
	// omitted, a default will be automatically set.
	RecipientPath param.Opt[string] `json:"recipient_path,omitzero"`
	paramObj
}

func (r WorkflowWaitForEventIntegrationSourceEventParam) MarshalJSON() (data []byte, err error) {
	type shadow WorkflowWaitForEventIntegrationSourceEventParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *WorkflowWaitForEventIntegrationSourceEventParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The response from archiving a goal.
type GoalArchiveResponse struct {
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
func (r GoalArchiveResponse) RawJSON() string { return r.JSON.raw }
func (r *GoalArchiveResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Wraps the Goal response under the `goal` key.
type GoalCloneResponse struct {
	// A goal defines an event condition that is tracked and attributed to messaging
	// resources.
	Goal Goal `json:"goal" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Goal        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r GoalCloneResponse) RawJSON() string { return r.JSON.raw }
func (r *GoalCloneResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Wraps the Goal response under the `goal` key.
type GoalUpsertResponse struct {
	// A goal defines an event condition that is tracked and attributed to messaging
	// resources.
	Goal Goal `json:"goal" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Goal        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r GoalUpsertResponse) RawJSON() string { return r.JSON.raw }
func (r *GoalUpsertResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Wraps the Goal response under the `goal` key.
type GoalValidateResponse struct {
	// A goal defines an event condition that is tracked and attributed to messaging
	// resources.
	Goal Goal `json:"goal" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Goal        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r GoalValidateResponse) RawJSON() string { return r.JSON.raw }
func (r *GoalValidateResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type GoalGetParams struct {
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

// URLQuery serializes [GoalGetParams]'s query parameters as `url.Values`.
func (r GoalGetParams) URLQuery() (v url.Values, err error) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatBrackets,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}

type GoalListParams struct {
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

// URLQuery serializes [GoalListParams]'s query parameters as `url.Values`.
func (r GoalListParams) URLQuery() (v url.Values, err error) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatBrackets,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}

type GoalArchiveParams struct {
	// The environment slug. When omitted, the account's default environment is used.
	Environment param.Opt[string] `query:"environment,omitzero" json:"-"`
	paramObj
}

// URLQuery serializes [GoalArchiveParams]'s query parameters as `url.Values`.
func (r GoalArchiveParams) URLQuery() (v url.Values, err error) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatBrackets,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}

type GoalCloneParams struct {
	// The destination key, name, and environment for the cloned goal.
	Clone GoalCloneParamsClone `json:"clone,omitzero" api:"required"`
	// The environment slug. When omitted, the account's default environment is used.
	Environment param.Opt[string] `query:"environment,omitzero" json:"-"`
	paramObj
}

func (r GoalCloneParams) MarshalJSON() (data []byte, err error) {
	type shadow GoalCloneParams
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *GoalCloneParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// URLQuery serializes [GoalCloneParams]'s query parameters as `url.Values`.
func (r GoalCloneParams) URLQuery() (v url.Values, err error) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatBrackets,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}

// The destination key, name, and environment for the cloned goal.
//
// The properties Environment, Key, Name are required.
type GoalCloneParamsClone struct {
	// The destination environment slug.
	Environment string `json:"environment" api:"required"`
	// The key for the cloned goal.
	Key string `json:"key" api:"required"`
	// The name for the cloned goal.
	Name string `json:"name" api:"required"`
	paramObj
}

func (r GoalCloneParamsClone) MarshalJSON() (data []byte, err error) {
	type shadow GoalCloneParamsClone
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *GoalCloneParamsClone) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type GoalUpsertParams struct {
	// A goal payload for upsert or validate.
	Goal GoalRequestParam `json:"goal,omitzero" api:"required"`
	// Whether to annotate the resource. Only used in the Knock CLI.
	Annotate param.Opt[bool] `query:"annotate,omitzero" json:"-"`
	// The environment slug. When omitted, the account's default environment is used.
	Environment param.Opt[string] `query:"environment,omitzero" json:"-"`
	paramObj
}

func (r GoalUpsertParams) MarshalJSON() (data []byte, err error) {
	type shadow GoalUpsertParams
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *GoalUpsertParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// URLQuery serializes [GoalUpsertParams]'s query parameters as `url.Values`.
func (r GoalUpsertParams) URLQuery() (v url.Values, err error) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatBrackets,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}

type GoalValidateParams struct {
	// A goal payload for upsert or validate.
	Goal GoalRequestParam `json:"goal,omitzero" api:"required"`
	// The slug of a branch to use. When `environment` is omitted, the branch is
	// resolved from Development after the account default is injected. When
	// `environment` is supplied, it must be `"development"`.
	Branch param.Opt[string] `query:"branch,omitzero" json:"-"`
	// The environment slug. When omitted, the account's default environment is used.
	Environment param.Opt[string] `query:"environment,omitzero" json:"-"`
	paramObj
}

func (r GoalValidateParams) MarshalJSON() (data []byte, err error) {
	type shadow GoalValidateParams
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *GoalValidateParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// URLQuery serializes [GoalValidateParams]'s query parameters as `url.Values`.
func (r GoalValidateParams) URLQuery() (v url.Values, err error) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatBrackets,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}
