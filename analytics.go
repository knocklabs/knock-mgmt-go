// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package knockmapi

import (
	"context"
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
)

// Analytics report message counts and engagement for the resources in an
// environment.
//
// AnalyticsService contains methods and other services that help with interacting
// with the knock mgmt API.
//
// Note, unlike clients, this service does not read variables from the environment
// automatically. You should not instantiate this service directly, and instead use
// the [NewAnalyticsService] method instead.
type AnalyticsService struct {
	Options []option.RequestOption
}

// NewAnalyticsService generates a new service that applies the given options to
// each request. These options are applied after the parent client's options (if
// there is one), and before any request-specific options.
func NewAnalyticsService(opts ...option.RequestOption) (r AnalyticsService) {
	r = AnalyticsService{}
	r.Options = opts
	return
}

// Returns aggregate message counts for one environment over a time range, with
// totals, unique recipients and a daily series broken down by workflow, guide,
// channel, channel type, delivery status and engagement status.
//
// The range defaults to the 14 days before `ending_at`, which defaults to now, and
// can span at most 90 days. Messages are counted in whole days in `timezone`, so
// the range is widened to the start of the day that `starting_at` falls in and the
// end of the day that `ending_at` falls in, or now if that's sooner. Ranges are
// cut to the account's data retention window, and the response returns the range
// that was counted.
func (r *AnalyticsService) Messages(ctx context.Context, query AnalyticsMessagesParams, opts ...option.RequestOption) (res *AnalyticsMessagesResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	path := "v1/analytics/messages"
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, query, &res, opts...)
	return res, err
}

// Message counts keyed by the value of each attribute. A dimension with no
// messages is an empty object.
type MessageAnalyticsBreakdown struct {
	// Message counts keyed by channel key. Messages sent through a channel that has
	// since been deleted aren't counted here, so these counts can sum to less than the
	// total.
	Channel map[string]int64 `json:"channel" api:"required"`
	// Message counts keyed by channel type.
	ChannelType map[string]int64 `json:"channel_type" api:"required"`
	// Message counts keyed by delivery status.
	DeliveryStatus map[string]int64 `json:"delivery_status" api:"required"`
	// Message counts keyed by engagement status.
	EngagementStatus map[string]int64 `json:"engagement_status" api:"required"`
	// Message counts keyed by guide key.
	Guide map[string]int64 `json:"guide" api:"required"`
	// Message counts keyed by workflow key.
	Workflow map[string]int64 `json:"workflow" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Channel          respjson.Field
		ChannelType      respjson.Field
		DeliveryStatus   respjson.Field
		EngagementStatus respjson.Field
		Guide            respjson.Field
		Workflow         respjson.Field
		ExtraFields      map[string]respjson.Field
		raw              string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r MessageAnalyticsBreakdown) RawJSON() string { return r.JSON.raw }
func (r *MessageAnalyticsBreakdown) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Aggregate message counts for one environment over a time range, with a daily
// series.
type AnalyticsMessagesResponse struct {
	// The end of the range that was counted, at the end of a day in `timezone` or the
	// time of the request if that's sooner.
	EndingAt time.Time `json:"ending_at" api:"required" format:"date-time"`
	// Message counts per day, oldest first.
	Series []AnalyticsMessagesResponseSeries `json:"series" api:"required"`
	// The start of the range that was counted, at the start of a day in `timezone`.
	// Later than the requested start when the account's data retention window cut the
	// range.
	StartingAt time.Time `json:"starting_at" api:"required" format:"date-time"`
	// The IANA timezone used to bucket the series into days.
	Timezone string `json:"timezone" api:"required"`
	// The number of messages in the range.
	Total int64 `json:"total" api:"required"`
	// Message counts keyed by the value of each attribute. A dimension with no
	// messages is an empty object.
	TotalsBy MessageAnalyticsBreakdown `json:"totals_by" api:"required"`
	// The number of distinct recipients of those messages.
	UniqueRecipients int64 `json:"unique_recipients" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		EndingAt         respjson.Field
		Series           respjson.Field
		StartingAt       respjson.Field
		Timezone         respjson.Field
		Total            respjson.Field
		TotalsBy         respjson.Field
		UniqueRecipients respjson.Field
		ExtraFields      map[string]respjson.Field
		raw              string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r AnalyticsMessagesResponse) RawJSON() string { return r.JSON.raw }
