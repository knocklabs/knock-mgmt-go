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

// ChannelGroupService contains methods and other services that help with
// interacting with the knock mgmt API.
//
// Note, unlike clients, this service does not read variables from the environment
// automatically. You should not instantiate this service directly, and instead use
// the [NewChannelGroupService] method instead.
type ChannelGroupService struct {
	Options []option.RequestOption
}

// NewChannelGroupService generates a new service that applies the given options to
// each request. These options are applied after the parent client's options (if
// there is one), and before any request-specific options.
func NewChannelGroupService(opts ...option.RequestOption) (r ChannelGroupService) {
	r = ChannelGroupService{}
	r.Options = opts
	return
}

// Get a channel group by its key.
func (r *ChannelGroupService) Get(ctx context.Context, channelGroupKey string, opts ...option.RequestOption) (res *ChannelGroup, err error) {
	opts = slices.Concat(r.Options, opts)
	if channelGroupKey == "" {
		err = errors.New("missing required channel_group_key parameter")
		return nil, err
	}
	path := fmt.Sprintf("v1/channel_groups/%s", channelGroupKey)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, nil, &res, opts...)
	return res, err
}

// Returns a paginated list of channel groups. Note: the list of channel groups is
// across the entire account, not scoped to an environment.
func (r *ChannelGroupService) List(ctx context.Context, query ChannelGroupListParams, opts ...option.RequestOption) (res *pagination.EntriesCursor[ChannelGroup], err error) {
	var raw *http.Response
	opts = slices.Concat(r.Options, opts)
	opts = append([]option.RequestOption{option.WithResponseInto(&raw)}, opts...)
	path := "v1/channel_groups"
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

// Returns a paginated list of channel groups. Note: the list of channel groups is
// across the entire account, not scoped to an environment.
func (r *ChannelGroupService) ListAutoPaging(ctx context.Context, query ChannelGroupListParams, opts ...option.RequestOption) *pagination.EntriesCursorAutoPager[ChannelGroup] {
	return pagination.NewEntriesCursorAutoPager(r.List(ctx, query, opts...))
}

// Archives (soft deletes) a channel group by key. Channel groups are account-wide,
// so this deletes the group in every environment.
//
// Returns a 422 with the code `channel_group_in_use` while a workflow that isn't
// archived, or a broadcast that hasn't been sent, targets the group in any
// environment or branch. Knock checks both a workflow's saved changes and its
// published version. Deleting a group frees its key, so upserting the same key
// afterward creates a new channel group.
func (r *ChannelGroupService) Delete(ctx context.Context, channelGroupKey string, opts ...option.RequestOption) (err error) {
	opts = slices.Concat(r.Options, opts)
	opts = append([]option.RequestOption{option.WithHeader("Accept", "*/*")}, opts...)
	if channelGroupKey == "" {
		err = errors.New("missing required channel_group_key parameter")
		return err
	}
	path := fmt.Sprintf("v1/channel_groups/%s", channelGroupKey)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodDelete, path, nil, nil, opts...)
	return err
}

// Creates or updates a channel group by key. Channel groups are account-wide, so a
// change takes effect immediately in every environment, without a commit.
//
// When `operator` is `any` and the group has more than one rule, every rule except
// the last must be an `if` or `unless` rule. Returns a 422 when an `always` rule
// comes before the last rule.
func (r *ChannelGroupService) Upsert(ctx context.Context, channelGroupKey string, body ChannelGroupUpsertParams, opts ...option.RequestOption) (res *ChannelGroupUpsertResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	if channelGroupKey == "" {
		err = errors.New("missing required channel_group_key parameter")
		return nil, err
	}
	path := fmt.Sprintf("v1/channel_groups/%s", channelGroupKey)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPut, path, body, &res, opts...)
	return res, err
}