func (r *AnalyticsMessagesResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Message counts for one day.
type AnalyticsMessagesResponseSeries struct {
	// The number of messages that day.
	Count int64 `json:"count" api:"required"`
	// The day, in the response's timezone.
	Date time.Time `json:"date" api:"required" format:"date"`
	// Message counts keyed by the value of each attribute. A dimension with no
	// messages is an empty object.
	GroupedBy MessageAnalyticsBreakdown `json:"grouped_by" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Count       respjson.Field
		Date        respjson.Field
		GroupedBy   respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r AnalyticsMessagesResponseSeries) RawJSON() string { return r.JSON.raw }
func (r *AnalyticsMessagesResponseSeries) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type AnalyticsMessagesParams struct {
	// The slug of a branch to use. When `environment` is omitted, the branch is
	// resolved from Development after the account default is injected. When
	// `environment` is supplied, it must be `"development"`.
	Branch param.Opt[string] `query:"branch,omitzero" json:"-"`
	// The end of the range, as an RFC 3339 timestamp. Defaults to now.
	EndingAt param.Opt[time.Time] `query:"ending_at,omitzero" format:"date-time" json:"-"`
	// The environment slug. When omitted, the account's default environment is used.
	Environment param.Opt[string] `query:"environment,omitzero" json:"-"`
	// The start of the range, as an RFC 3339 timestamp. Defaults to 14 days before
	// `ending_at`.
	StartingAt param.Opt[time.Time] `query:"starting_at,omitzero" format:"date-time" json:"-"`
	// The IANA timezone used to bucket counts into days. Defaults to UTC.
	Timezone param.Opt[string] `query:"timezone,omitzero" json:"-"`
	// Only count messages from these broadcasts, by broadcast key. Can't be combined
	// with `workflow`. Accepts one value or an array of up to 50.
	Broadcast AnalyticsMessagesParamsBroadcastUnion `query:"broadcast,omitzero" json:"-"`
	// Only count messages sent through these channels, by channel key. Archived
	// channels with the key are included. Accepts one value or an array of up to 50.
	Channel AnalyticsMessagesParamsChannelUnion `query:"channel,omitzero" json:"-"`
	// Only count messages sent through these channel types. Accepts one value or an
	// array of up to 50.
	ChannelType AnalyticsMessagesParamsChannelTypeUnion `query:"channel_type,omitzero" json:"-"`
	// Only count messages with these delivery statuses. With this filter, counts are
	// of delivery status events on the day each happened, and the engagement status
	// breakdown is empty. Accepts one value or an array of up to 50.
	DeliveryStatus AnalyticsMessagesParamsDeliveryStatusUnion `query:"delivery_status,omitzero" json:"-"`
	// Only count messages from these guides, by guide key. Accepts one value or an
	// array of up to 50.
	Guide AnalyticsMessagesParamsGuideUnion `query:"guide,omitzero" json:"-"`
	// Only count messages sent within these tenants, by tenant id. Accepts one value
	// or an array of up to 50.
	Tenant AnalyticsMessagesParamsTenantUnion `query:"tenant,omitzero" json:"-"`
	// Only count messages from these workflows, by workflow key. Can't be combined
	// with `broadcast`. Accepts one value or an array of up to 50.
	Workflow AnalyticsMessagesParamsWorkflowUnion `query:"workflow,omitzero" json:"-"`
	paramObj
}

// URLQuery serializes [AnalyticsMessagesParams]'s query parameters as
// `url.Values`.
func (r AnalyticsMessagesParams) URLQuery() (v url.Values, err error) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatBrackets,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}

// Only one field can be non-zero.
//
// Use [param.IsOmitted] to confirm if a field is set.
type AnalyticsMessagesParamsBroadcastUnion struct {
	OfString      param.Opt[string] `query:",omitzero,inline"`
	OfStringArray []string          `query:",omitzero,inline"`
	paramUnion
}

func (u *AnalyticsMessagesParamsBroadcastUnion) asAny() any {
	if !param.IsOmitted(u.OfString) {
		return &u.OfString.Value
	} else if !param.IsOmitted(u.OfStringArray) {
		return &u.OfStringArray
	}
	return nil
}

// Only one field can be non-zero.
//
// Use [param.IsOmitted] to confirm if a field is set.
type AnalyticsMessagesParamsChannelUnion struct {
	OfString      param.Opt[string] `query:",omitzero,inline"`
	OfStringArray []string          `query:",omitzero,inline"`
	paramUnion
}

func (u *AnalyticsMessagesParamsChannelUnion) asAny() any {
	if !param.IsOmitted(u.OfString) {
		return &u.OfString.Value
	} else if !param.IsOmitted(u.OfStringArray) {
		return &u.OfStringArray
	}
	return nil
}

// Only one field can be non-zero.
//
// Use [param.IsOmitted] to confirm if a field is set.
type AnalyticsMessagesParamsChannelTypeUnion struct {
	// Check if union is this variant with
	// !param.IsOmitted(union.OfAnalyticsMessagessChannelTypeString)
	OfAnalyticsMessagessChannelTypeString         param.Opt[string] `query:",omitzero,inline"`
	OfAnalyticsMessagessChannelTypeArrayItemArray []string          `query:",omitzero,inline"`
	paramUnion
}

func (u *AnalyticsMessagesParamsChannelTypeUnion) asAny() any {
	if !param.IsOmitted(u.OfAnalyticsMessagessChannelTypeString) {
		return &u.OfAnalyticsMessagessChannelTypeString
	} else if !param.IsOmitted(u.OfAnalyticsMessagessChannelTypeArrayItemArray) {
		return &u.OfAnalyticsMessagessChannelTypeArrayItemArray
	}
	return nil
}

type AnalyticsMessagesParamsChannelTypeString string

const (
	AnalyticsMessagesParamsChannelTypeStringEmail      AnalyticsMessagesParamsChannelTypeString = "email"
	AnalyticsMessagesParamsChannelTypeStringInAppFeed  AnalyticsMessagesParamsChannelTypeString = "in_app_feed"
	AnalyticsMessagesParamsChannelTypeStringPush       AnalyticsMessagesParamsChannelTypeString = "push"
	AnalyticsMessagesParamsChannelTypeStringSMS        AnalyticsMessagesParamsChannelTypeString = "sms"
	AnalyticsMessagesParamsChannelTypeStringChat       AnalyticsMessagesParamsChannelTypeString = "chat"
	AnalyticsMessagesParamsChannelTypeStringInAppGuide AnalyticsMessagesParamsChannelTypeString = "in_app_guide"
)

// Only one field can be non-zero.
//
// Use [param.IsOmitted] to confirm if a field is set.
type AnalyticsMessagesParamsDeliveryStatusUnion struct {
	// Check if union is this variant with
	// !param.IsOmitted(union.OfAnalyticsMessagessDeliveryStatusString)
	OfAnalyticsMessagessDeliveryStatusString         param.Opt[string] `query:",omitzero,inline"`
	OfAnalyticsMessagessDeliveryStatusArrayItemArray []string          `query:",omitzero,inline"`
	paramUnion
}

func (u *AnalyticsMessagesParamsDeliveryStatusUnion) asAny() any {
	if !param.IsOmitted(u.OfAnalyticsMessagessDeliveryStatusString) {
		return &u.OfAnalyticsMessagessDeliveryStatusString
	} else if !param.IsOmitted(u.OfAnalyticsMessagessDeliveryStatusArrayItemArray) {
		return &u.OfAnalyticsMessagessDeliveryStatusArrayItemArray
	}
	return nil
}

type AnalyticsMessagesParamsDeliveryStatusString string

const (
	AnalyticsMessagesParamsDeliveryStatusStringSent              AnalyticsMessagesParamsDeliveryStatusString = "sent"
	AnalyticsMessagesParamsDeliveryStatusStringDelivered         AnalyticsMessagesParamsDeliveryStatusString = "delivered"
	AnalyticsMessagesParamsDeliveryStatusStringDeliveryAttempted AnalyticsMessagesParamsDeliveryStatusString = "delivery_attempted"
	AnalyticsMessagesParamsDeliveryStatusStringUndelivered       AnalyticsMessagesParamsDeliveryStatusString = "undelivered"
	AnalyticsMessagesParamsDeliveryStatusStringNotSent           AnalyticsMessagesParamsDeliveryStatusString = "not_sent"
	AnalyticsMessagesParamsDeliveryStatusStringBounced           AnalyticsMessagesParamsDeliveryStatusString = "bounced"
)

// Only one field can be non-zero.
//
// Use [param.IsOmitted] to confirm if a field is set.
type AnalyticsMessagesParamsGuideUnion struct {
	OfString      param.Opt[string] `query:",omitzero,inline"`
	OfStringArray []string          `query:",omitzero,inline"`
	paramUnion
}

func (u *AnalyticsMessagesParamsGuideUnion) asAny() any {
	if !param.IsOmitted(u.OfString) {
		return &u.OfString.Value
	} else if !param.IsOmitted(u.OfStringArray) {
		return &u.OfStringArray
	}
	return nil
}

// Only one field can be non-zero.
//
// Use [param.IsOmitted] to confirm if a field is set.
type AnalyticsMessagesParamsTenantUnion struct {
	OfString      param.Opt[string] `query:",omitzero,inline"`
	OfStringArray []string          `query:",omitzero,inline"`
	paramUnion
}

func (u *AnalyticsMessagesParamsTenantUnion) asAny() any {
	if !param.IsOmitted(u.OfString) {
		return &u.OfString.Value
	} else if !param.IsOmitted(u.OfStringArray) {
		return &u.OfStringArray
	}
	return nil
}

// Only one field can be non-zero.
//
// Use [param.IsOmitted] to confirm if a field is set.
type AnalyticsMessagesParamsWorkflowUnion struct {
	OfString      param.Opt[string] `query:",omitzero,inline"`
	OfStringArray []string          `query:",omitzero,inline"`
	paramUnion
}

func (u *AnalyticsMessagesParamsWorkflowUnion) asAny() any {
	if !param.IsOmitted(u.OfString) {
		return &u.OfString.Value
	} else if !param.IsOmitted(u.OfStringArray) {
		return &u.OfStringArray
	}
	return nil
}