// A group of channels with rules for when they are applicable.
type ChannelGroup struct {
	// Rules for determining which channels should be used.
	ChannelRules []ChannelGroupRule `json:"channel_rules" api:"required"`
	// The type of channels contained in this group.
	//
	// Any of "email", "in_app", "in_app_feed", "in_app_guide", "sms", "push", "chat",
	// "http".
	ChannelType ChannelGroupChannelType `json:"channel_type" api:"required"`
	// The timestamp of when the channel group was created.
	CreatedAt time.Time `json:"created_at" api:"required" format:"date-time"`
	// Unique identifier for the channel group within a project.
	Key string `json:"key" api:"required"`
	// The human-readable name of the channel group.
	Name string `json:"name" api:"required"`
	// How many matching rules send. `any` sends through the first matching rule's
	// channel only. `all` sends through every matching rule's channel.
	//
	// Any of "any", "all".
	Operator ChannelGroupOperator `json:"operator" api:"required"`
	// Whether this channel group was created by the system or a user.
	//
	// Any of "system", "user".
	Source ChannelGroupSource `json:"source" api:"required"`
	// The timestamp of when the channel group was last updated.
	UpdatedAt time.Time `json:"updated_at" api:"required" format:"date-time"`
	// The timestamp of when the channel group was archived (soft deleted).
	ArchivedAt time.Time `json:"archived_at" api:"nullable" format:"date-time"`
	// The resources where this channel group is visible as a step destination (e.g.
	// workflow, broadcast).
	//
	// Any of "workflow", "broadcast".
	VisibleIn []string `json:"visible_in"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ChannelRules respjson.Field
		ChannelType  respjson.Field
		CreatedAt    respjson.Field
		Key          respjson.Field
		Name         respjson.Field
		Operator     respjson.Field
		Source       respjson.Field
		UpdatedAt    respjson.Field
		ArchivedAt   respjson.Field
		VisibleIn    respjson.Field
		ExtraFields  map[string]respjson.Field
		raw          string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ChannelGroup) RawJSON() string { return r.JSON.raw }
func (r *ChannelGroup) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The type of channels contained in this group.
type ChannelGroupChannelType string

const (
	ChannelGroupChannelTypeEmail      ChannelGroupChannelType = "email"
	ChannelGroupChannelTypeInApp      ChannelGroupChannelType = "in_app"
	ChannelGroupChannelTypeInAppFeed  ChannelGroupChannelType = "in_app_feed"
	ChannelGroupChannelTypeInAppGuide ChannelGroupChannelType = "in_app_guide"
	ChannelGroupChannelTypeSMS        ChannelGroupChannelType = "sms"
	ChannelGroupChannelTypePush       ChannelGroupChannelType = "push"
	ChannelGroupChannelTypeChat       ChannelGroupChannelType = "chat"
	ChannelGroupChannelTypeHTTP       ChannelGroupChannelType = "http"
)

// How many matching rules send. `any` sends through the first matching rule's
// channel only. `all` sends through every matching rule's channel.
type ChannelGroupOperator string

const (
	ChannelGroupOperatorAny ChannelGroupOperator = "any"
	ChannelGroupOperatorAll ChannelGroupOperator = "all"
)

// Whether this channel group was created by the system or a user.
type ChannelGroupSource string

const (
	ChannelGroupSourceSystem ChannelGroupSource = "system"
	ChannelGroupSourceUser   ChannelGroupSource = "user"
)

// A rule that determines if a channel should be executed as part of a channel
// group.
type ChannelGroupRule struct {
	// A configured channel, which is a way to route messages to a provider.
	Channel Channel `json:"channel" api:"required"`
	// The timestamp of when the rule was created.
	CreatedAt time.Time `json:"created_at" api:"required" format:"date-time"`
	// The order index of this rule within the channel group.
	Index int64 `json:"index" api:"required"`
	// The type of rule (if = conditional, unless = negative conditional, always =
	// always apply).
	//
	// Any of "if", "unless", "always".
	RuleType ChannelGroupRuleRuleType `json:"rule_type" api:"required"`
	// The timestamp of when the rule was last updated.
	UpdatedAt time.Time `json:"updated_at" api:"required" format:"date-time"`
	// For conditional rules, the value to compare against. For `is_in_random_cohort`,
	// a 0–100 percentage with at most one decimal place.
	Argument string `json:"argument" api:"nullable"`
	// For conditional rules, the operator to apply. For `is_in_random_cohort`,
	// `variable` must be `recipient.id` and `argument` is a 0–100 percentage.
	//
	// Any of "equal_to", "not_equal_to", "greater_than", "less_than",
	// "greater_than_or_equal_to", "less_than_or_equal_to", "contains", "not_contains",
	// "contains_all", "not_contains_all", "is_timestamp_before",
	// "is_timestamp_on_or_after", "is_timestamp_between", "is_between", "empty",
	// "not_empty", "exists", "not_exists", "is_timestamp", "is_timestamp_before_now",
	// "is_timestamp_on_or_after_now", "is_audience_member", "is_not_audience_member",
	// "is_in_random_cohort".
	Operator ChannelGroupRuleOperator `json:"operator" api:"nullable"`
	// For conditional rules, the variable to evaluate. For `is_in_random_cohort`, must
	// be `recipient.id`.
	Variable string `json:"variable" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Channel     respjson.Field
		CreatedAt   respjson.Field
		Index       respjson.Field
		RuleType    respjson.Field
		UpdatedAt   respjson.Field
		Argument    respjson.Field
		Operator    respjson.Field
		Variable    respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ChannelGroupRule) RawJSON() string { return r.JSON.raw }
func (r *ChannelGroupRule) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The type of rule (if = conditional, unless = negative conditional, always =
// always apply).
type ChannelGroupRuleRuleType string

const (
	ChannelGroupRuleRuleTypeIf     ChannelGroupRuleRuleType = "if"
	ChannelGroupRuleRuleTypeUnless ChannelGroupRuleRuleType = "unless"
	ChannelGroupRuleRuleTypeAlways ChannelGroupRuleRuleType = "always"
)

// For conditional rules, the operator to apply. For `is_in_random_cohort`,
// `variable` must be `recipient.id` and `argument` is a 0–100 percentage.
type ChannelGroupRuleOperator string

const (
	ChannelGroupRuleOperatorEqualTo                 ChannelGroupRuleOperator = "equal_to"
	ChannelGroupRuleOperatorNotEqualTo              ChannelGroupRuleOperator = "not_equal_to"
	ChannelGroupRuleOperatorGreaterThan             ChannelGroupRuleOperator = "greater_than"
	ChannelGroupRuleOperatorLessThan                ChannelGroupRuleOperator = "less_than"
	ChannelGroupRuleOperatorGreaterThanOrEqualTo    ChannelGroupRuleOperator = "greater_than_or_equal_to"
	ChannelGroupRuleOperatorLessThanOrEqualTo       ChannelGroupRuleOperator = "less_than_or_equal_to"
	ChannelGroupRuleOperatorContains                ChannelGroupRuleOperator = "contains"
	ChannelGroupRuleOperatorNotContains             ChannelGroupRuleOperator = "not_contains"
	ChannelGroupRuleOperatorContainsAll             ChannelGroupRuleOperator = "contains_all"
	ChannelGroupRuleOperatorNotContainsAll          ChannelGroupRuleOperator = "not_contains_all"
	ChannelGroupRuleOperatorIsTimestampBefore       ChannelGroupRuleOperator = "is_timestamp_before"
	ChannelGroupRuleOperatorIsTimestampOnOrAfter    ChannelGroupRuleOperator = "is_timestamp_on_or_after"
	ChannelGroupRuleOperatorIsTimestampBetween      ChannelGroupRuleOperator = "is_timestamp_between"
	ChannelGroupRuleOperatorIsBetween               ChannelGroupRuleOperator = "is_between"
	ChannelGroupRuleOperatorEmpty                   ChannelGroupRuleOperator = "empty"
	ChannelGroupRuleOperatorNotEmpty                ChannelGroupRuleOperator = "not_empty"
	ChannelGroupRuleOperatorExists                  ChannelGroupRuleOperator = "exists"
	ChannelGroupRuleOperatorNotExists               ChannelGroupRuleOperator = "not_exists"
	ChannelGroupRuleOperatorIsTimestamp             ChannelGroupRuleOperator = "is_timestamp"
	ChannelGroupRuleOperatorIsTimestampBeforeNow    ChannelGroupRuleOperator = "is_timestamp_before_now"
	ChannelGroupRuleOperatorIsTimestampOnOrAfterNow ChannelGroupRuleOperator = "is_timestamp_on_or_after_now"
	ChannelGroupRuleOperatorIsAudienceMember        ChannelGroupRuleOperator = "is_audience_member"
	ChannelGroupRuleOperatorIsNotAudienceMember     ChannelGroupRuleOperator = "is_not_audience_member"
	ChannelGroupRuleOperatorIsInRandomCohort        ChannelGroupRuleOperator = "is_in_random_cohort"
)

// Wraps the ChannelGroup response under the `channel_group` key.
type ChannelGroupUpsertResponse struct {
	// A group of channels with rules for when they are applicable.
	ChannelGroup ChannelGroup `json:"channel_group" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ChannelGroup respjson.Field
		ExtraFields  map[string]respjson.Field
		raw          string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ChannelGroupUpsertResponse) RawJSON() string { return r.JSON.raw }
func (r *ChannelGroupUpsertResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type ChannelGroupListParams struct {
	// The cursor to fetch entries after.
	After param.Opt[string] `query:"after,omitzero" json:"-"`
	// The cursor to fetch entries before.
	Before param.Opt[string] `query:"before,omitzero" json:"-"`
	// The number of entries to fetch per-page.
	Limit param.Opt[int64] `query:"limit,omitzero" json:"-"`
	paramObj
}

// URLQuery serializes [ChannelGroupListParams]'s query parameters as `url.Values`.
func (r ChannelGroupListParams) URLQuery() (v url.Values, err error) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatBrackets,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}

type ChannelGroupUpsertParams struct {
	// A request to create or update a channel group.
	ChannelGroup ChannelGroupUpsertParamsChannelGroup `json:"channel_group,omitzero" api:"required"`
	paramObj
}

func (r ChannelGroupUpsertParams) MarshalJSON() (data []byte, err error) {
	type shadow ChannelGroupUpsertParams
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *ChannelGroupUpsertParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// A request to create or update a channel group.
//
// The properties ChannelType, Name are required.
type ChannelGroupUpsertParamsChannelGroup struct {
	// The type of channels contained in this group.
	//
	// Any of "email", "in_app", "in_app_feed", "in_app_guide", "sms", "push", "chat",
	// "http".
	ChannelType string `json:"channel_type,omitzero" api:"required"`
	// The human-readable name of the channel group.
	Name string `json:"name" api:"required"`
	// Rules for determining which channels should be used.
	ChannelRules []ChannelGroupUpsertParamsChannelGroupChannelRule `json:"channel_rules,omitzero"`
	// How many matching rules send. `any` sends through the first matching rule's
	// channel only. `all` sends through every matching rule's channel. Defaults to
	// `any`.
	//
	// Any of "any", "all".
	Operator string `json:"operator,omitzero"`
	// Optional. Where the channel group is visible as a step destination. Defaults to
	// both workflow and broadcast when creating; omitted on update preserves the
	// existing value.
	//
	// Any of "workflow", "broadcast".
	VisibleIn []string `json:"visible_in,omitzero"`
	paramObj
}

func (r ChannelGroupUpsertParamsChannelGroup) MarshalJSON() (data []byte, err error) {
	type shadow ChannelGroupUpsertParamsChannelGroup
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *ChannelGroupUpsertParamsChannelGroup) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func init() {
	apijson.RegisterFieldValidator[ChannelGroupUpsertParamsChannelGroup](
		"channel_type", "email", "in_app", "in_app_feed", "in_app_guide", "sms", "push", "chat", "http",
	)
	apijson.RegisterFieldValidator[ChannelGroupUpsertParamsChannelGroup](
		"operator", "any", "all",
	)
}

// A rule that determines if a channel should be executed as part of a channel
// group.
//
// The properties ChannelKey, RuleType are required.
type ChannelGroupUpsertParamsChannelGroupChannelRule struct {
	// The key of the channel this rule applies to.
	ChannelKey string `json:"channel_key" api:"required"`
	// The type of rule (if = conditional, unless = negative conditional, always =
	// always apply).
	//
	// Any of "if", "unless", "always".
	RuleType string `json:"rule_type,omitzero" api:"required"`
	// For conditional rules, the value to compare against. Required for `if` and
	// `unless` rules unless the operator takes no value, such as `exists`. For
	// `is_in_random_cohort`, a 0–100 percentage with at most one decimal place.
	Argument param.Opt[string] `json:"argument,omitzero"`
	// For conditional rules, the variable to evaluate. Required for `if` and `unless`
	// rules, except with an audience operator. For `is_in_random_cohort`, must be
	// `recipient.id`.
	Variable param.Opt[string] `json:"variable,omitzero"`
	// The order index of this rule within the channel group.
	Index param.Opt[int64] `json:"index,omitzero"`
	// For conditional rules, the operator to apply. Required for `if` and `unless`
	// rules. For `is_in_random_cohort`, `variable` must be `recipient.id` and
	// `argument` is a 0–100 percentage.
	//
	// Any of "equal_to", "not_equal_to", "greater_than", "less_than",
	// "greater_than_or_equal_to", "less_than_or_equal_to", "contains", "not_contains",
	// "contains_all", "not_contains_all", "is_timestamp_before",
	// "is_timestamp_on_or_after", "is_timestamp_between", "is_between", "empty",
	// "not_empty", "exists", "not_exists", "is_timestamp", "is_timestamp_before_now",
	// "is_timestamp_on_or_after_now", "is_audience_member", "is_not_audience_member",
	// "is_in_random_cohort".
	Operator string `json:"operator,omitzero"`
	paramObj
}

func (r ChannelGroupUpsertParamsChannelGroupChannelRule) MarshalJSON() (data []byte, err error) {
	type shadow ChannelGroupUpsertParamsChannelGroupChannelRule
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *ChannelGroupUpsertParamsChannelGroupChannelRule) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func init() {
	apijson.RegisterFieldValidator[ChannelGroupUpsertParamsChannelGroupChannelRule](
		"rule_type", "if", "unless", "always",
	)
	apijson.RegisterFieldValidator[ChannelGroupUpsertParamsChannelGroupChannelRule](
		"operator", "equal_to", "not_equal_to", "greater_than", "less_than", "greater_than_or_equal_to", "less_than_or_equal_to", "contains", "not_contains", "contains_all", "not_contains_all", "is_timestamp_before", "is_timestamp_on_or_after", "is_timestamp_between", "is_between", "empty", "not_empty", "exists", "not_exists", "is_timestamp", "is_timestamp_before_now", "is_timestamp_on_or_after_now", "is_audience_member", "is_not_audience_member", "is_in_random_cohort",
	)
}
