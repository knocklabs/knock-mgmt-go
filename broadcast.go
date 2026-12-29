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
	"github.com/knocklabs/knock-mgmt-go/internal/paramutil"
	"github.com/knocklabs/knock-mgmt-go/internal/requestconfig"
	"github.com/knocklabs/knock-mgmt-go/option"
	"github.com/knocklabs/knock-mgmt-go/packages/pagination"
	"github.com/knocklabs/knock-mgmt-go/packages/param"
	"github.com/knocklabs/knock-mgmt-go/packages/respjson"
)

// BroadcastService contains methods and other services that help with interacting
// with the knock mgmt API.
//
// Note, unlike clients, this service does not read variables from the environment
// automatically. You should not instantiate this service directly, and instead use
// the [NewBroadcastService] method instead.
type BroadcastService struct {
	Options []option.RequestOption
}

// NewBroadcastService generates a new service that applies the given options to
// each request. These options are applied after the parent client's options (if
// there is one), and before any request-specific options.
func NewBroadcastService(opts ...option.RequestOption) (r BroadcastService) {
	r = BroadcastService{}
	r.Options = opts
	return
}

// Get a broadcast by its key in a given environment.
func (r *BroadcastService) Get(ctx context.Context, broadcastKey string, query BroadcastGetParams, opts ...option.RequestOption) (res *Broadcast, err error) {
	opts = slices.Concat(r.Options, opts)
	if broadcastKey == "" {
		err = errors.New("missing required broadcast_key parameter")
		return nil, err
	}
	path := fmt.Sprintf("v1/broadcasts/%s", broadcastKey)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, query, &res, opts...)
	return res, err
}

// Returns a paginated list of broadcasts available in a given environment. The
// broadcasts are returned ordered by creation time (newest first).
func (r *BroadcastService) List(ctx context.Context, query BroadcastListParams, opts ...option.RequestOption) (res *pagination.EntriesCursor[Broadcast], err error) {
	var raw *http.Response
	opts = slices.Concat(r.Options, opts)
	opts = append([]option.RequestOption{option.WithResponseInto(&raw)}, opts...)
	path := "v1/broadcasts"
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

// Returns a paginated list of broadcasts available in a given environment. The
// broadcasts are returned ordered by creation time (newest first).
func (r *BroadcastService) ListAutoPaging(ctx context.Context, query BroadcastListParams, opts ...option.RequestOption) *pagination.EntriesCursorAutoPager[Broadcast] {
	return pagination.NewEntriesCursorAutoPager(r.List(ctx, query, opts...))
}

// Archives a broadcast in a given environment. A broadcast lives in one
// environment, so no other environment is changed.
//
// Archiving renames the broadcast's key, so a new broadcast can use the key. It
// also cancels a scheduled send, returning the broadcast to draft, and detaches
// its goal. A sent broadcast can be archived too. Restore it with the unarchive
// endpoint, using its original key.
//
// Returns a 404 when no live broadcast has the key, including when it's already
// archived.
func (r *BroadcastService) Delete(ctx context.Context, broadcastKey string, body BroadcastDeleteParams, opts ...option.RequestOption) (res *BroadcastDeleteResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	if broadcastKey == "" {
		err = errors.New("missing required broadcast_key parameter")
		return nil, err
	}
	path := fmt.Sprintf("v1/broadcasts/%s", broadcastKey)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodDelete, path, body, &res, opts...)
	return res, err
}

// Returns recipient, run, message and engagement counts for one sent broadcast in
// an environment, over all of the broadcast's messages since it was sent.
//
// Message and engagement counts are the number of the broadcast's messages that
// reached each status. A message read twice counts once.
func (r *BroadcastService) Analytics(ctx context.Context, broadcastKey string, query BroadcastAnalyticsParams, opts ...option.RequestOption) (res *BroadcastAnalyticsResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	if broadcastKey == "" {
		err = errors.New("missing required broadcast_key parameter")
		return nil, err
	}
	path := fmt.Sprintf("v1/broadcasts/%s/analytics", broadcastKey)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, query, &res, opts...)
	return res, err
}

// Cancels sending a scheduled broadcast. The broadcast will return to draft
// status.
func (r *BroadcastService) Cancel(ctx context.Context, broadcastKey string, body BroadcastCancelParams, opts ...option.RequestOption) (res *BroadcastCancelResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	if broadcastKey == "" {
		err = errors.New("missing required broadcast_key parameter")
		return nil, err
	}
	path := fmt.Sprintf("v1/broadcasts/%s/cancel", broadcastKey)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPut, path, body, &res, opts...)
	return res, err
}

// Runs the current version of a broadcast for the provided recipient without
// publishing the broadcast.
func (r *BroadcastService) Run(ctx context.Context, broadcastKey string, params BroadcastRunParams, opts ...option.RequestOption) (res *BroadcastRunResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	if broadcastKey == "" {
		err = errors.New("missing required broadcast_key parameter")
		return nil, err
	}
	path := fmt.Sprintf("v1/broadcasts/%s/run", broadcastKey)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPut, path, params, &res, opts...)
	return res, err
}

// Sends a broadcast immediately or schedules it to send at a future time.
func (r *BroadcastService) Send(ctx context.Context, broadcastKey string, params BroadcastSendParams, opts ...option.RequestOption) (res *BroadcastSendResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	if broadcastKey == "" {
		err = errors.New("missing required broadcast_key parameter")
		return nil, err
	}
	path := fmt.Sprintf("v1/broadcasts/%s/send", broadcastKey)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPut, path, params, &res, opts...)
	return res, err
}

// Restores an archived broadcast in a given environment by its original key. When
// the key was archived more than once, the most recent archive is restored.
//
// A broadcast that was scheduled when it was archived comes back as a draft, and a
// sent broadcast stays sent.
//
// Returns a 404 when the key isn't archived in the environment, including when an
// earlier or concurrent request already restored it. Returns a 422 with the code
// `key_in_use` when a live broadcast uses the key.
func (r *BroadcastService) Unarchive(ctx context.Context, broadcastKey string, body BroadcastUnarchiveParams, opts ...option.RequestOption) (res *BroadcastUnarchiveResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	if broadcastKey == "" {
		err = errors.New("missing required broadcast_key parameter")
		return nil, err
	}
	path := fmt.Sprintf("v1/broadcasts/%s/unarchive", broadcastKey)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPut, path, body, &res, opts...)
	return res, err
}

// Updates a broadcast of a given key, or creates a new one if it does not yet
// exist.
func (r *BroadcastService) Upsert(ctx context.Context, broadcastKey string, params BroadcastUpsertParams, opts ...option.RequestOption) (res *BroadcastUpsertResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	if broadcastKey == "" {
		err = errors.New("missing required broadcast_key parameter")
		return nil, err
	}
	path := fmt.Sprintf("v1/broadcasts/%s", broadcastKey)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPut, path, params, &res, opts...)
	return res, err
}

// Validates a broadcast payload without persisting it.
func (r *BroadcastService) Validate(ctx context.Context, broadcastKey string, params BroadcastValidateParams, opts ...option.RequestOption) (res *BroadcastValidateResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	if broadcastKey == "" {
		err = errors.New("missing required broadcast_key parameter")
		return nil, err
	}
	path := fmt.Sprintf("v1/broadcasts/%s/validate", broadcastKey)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPut, path, params, &res, opts...)
	return res, err
}

// The number of message status events of each kind.
type AnalyticsMessageCounts struct {
	// Messages that bounced.
	Bounced int64 `json:"bounced" api:"required"`
	// Messages created.
	Created int64 `json:"created" api:"required"`
	// Messages the provider reported as delivered.
	Delivered int64 `json:"delivered" api:"required"`
	// Messages that weren't sent because the channel is in sandbox mode.
	NotSent int64 `json:"not_sent" api:"required"`
	// Messages sent to the provider.
	Sent int64 `json:"sent" api:"required"`
	// Messages the provider reported as undelivered.
	Undelivered int64 `json:"undelivered" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Bounced     respjson.Field
		Created     respjson.Field
		Delivered   respjson.Field
		NotSent     respjson.Field
		Sent        respjson.Field
		Undelivered respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r AnalyticsMessageCounts) RawJSON() string { return r.JSON.raw }
func (r *AnalyticsMessageCounts) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Engagement with messages.
type AnalyticsMessageEngagement struct {
	// The number of messages that reached each engagement status at least once. A
	// message read twice counts once.
	Messages AnalyticsMessageEngagementMessages `json:"messages" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Messages    respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r AnalyticsMessageEngagement) RawJSON() string { return r.JSON.raw }
func (r *AnalyticsMessageEngagement) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The number of messages that reached each engagement status at least once. A
// message read twice counts once.
type AnalyticsMessageEngagementMessages struct {
	// Messages archived.
	Archived int64 `json:"archived" api:"required"`
	// Messages interacted with.
	Interacted int64 `json:"interacted" api:"required"`
	// Messages with a tracked link that was clicked.
	LinkClicked int64 `json:"link_clicked" api:"required"`
	// Messages read.
	Read int64 `json:"read" api:"required"`
	// Messages seen.
	Seen int64 `json:"seen" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Archived    respjson.Field
		Interacted  respjson.Field
		LinkClicked respjson.Field
		Read        respjson.Field
		Seen        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r AnalyticsMessageEngagementMessages) RawJSON() string { return r.JSON.raw }
func (r *AnalyticsMessageEngagementMessages) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// A broadcast object.
type Broadcast struct {
	// The timestamp of when the broadcast was created. (read-only).
	CreatedAt time.Time `json:"created_at" api:"required" format:"date-time"`
	// The slug of the environment in which the broadcast exists. (read-only).
	Environment string `json:"environment" api:"required"`
	// The unique key string for the broadcast object. Must be at minimum 3 characters
	// and at maximum 255 characters in length. Must be in the format of ^[a-z0-9_-]+$.
	Key string `json:"key" api:"required"`
	// A name for the broadcast. Must be at maximum 255 characters in length.
	Name string `json:"name" api:"required"`
	// The SHA hash of the workflow data. (read-only).
	Sha string `json:"sha" api:"required"`
	// The current status of the broadcast. One of: `draft`, `scheduled`, `sent`.
	//
	// Any of "draft", "scheduled", "sent".
	Status BroadcastStatus `json:"status" api:"required"`
	// A list of broadcast step objects in the broadcast. Broadcasts support channel,
	// delay, branch, random cohort, update data, update object, update tenant, update
	// user, and wait for event steps.
	Steps []BroadcastStepUnion `json:"steps" api:"required"`
	// The timestamp of when the broadcast was last updated. (read-only).
	UpdatedAt time.Time `json:"updated_at" api:"required" format:"date-time"`
	// Whether the broadcast and its steps are in a valid state. (read-only).
	Valid bool `json:"valid" api:"required"`
	// The timestamp of when the broadcast was archived.
	ArchivedAt time.Time `json:"archived_at" api:"nullable" format:"date-time"`
	// A list of categories that the broadcast belongs to.
	Categories []string `json:"categories"`
	// An arbitrary string attached to a broadcast object. Useful for adding notes
	// about the broadcast for internal purposes. Maximum of 280 characters allowed.
	Description string `json:"description"`
	// The timestamp of when the broadcast is scheduled to be sent.
	ScheduledAt time.Time `json:"scheduled_at" api:"nullable" format:"date-time"`
	// The timestamp of when the broadcast was sent. (read-only).
	SentAt time.Time `json:"sent_at" api:"nullable" format:"date-time"`
	// A map of broadcast settings.
	Settings BroadcastSettings `json:"settings"`
	// A list of resource tags attached to the broadcast. Tags must exist in the
	// project's tag catalog.
	Tags []string `json:"tags"`
	// The key of the audience to target for this broadcast.
	TargetAudienceKey string `json:"target_audience_key"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		CreatedAt         respjson.Field
		Environment       respjson.Field
		Key               respjson.Field
		Name              respjson.Field
		Sha               respjson.Field
		Status            respjson.Field
		Steps             respjson.Field
		UpdatedAt         respjson.Field
		Valid             respjson.Field
		ArchivedAt        respjson.Field
		Categories        respjson.Field
		Description       respjson.Field
		ScheduledAt       respjson.Field
		SentAt            respjson.Field
		Settings          respjson.Field
		Tags              respjson.Field
		TargetAudienceKey respjson.Field
		ExtraFields       map[string]respjson.Field
		raw               string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r Broadcast) RawJSON() string { return r.JSON.raw }
func (r *Broadcast) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The current status of the broadcast. One of: `draft`, `scheduled`, `sent`.
type BroadcastStatus string

const (
	BroadcastStatusDraft     BroadcastStatus = "draft"
	BroadcastStatusScheduled BroadcastStatus = "scheduled"
	BroadcastStatusSent      BroadcastStatus = "sent"
)

// BroadcastStepUnion contains all possible properties and values from
// [WorkflowWebhookStep], [WorkflowInAppFeedStep], [WorkflowInAppGuideStep],
// [WorkflowChatStep], [WorkflowSMSStep], [WorkflowPushStep], [WorkflowEmailStep],
// [WorkflowBranchStep], [WorkflowDelayStep], [WorkflowRandomCohortStep],
// [WorkflowUpdateDataStep], [WorkflowUpdateObjectStep],
// [WorkflowUpdateTenantStep], [WorkflowUpdateUserStep],
// [WorkflowWaitForEventStep].
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
type BroadcastStepUnion struct {
	Ref string `json:"ref"`
	// This field is a union of [WebhookTemplate], [InAppFeedTemplate], [ChatTemplate],
	// [SMSTemplate], [PushTemplate], [EmailTemplate]
	Template        BroadcastStepUnionTemplate `json:"template"`
	Type            string                     `json:"type"`
	ChannelGroupKey string                     `json:"channel_group_key"`
	ChannelKey      string                     `json:"channel_key"`
	ChannelType     string                     `json:"channel_type"`
	// This field is from variant [WorkflowWebhookStep].
	Conditions ConditionGroupUnion `json:"conditions"`
	// This field is from variant [WorkflowWebhookStep].
	DataInputValuesStr string       `json:"data_input_values_str"`
	Description        string       `json:"description"`
	Name               string       `json:"name"`
	SendWindows        []SendWindow `json:"send_windows"`
	// This field is a union of [InAppFeedChannelSettings], [ChatChannelSettings],
	// [SMSChannelSettings], [PushChannelSettings], [EmailChannelSettings]
	ChannelOverrides BroadcastStepUnionChannelOverrides `json:"channel_overrides"`
	// This field is from variant [WorkflowInAppGuideStep].
	GuideKey string `json:"guide_key"`
	// This field is from variant [WorkflowChatStep].
	ReplyToConversationID string `json:"reply_to_conversation_id"`
	// This field is from variant [WorkflowChatStep].
	ReplyToMessageID string `json:"reply_to_message_id"`
	// This field is from variant [WorkflowChatStep].
	ReplyToStepRef string `json:"reply_to_step_ref"`
	// This field is from variant [WorkflowBranchStep].
	Branches []WorkflowBranchStepBranch `json:"branches"`
	// This field is a union of [WorkflowDelayStepSettings],
	// [WorkflowUpdateDataStepSettings], [WorkflowUpdateObjectStepSettings],
	// [WorkflowUpdateTenantStepSettings], [WorkflowUpdateUserStepSettings],
	// [WorkflowWaitForEventStepSettingsUnion]
	Settings BroadcastStepUnionSettings `json:"settings"`
	// This field is from variant [WorkflowRandomCohortStep].
	CohortBranches []WorkflowRandomCohortStepBranch `json:"cohort_branches"`
	// This field is from variant [WorkflowRandomCohortStep].
	CohortKey string `json:"cohort_key"`
	JSON      struct {
		Ref                   respjson.Field
		Template              respjson.Field
		Type                  respjson.Field
		ChannelGroupKey       respjson.Field
		ChannelKey            respjson.Field
		ChannelType           respjson.Field
		Conditions            respjson.Field
		DataInputValuesStr    respjson.Field
		Description           respjson.Field
		Name                  respjson.Field
		SendWindows           respjson.Field
		ChannelOverrides      respjson.Field
		GuideKey              respjson.Field
		ReplyToConversationID respjson.Field
		ReplyToMessageID      respjson.Field
		ReplyToStepRef        respjson.Field
		Branches              respjson.Field
		Settings              respjson.Field
		CohortBranches        respjson.Field
		CohortKey             respjson.Field
		raw                   string
	} `json:"-"`
}

func (u BroadcastStepUnion) AsWorkflowWebhookStep() (v WorkflowWebhookStep) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u BroadcastStepUnion) AsWorkflowInAppFeedStep() (v WorkflowInAppFeedStep) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u BroadcastStepUnion) AsWorkflowInAppGuideStep() (v WorkflowInAppGuideStep) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u BroadcastStepUnion) AsWorkflowChatStep() (v WorkflowChatStep) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u BroadcastStepUnion) AsWorkflowSMSStep() (v WorkflowSMSStep) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u BroadcastStepUnion) AsWorkflowPushStep() (v WorkflowPushStep) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u BroadcastStepUnion) AsWorkflowEmailStep() (v WorkflowEmailStep) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u BroadcastStepUnion) AsWorkflowBranchStep() (v WorkflowBranchStep) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u BroadcastStepUnion) AsWorkflowDelayStep() (v WorkflowDelayStep) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u BroadcastStepUnion) AsWorkflowRandomCohortStep() (v WorkflowRandomCohortStep) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u BroadcastStepUnion) AsWorkflowUpdateDataStep() (v WorkflowUpdateDataStep) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u BroadcastStepUnion) AsWorkflowUpdateObjectStep() (v WorkflowUpdateObjectStep) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u BroadcastStepUnion) AsWorkflowUpdateTenantStep() (v WorkflowUpdateTenantStep) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u BroadcastStepUnion) AsWorkflowUpdateUserStep() (v WorkflowUpdateUserStep) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u BroadcastStepUnion) AsWorkflowWaitForEventStep() (v WorkflowWaitForEventStep) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u BroadcastStepUnion) RawJSON() string { return u.JSON.raw }

func (r *BroadcastStepUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// BroadcastStepUnionTemplate is an implicit subunion of [BroadcastStepUnion].
// BroadcastStepUnionTemplate provides convenient access to the sub-properties of
// the union.
//
// For type safety it is recommended to directly use a variant of the
// [BroadcastStepUnion].
type BroadcastStepUnionTemplate struct {
	// This field is from variant [WebhookTemplate].
	Method WebhookTemplateMethod `json:"method"`
	// This field is from variant [WebhookTemplate].
	URL string `json:"url"`
	// This field is from variant [WebhookTemplate].
	Body string `json:"body"`
	// This field is from variant [WebhookTemplate].
	Headers []WebhookTemplateHeader `json:"headers"`
	// This field is from variant [WebhookTemplate].
	QueryParams  []WebhookTemplateQueryParam `json:"query_params"`
	MarkdownBody string                      `json:"markdown_body"`
	// This field is from variant [InAppFeedTemplate].
	ActionButtons []InAppFeedTemplateActionButton `json:"action_buttons"`
	// This field is from variant [InAppFeedTemplate].
	ActionURL string `json:"action_url"`
	// This field is from variant [ChatTemplate].
	JsonBody string `json:"json_body"`
	// This field is a union of [ChatTemplateSettings], [SMSTemplateSettings],
	// [PushTemplateSettings], [EmailTemplateSettings]
	Settings BroadcastStepUnionTemplateSettings `json:"settings"`
	// This field is from variant [ChatTemplate].
	Summary  string `json:"summary"`
	TextBody string `json:"text_body"`
	// This field is from variant [PushTemplate].
	Title string `json:"title"`
	// This field is from variant [EmailTemplate].
	Subject string `json:"subject"`
	// This field is from variant [EmailTemplate].
	HTMLBody string `json:"html_body"`
	// This field is from variant [EmailTemplate].
	IsMjml bool `json:"is_mjml"`
	// This field is from variant [EmailTemplate].
	PreviewText string `json:"preview_text"`
	// This field is from variant [EmailTemplate].
	VisualBlocks []EmailTemplateVisualBlockUnion `json:"visual_blocks"`
	JSON         struct {
		Method        respjson.Field
		URL           respjson.Field
		Body          respjson.Field
		Headers       respjson.Field
		QueryParams   respjson.Field
		MarkdownBody  respjson.Field
		ActionButtons respjson.Field
		ActionURL     respjson.Field
		JsonBody      respjson.Field
		Settings      respjson.Field
		Summary       respjson.Field
		TextBody      respjson.Field
		Title         respjson.Field
		Subject       respjson.Field
		HTMLBody      respjson.Field
		IsMjml        respjson.Field
		PreviewText   respjson.Field
		VisualBlocks  respjson.Field
		raw           string
	} `json:"-"`
}

func (r *BroadcastStepUnionTemplate) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// BroadcastStepUnionTemplateSettings is an implicit subunion of
// [BroadcastStepUnion]. BroadcastStepUnionTemplateSettings provides convenient
// access to the sub-properties of the union.
//
// For type safety it is recommended to directly use a variant of the
// [BroadcastStepUnion].
type BroadcastStepUnionTemplateSettings struct {
	// This field is from variant [ChatTemplateSettings].
	RecipientConnection string `json:"recipient_connection"`
	PayloadOverrides    string `json:"payload_overrides"`
	// This field is from variant [SMSTemplateSettings].
	ToNumber string `json:"to_number"`
	// This field is from variant [PushTemplateSettings].
	DeliveryType string `json:"delivery_type"`
	// This field is from variant [EmailTemplateSettings].
	AttachmentKey string `json:"attachment_key"`
	// This field is from variant [EmailTemplateSettings].
	LayoutKey string `json:"layout_key"`
	// This field is from variant [EmailTemplateSettings].
	PreContent string `json:"pre_content"`
	JSON       struct {
		RecipientConnection respjson.Field
		PayloadOverrides    respjson.Field
		ToNumber            respjson.Field
		DeliveryType        respjson.Field
		AttachmentKey       respjson.Field
		LayoutKey           respjson.Field
		PreContent          respjson.Field
		raw                 string
	} `json:"-"`
}

func (r *BroadcastStepUnionTemplateSettings) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// BroadcastStepUnionChannelOverrides is an implicit subunion of
// [BroadcastStepUnion]. BroadcastStepUnionChannelOverrides provides convenient
// access to the sub-properties of the union.
//
// For type safety it is recommended to directly use a variant of the
// [BroadcastStepUnion].
type BroadcastStepUnionChannelOverrides struct {
	LinkTracking bool `json:"link_tracking"`
	// This field is from variant [ChatChannelSettings].
	EmailBasedUserIDResolution bool `json:"email_based_user_id_resolution"`
	// This field is from variant [ChatChannelSettings].
	LinkTrackingUsesShortLinks bool   `json:"link_tracking_uses_short_links"`
	JsonOverrides              string `json:"json_overrides"`
	// This field is from variant [PushChannelSettings].
	TokenDeregistration bool `json:"token_deregistration"`
	// This field is from variant [EmailChannelSettings].
	BccAddress string `json:"bcc_address"`
	// This field is from variant [EmailChannelSettings].
	CcAddress string `json:"cc_address"`
	// This field is from variant [EmailChannelSettings].
	CssInliningEnabled bool `json:"css_inlining_enabled"`
	// This field is from variant [EmailChannelSettings].
	FromAddress string `json:"from_address"`
	// This field is from variant [EmailChannelSettings].
	FromName string `json:"from_name"`
	// This field is from variant [EmailChannelSettings].
	OpenTracking bool `json:"open_tracking"`
	// This field is from variant [EmailChannelSettings].
	ReplyToAddress string `json:"reply_to_address"`
	// This field is from variant [EmailChannelSettings].
	ToAddress string `json:"to_address"`
	JSON      struct {
		LinkTracking               respjson.Field
		EmailBasedUserIDResolution respjson.Field
		LinkTrackingUsesShortLinks respjson.Field
		JsonOverrides              respjson.Field
		TokenDeregistration        respjson.Field
		BccAddress                 respjson.Field
		CcAddress                  respjson.Field
		CssInliningEnabled         respjson.Field
		FromAddress                respjson.Field
		FromName                   respjson.Field
		OpenTracking               respjson.Field
		ReplyToAddress             respjson.Field
		ToAddress                  respjson.Field
		raw                        string
	} `json:"-"`
}

func (r *BroadcastStepUnionChannelOverrides) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// BroadcastStepUnionSettings is an implicit subunion of [BroadcastStepUnion].
// BroadcastStepUnionSettings provides convenient access to the sub-properties of
// the union.
//
// For type safety it is recommended to directly use a variant of the
// [BroadcastStepUnion].
type BroadcastStepUnionSettings struct {
	// This field is from variant [WorkflowDelayStepSettings].
	DelayFor Duration `json:"delay_for"`
	// This field is from variant [WorkflowDelayStepSettings].
	DelayUntilFieldPath string `json:"delay_until_field_path"`
	// This field is from variant [WorkflowDelayStepSettings].
	DelayUntilTimeWindows []WorkflowDelayStepSettingsDelayUntilTimeWindow `json:"delay_until_time_windows"`
	// This field is from variant [WorkflowDelayStepSettings].
	WorkflowVersionMode string `json:"workflow_version_mode"`
	// This field is from variant [WorkflowUpdateDataStepSettings].
	Data             string `json:"data"`
	RecipientGid     string `json:"recipient_gid"`
	UpdateProperties string `json:"update_properties"`
	RecipientMode    string `json:"recipient_mode"`
	// This field is a union of [WorkflowWaitForEventIntegrationSourceEvent],
	// [WorkflowWaitForEventStepSettingsObject2Event],
	// [WorkflowWaitForEventStepSettingsObject3Event],
	// [WorkflowWaitForEventAudienceEvent],
	// [WorkflowWaitForEventStepSettingsObject5Event]
	Event BroadcastStepUnionSettingsEvent `json:"event"`
	// This field is from variant [WorkflowWaitForEventStepSettingsUnion].
	ExpiresAfter Duration `json:"expires_after"`
	// This field is a union of
	// [[]WorkflowWaitForEventStepSettingsObjectMatchCondition],
	// [[]WorkflowWaitForEventStepSettingsObject2MatchCondition],
	// [[]WorkflowWaitForEventStepSettingsObject3MatchCondition],
	// [[]WorkflowWaitForEventStepSettingsObject4MatchCondition],
	// [[]WorkflowWaitForEventStepSettingsObject5MatchCondition]
	MatchConditions BroadcastStepUnionSettingsMatchConditions `json:"match_conditions"`
	OnMatch         string                                    `json:"on_match"`
	OnTimeout       string                                    `json:"on_timeout"`
	JSON            struct {
		DelayFor              respjson.Field
		DelayUntilFieldPath   respjson.Field
		DelayUntilTimeWindows respjson.Field
		WorkflowVersionMode   respjson.Field
		Data                  respjson.Field
		RecipientGid          respjson.Field
		UpdateProperties      respjson.Field
		RecipientMode         respjson.Field
		Event                 respjson.Field
		ExpiresAfter          respjson.Field
		MatchConditions       respjson.Field
		OnMatch               respjson.Field
		OnTimeout             respjson.Field
		raw                   string
	} `json:"-"`
}

func (r *BroadcastStepUnionSettings) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// BroadcastStepUnionSettingsEvent is an implicit subunion of [BroadcastStepUnion].
// BroadcastStepUnionSettingsEvent provides convenient access to the sub-properties
// of the union.
//
// For type safety it is recommended to directly use a variant of the
// [BroadcastStepUnion].
type BroadcastStepUnionSettingsEvent struct {
	EventKey  string `json:"event_key"`
	EventType string `json:"event_type"`
	// This field is from variant [WorkflowWaitForEventIntegrationSourceEvent].
	IntegrationSourceKey string `json:"integration_source_key"`
	// This field is from variant [WorkflowWaitForEventIntegrationSourceEvent].
	RecipientPath string `json:"recipient_path"`
	SourceKey     string `json:"source_key"`
	// This field is from variant [WorkflowWaitForEventStepSettingsObject2Event].
	SourceType string `json:"source_type"`
	// This field is from variant [WorkflowWaitForEventAudienceEvent].
	AudienceKey string `json:"audience_key"`
	JSON        struct {
		EventKey             respjson.Field
		EventType            respjson.Field
		IntegrationSourceKey respjson.Field
		RecipientPath        respjson.Field
		SourceKey            respjson.Field
		SourceType           respjson.Field
		AudienceKey          respjson.Field
		raw                  string
	} `json:"-"`
}

func (r *BroadcastStepUnionSettingsEvent) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// BroadcastStepUnionSettingsMatchConditions is an implicit subunion of
// [BroadcastStepUnion]. BroadcastStepUnionSettingsMatchConditions provides
// convenient access to the sub-properties of the union.
//
// For type safety it is recommended to directly use a variant of the
// [BroadcastStepUnion].
//
// If the underlying value is not a json object, one of the following properties
// will be valid: OfWorkflowWaitForEventStepSettingsObjectMatchConditions
// OfWorkflowWaitForEventStepSettingsObject2MatchConditions
// OfWorkflowWaitForEventStepSettingsObject3MatchConditions
// OfWorkflowWaitForEventStepSettingsObject4MatchConditions
// OfWorkflowWaitForEventStepSettingsObject5MatchConditions]
type BroadcastStepUnionSettingsMatchConditions struct {
	// This field will be present if the value is a
	// [[]WorkflowWaitForEventStepSettingsObjectMatchCondition] instead of an object.
	OfWorkflowWaitForEventStepSettingsObjectMatchConditions []WorkflowWaitForEventStepSettingsObjectMatchCondition `json:",inline"`
	// This field will be present if the value is a
	// [[]WorkflowWaitForEventStepSettingsObject2MatchCondition] instead of an object.
	OfWorkflowWaitForEventStepSettingsObject2MatchConditions []WorkflowWaitForEventStepSettingsObject2MatchCondition `json:",inline"`
	// This field will be present if the value is a
	// [[]WorkflowWaitForEventStepSettingsObject3MatchCondition] instead of an object.
	OfWorkflowWaitForEventStepSettingsObject3MatchConditions []WorkflowWaitForEventStepSettingsObject3MatchCondition `json:",inline"`
	// This field will be present if the value is a
	// [[]WorkflowWaitForEventStepSettingsObject4MatchCondition] instead of an object.
	OfWorkflowWaitForEventStepSettingsObject4MatchConditions []WorkflowWaitForEventStepSettingsObject4MatchCondition `json:",inline"`
	// This field will be present if the value is a
	// [[]WorkflowWaitForEventStepSettingsObject5MatchCondition] instead of an object.
	OfWorkflowWaitForEventStepSettingsObject5MatchConditions []WorkflowWaitForEventStepSettingsObject5MatchCondition `json:",inline"`
	JSON                                                     struct {
		OfWorkflowWaitForEventStepSettingsObjectMatchConditions  respjson.Field
		OfWorkflowWaitForEventStepSettingsObject2MatchConditions respjson.Field
		OfWorkflowWaitForEventStepSettingsObject3MatchConditions respjson.Field
		OfWorkflowWaitForEventStepSettingsObject4MatchConditions respjson.Field
		OfWorkflowWaitForEventStepSettingsObject5MatchConditions respjson.Field
		raw                                                      string
	} `json:"-"`
}

func (r *BroadcastStepUnionSettingsMatchConditions) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// A map of broadcast settings.
type BroadcastSettings struct {
	// Whether the broadcast is commercial. Defaults to true.
	IsCommercial bool `json:"is_commercial"`
	// Whether to ignore recipient preferences for a given type of notification. If
	// true, will send for every channel in the workflow even if the recipient has
	// opted out of a certain kind. Defaults to false.
	OverridePreferences bool `json:"override_preferences"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		IsCommercial        respjson.Field
		OverridePreferences respjson.Field
		ExtraFields         map[string]respjson.Field
		raw                 string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r BroadcastSettings) RawJSON() string { return r.JSON.raw }
func (r *BroadcastSettings) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// A broadcast request for upserting a broadcast.
//
// The properties Name, Steps are required.
type BroadcastRequestParam struct {
	// A name for the broadcast. Must be at maximum 255 characters in length.
	Name string `json:"name" api:"required"`
	// A list of broadcast step objects in the broadcast. Broadcasts support channel,
	// delay, branch, random cohort, update data, update object, update tenant, update
	// user, and wait for event steps.
	Steps []BroadcastRequestStepUnionParam `json:"steps,omitzero" api:"required"`
	// The timestamp of when the broadcast is scheduled to be sent.
	ScheduledAt param.Opt[time.Time] `json:"scheduled_at,omitzero" format:"date-time"`
	// An arbitrary string attached to a broadcast object. Useful for adding notes
	// about the broadcast for internal purposes. Maximum of 280 characters allowed.
	Description param.Opt[string] `json:"description,omitzero"`
	// The key of the audience to target for this broadcast.
	TargetAudienceKey param.Opt[string] `json:"target_audience_key,omitzero"`
	// A list of categories that the broadcast belongs to.
	Categories []string `json:"categories,omitzero"`
	// A map of broadcast settings.
	Settings BroadcastRequestSettingsParam `json:"settings,omitzero"`
	// A list of resource tags attached to the broadcast. Tags must exist in the
	// project's tag catalog.
	Tags []string `json:"tags,omitzero"`
	paramObj
}

func (r BroadcastRequestParam) MarshalJSON() (data []byte, err error) {
	type shadow BroadcastRequestParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *BroadcastRequestParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Only one field can be non-zero.
//
// Use [param.IsOmitted] to confirm if a field is set.
type BroadcastRequestStepUnionParam struct {
	OfWorkflowWebhookStep      *WorkflowWebhookStepParam      `json:",omitzero,inline"`
	OfWorkflowInAppFeedStep    *WorkflowInAppFeedStepParam    `json:",omitzero,inline"`
	OfWorkflowInAppGuideStep   *WorkflowInAppGuideStepParam   `json:",omitzero,inline"`
	OfWorkflowChatStep         *WorkflowChatStepParam         `json:",omitzero,inline"`
	OfWorkflowSMSStep          *WorkflowSMSStepParam          `json:",omitzero,inline"`
	OfWorkflowPushStep         *WorkflowPushStepParam         `json:",omitzero,inline"`
	OfWorkflowEmailStep        *WorkflowEmailStepParam        `json:",omitzero,inline"`
	OfWorkflowBranchStep       *WorkflowBranchStepParam       `json:",omitzero,inline"`
	OfWorkflowDelayStep        *WorkflowDelayStepParam        `json:",omitzero,inline"`
	OfWorkflowRandomCohortStep *WorkflowRandomCohortStepParam `json:",omitzero,inline"`
	OfWorkflowUpdateDataStep   *WorkflowUpdateDataStepParam   `json:",omitzero,inline"`
	OfWorkflowUpdateObjectStep *WorkflowUpdateObjectStepParam `json:",omitzero,inline"`
	OfWorkflowUpdateTenantStep *WorkflowUpdateTenantStepParam `json:",omitzero,inline"`
	OfWorkflowUpdateUserStep   *WorkflowUpdateUserStepParam   `json:",omitzero,inline"`
	OfWorkflowWaitForEventStep *WorkflowWaitForEventStepParam `json:",omitzero,inline"`
	paramUnion
}

func (u BroadcastRequestStepUnionParam) MarshalJSON() ([]byte, error) {
	return param.MarshalUnion(u, u.OfWorkflowWebhookStep,
		u.OfWorkflowInAppFeedStep,
		u.OfWorkflowInAppGuideStep,
		u.OfWorkflowChatStep,
		u.OfWorkflowSMSStep,
		u.OfWorkflowPushStep,
		u.OfWorkflowEmailStep,
		u.OfWorkflowBranchStep,
		u.OfWorkflowDelayStep,
		u.OfWorkflowRandomCohortStep,
		u.OfWorkflowUpdateDataStep,
		u.OfWorkflowUpdateObjectStep,
		u.OfWorkflowUpdateTenantStep,
		u.OfWorkflowUpdateUserStep,
		u.OfWorkflowWaitForEventStep)
}
func (u *BroadcastRequestStepUnionParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, u)
}

func (u *BroadcastRequestStepUnionParam) asAny() any {
	if !param.IsOmitted(u.OfWorkflowWebhookStep) {
		return u.OfWorkflowWebhookStep
	} else if !param.IsOmitted(u.OfWorkflowInAppFeedStep) {
		return u.OfWorkflowInAppFeedStep
	} else if !param.IsOmitted(u.OfWorkflowInAppGuideStep) {
		return u.OfWorkflowInAppGuideStep
	} else if !param.IsOmitted(u.OfWorkflowChatStep) {
		return u.OfWorkflowChatStep
	} else if !param.IsOmitted(u.OfWorkflowSMSStep) {
		return u.OfWorkflowSMSStep
	} else if !param.IsOmitted(u.OfWorkflowPushStep) {
		return u.OfWorkflowPushStep
	} else if !param.IsOmitted(u.OfWorkflowEmailStep) {
		return u.OfWorkflowEmailStep
	} else if !param.IsOmitted(u.OfWorkflowBranchStep) {
		return u.OfWorkflowBranchStep
	} else if !param.IsOmitted(u.OfWorkflowDelayStep) {
		return u.OfWorkflowDelayStep
	} else if !param.IsOmitted(u.OfWorkflowRandomCohortStep) {
		return u.OfWorkflowRandomCohortStep
	} else if !param.IsOmitted(u.OfWorkflowUpdateDataStep) {
		return u.OfWorkflowUpdateDataStep
	} else if !param.IsOmitted(u.OfWorkflowUpdateObjectStep) {
		return u.OfWorkflowUpdateObjectStep
	} else if !param.IsOmitted(u.OfWorkflowUpdateTenantStep) {
		return u.OfWorkflowUpdateTenantStep
	} else if !param.IsOmitted(u.OfWorkflowUpdateUserStep) {
		return u.OfWorkflowUpdateUserStep
	} else if !param.IsOmitted(u.OfWorkflowWaitForEventStep) {
		return u.OfWorkflowWaitForEventStep
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u BroadcastRequestStepUnionParam) GetDataInputValuesStr() *string {
	if vt := u.OfWorkflowWebhookStep; vt != nil && vt.DataInputValuesStr.Valid() {
		return &vt.DataInputValuesStr.Value
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u BroadcastRequestStepUnionParam) GetGuideKey() *string {
	if vt := u.OfWorkflowInAppGuideStep; vt != nil && vt.GuideKey.Valid() {
		return &vt.GuideKey.Value
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u BroadcastRequestStepUnionParam) GetReplyToConversationID() *string {
	if vt := u.OfWorkflowChatStep; vt != nil && vt.ReplyToConversationID.Valid() {
		return &vt.ReplyToConversationID.Value
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u BroadcastRequestStepUnionParam) GetReplyToMessageID() *string {
	if vt := u.OfWorkflowChatStep; vt != nil && vt.ReplyToMessageID.Valid() {
		return &vt.ReplyToMessageID.Value
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u BroadcastRequestStepUnionParam) GetReplyToStepRef() *string {
	if vt := u.OfWorkflowChatStep; vt != nil && vt.ReplyToStepRef.Valid() {
		return &vt.ReplyToStepRef.Value
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u BroadcastRequestStepUnionParam) GetBranches() []WorkflowBranchStepBranchParam {
	if vt := u.OfWorkflowBranchStep; vt != nil {
		return vt.Branches
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u BroadcastRequestStepUnionParam) GetCohortBranches() []WorkflowRandomCohortStepBranchParam {
	if vt := u.OfWorkflowRandomCohortStep; vt != nil {
		return vt.CohortBranches
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u BroadcastRequestStepUnionParam) GetCohortKey() *string {
	if vt := u.OfWorkflowRandomCohortStep; vt != nil && vt.CohortKey.Valid() {
		return &vt.CohortKey.Value
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u BroadcastRequestStepUnionParam) GetRef() *string {
	if vt := u.OfWorkflowWebhookStep; vt != nil {
		return (*string)(&vt.Ref)
	} else if vt := u.OfWorkflowInAppFeedStep; vt != nil {
		return (*string)(&vt.Ref)
	} else if vt := u.OfWorkflowInAppGuideStep; vt != nil {
		return (*string)(&vt.Ref)
	} else if vt := u.OfWorkflowChatStep; vt != nil {
		return (*string)(&vt.Ref)
	} else if vt := u.OfWorkflowSMSStep; vt != nil {
		return (*string)(&vt.Ref)
	} else if vt := u.OfWorkflowPushStep; vt != nil {
		return (*string)(&vt.Ref)
	} else if vt := u.OfWorkflowEmailStep; vt != nil {
		return (*string)(&vt.Ref)
	} else if vt := u.OfWorkflowBranchStep; vt != nil {
		return (*string)(&vt.Ref)
	} else if vt := u.OfWorkflowDelayStep; vt != nil {
		return (*string)(&vt.Ref)
	} else if vt := u.OfWorkflowRandomCohortStep; vt != nil {
		return (*string)(&vt.Ref)
	} else if vt := u.OfWorkflowUpdateDataStep; vt != nil {
		return (*string)(&vt.Ref)
	} else if vt := u.OfWorkflowUpdateObjectStep; vt != nil {
		return (*string)(&vt.Ref)
	} else if vt := u.OfWorkflowUpdateTenantStep; vt != nil {
		return (*string)(&vt.Ref)
	} else if vt := u.OfWorkflowUpdateUserStep; vt != nil {
		return (*string)(&vt.Ref)
	} else if vt := u.OfWorkflowWaitForEventStep; vt != nil {
		return (*string)(&vt.Ref)
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u BroadcastRequestStepUnionParam) GetType() *string {
	if vt := u.OfWorkflowWebhookStep; vt != nil {
		return (*string)(&vt.Type)
	} else if vt := u.OfWorkflowInAppFeedStep; vt != nil {
		return (*string)(&vt.Type)
	} else if vt := u.OfWorkflowInAppGuideStep; vt != nil {
		return (*string)(&vt.Type)
	} else if vt := u.OfWorkflowChatStep; vt != nil {
		return (*string)(&vt.Type)
	} else if vt := u.OfWorkflowSMSStep; vt != nil {
		return (*string)(&vt.Type)
	} else if vt := u.OfWorkflowPushStep; vt != nil {
		return (*string)(&vt.Type)
	} else if vt := u.OfWorkflowEmailStep; vt != nil {
		return (*string)(&vt.Type)
	} else if vt := u.OfWorkflowBranchStep; vt != nil {
		return (*string)(&vt.Type)
	} else if vt := u.OfWorkflowDelayStep; vt != nil {
		return (*string)(&vt.Type)
	} else if vt := u.OfWorkflowRandomCohortStep; vt != nil {
		return (*string)(&vt.Type)
	} else if vt := u.OfWorkflowUpdateDataStep; vt != nil {
		return (*string)(&vt.Type)
	} else if vt := u.OfWorkflowUpdateObjectStep; vt != nil {
		return (*string)(&vt.Type)
	} else if vt := u.OfWorkflowUpdateTenantStep; vt != nil {
		return (*string)(&vt.Type)
	} else if vt := u.OfWorkflowUpdateUserStep; vt != nil {
		return (*string)(&vt.Type)
	} else if vt := u.OfWorkflowWaitForEventStep; vt != nil {
		return (*string)(&vt.Type)
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u BroadcastRequestStepUnionParam) GetChannelGroupKey() *string {
	if vt := u.OfWorkflowWebhookStep; vt != nil && vt.ChannelGroupKey.Valid() {
		return &vt.ChannelGroupKey.Value
	} else if vt := u.OfWorkflowInAppFeedStep; vt != nil && vt.ChannelGroupKey.Valid() {
		return &vt.ChannelGroupKey.Value
	} else if vt := u.OfWorkflowInAppGuideStep; vt != nil && vt.ChannelGroupKey.Valid() {
		return &vt.ChannelGroupKey.Value
	} else if vt := u.OfWorkflowChatStep; vt != nil && vt.ChannelGroupKey.Valid() {
		return &vt.ChannelGroupKey.Value
	} else if vt := u.OfWorkflowSMSStep; vt != nil && vt.ChannelGroupKey.Valid() {
		return &vt.ChannelGroupKey.Value
	} else if vt := u.OfWorkflowPushStep; vt != nil && vt.ChannelGroupKey.Valid() {
		return &vt.ChannelGroupKey.Value
	} else if vt := u.OfWorkflowEmailStep; vt != nil && vt.ChannelGroupKey.Valid() {
		return &vt.ChannelGroupKey.Value
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u BroadcastRequestStepUnionParam) GetChannelKey() *string {
	if vt := u.OfWorkflowWebhookStep; vt != nil && vt.ChannelKey.Valid() {
		return &vt.ChannelKey.Value
	} else if vt := u.OfWorkflowInAppFeedStep; vt != nil && vt.ChannelKey.Valid() {
		return &vt.ChannelKey.Value
	} else if vt := u.OfWorkflowInAppGuideStep; vt != nil && vt.ChannelKey.Valid() {
		return &vt.ChannelKey.Value
	} else if vt := u.OfWorkflowChatStep; vt != nil && vt.ChannelKey.Valid() {
		return &vt.ChannelKey.Value
	} else if vt := u.OfWorkflowSMSStep; vt != nil && vt.ChannelKey.Valid() {
		return &vt.ChannelKey.Value
	} else if vt := u.OfWorkflowPushStep; vt != nil && vt.ChannelKey.Valid() {
		return &vt.ChannelKey.Value
	} else if vt := u.OfWorkflowEmailStep; vt != nil && vt.ChannelKey.Valid() {
		return &vt.ChannelKey.Value
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u BroadcastRequestStepUnionParam) GetChannelType() *string {
	if vt := u.OfWorkflowWebhookStep; vt != nil {
		return (*string)(&vt.ChannelType)
	} else if vt := u.OfWorkflowInAppFeedStep; vt != nil {
		return (*string)(&vt.ChannelType)
	} else if vt := u.OfWorkflowInAppGuideStep; vt != nil {
		return (*string)(&vt.ChannelType)
	} else if vt := u.OfWorkflowChatStep; vt != nil {
		return (*string)(&vt.ChannelType)
	} else if vt := u.OfWorkflowSMSStep; vt != nil {
		return (*string)(&vt.ChannelType)
	} else if vt := u.OfWorkflowPushStep; vt != nil {
		return (*string)(&vt.ChannelType)
	} else if vt := u.OfWorkflowEmailStep; vt != nil {
		return (*string)(&vt.ChannelType)
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u BroadcastRequestStepUnionParam) GetDescription() *string {
	if vt := u.OfWorkflowWebhookStep; vt != nil && vt.Description.Valid() {
		return &vt.Description.Value
	} else if vt := u.OfWorkflowInAppFeedStep; vt != nil && vt.Description.Valid() {
		return &vt.Description.Value
	} else if vt := u.OfWorkflowInAppGuideStep; vt != nil && vt.Description.Valid() {
		return &vt.Description.Value
	} else if vt := u.OfWorkflowChatStep; vt != nil && vt.Description.Valid() {
		return &vt.Description.Value
	} else if vt := u.OfWorkflowSMSStep; vt != nil && vt.Description.Valid() {
		return &vt.Description.Value
	} else if vt := u.OfWorkflowPushStep; vt != nil && vt.Description.Valid() {
		return &vt.Description.Value
	} else if vt := u.OfWorkflowEmailStep; vt != nil && vt.Description.Valid() {
		return &vt.Description.Value
	} else if vt := u.OfWorkflowBranchStep; vt != nil && vt.Description.Valid() {
		return &vt.Description.Value
	} else if vt := u.OfWorkflowDelayStep; vt != nil && vt.Description.Valid() {
		return &vt.Description.Value
	} else if vt := u.OfWorkflowRandomCohortStep; vt != nil && vt.Description.Valid() {
		return &vt.Description.Value
	} else if vt := u.OfWorkflowUpdateDataStep; vt != nil && vt.Description.Valid() {
		return &vt.Description.Value
	} else if vt := u.OfWorkflowUpdateObjectStep; vt != nil && vt.Description.Valid() {
		return &vt.Description.Value
	} else if vt := u.OfWorkflowUpdateTenantStep; vt != nil && vt.Description.Valid() {
		return &vt.Description.Value
	} else if vt := u.OfWorkflowUpdateUserStep; vt != nil && vt.Description.Valid() {
		return &vt.Description.Value
	} else if vt := u.OfWorkflowWaitForEventStep; vt != nil && vt.Description.Valid() {
		return &vt.Description.Value
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u BroadcastRequestStepUnionParam) GetName() *string {
	if vt := u.OfWorkflowWebhookStep; vt != nil && vt.Name.Valid() {
		return &vt.Name.Value
	} else if vt := u.OfWorkflowInAppFeedStep; vt != nil && vt.Name.Valid() {
		return &vt.Name.Value
	} else if vt := u.OfWorkflowInAppGuideStep; vt != nil && vt.Name.Valid() {
		return &vt.Name.Value
	} else if vt := u.OfWorkflowChatStep; vt != nil && vt.Name.Valid() {
		return &vt.Name.Value
	} else if vt := u.OfWorkflowSMSStep; vt != nil && vt.Name.Valid() {
		return &vt.Name.Value
	} else if vt := u.OfWorkflowPushStep; vt != nil && vt.Name.Valid() {
		return &vt.Name.Value
	} else if vt := u.OfWorkflowEmailStep; vt != nil && vt.Name.Valid() {
		return &vt.Name.Value
	} else if vt := u.OfWorkflowBranchStep; vt != nil && vt.Name.Valid() {
		return &vt.Name.Value
	} else if vt := u.OfWorkflowDelayStep; vt != nil && vt.Name.Valid() {
		return &vt.Name.Value
	} else if vt := u.OfWorkflowRandomCohortStep; vt != nil && vt.Name.Valid() {
		return &vt.Name.Value
	} else if vt := u.OfWorkflowUpdateDataStep; vt != nil && vt.Name.Valid() {
		return &vt.Name.Value
	} else if vt := u.OfWorkflowUpdateObjectStep; vt != nil && vt.Name.Valid() {
		return &vt.Name.Value
	} else if vt := u.OfWorkflowUpdateTenantStep; vt != nil && vt.Name.Valid() {
		return &vt.Name.Value
	} else if vt := u.OfWorkflowUpdateUserStep; vt != nil && vt.Name.Valid() {
		return &vt.Name.Value
	} else if vt := u.OfWorkflowWaitForEventStep; vt != nil && vt.Name.Valid() {
		return &vt.Name.Value
	}
	return nil
}

// Returns a subunion which exports methods to access subproperties
//
// Or use AsAny() to get the underlying value
func (u BroadcastRequestStepUnionParam) GetTemplate() (res broadcastRequestStepUnionParamTemplate) {
	if vt := u.OfWorkflowWebhookStep; vt != nil {
		res.any = &vt.Template
	} else if vt := u.OfWorkflowInAppFeedStep; vt != nil {
		res.any = &vt.Template
	} else if vt := u.OfWorkflowChatStep; vt != nil {
		res.any = &vt.Template
	} else if vt := u.OfWorkflowSMSStep; vt != nil {
		res.any = &vt.Template
	} else if vt := u.OfWorkflowPushStep; vt != nil {
		res.any = &vt.Template
	} else if vt := u.OfWorkflowEmailStep; vt != nil {
		res.any = &vt.Template
	}
	return
}

// Can have the runtime types [*WebhookTemplateParam], [*InAppFeedTemplateParam],
// [*ChatTemplateParam], [*SMSTemplateParam], [*PushTemplateParam],
// [*EmailTemplateParam]
type broadcastRequestStepUnionParamTemplate struct{ any }

// Use the following switch statement to get the type of the union:
//
//	switch u.AsAny().(type) {
//	case *knockmapi.WebhookTemplateParam:
//	case *knockmapi.InAppFeedTemplateParam:
//	case *knockmapi.ChatTemplateParam:
//	case *knockmapi.SMSTemplateParam:
//	case *knockmapi.PushTemplateParam:
//	case *knockmapi.EmailTemplateParam:
//	default:
//	    fmt.Errorf("not present")
//	}
func (u broadcastRequestStepUnionParamTemplate) AsAny() any { return u.any }

// Returns a pointer to the underlying variant's property, if present.
func (u broadcastRequestStepUnionParamTemplate) GetMethod() *string {
	switch vt := u.any.(type) {
	case *WebhookTemplateParam:
		return (*string)(&vt.Method)
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u broadcastRequestStepUnionParamTemplate) GetURL() *string {
	switch vt := u.any.(type) {
	case *WebhookTemplateParam:
		return &vt.URL
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u broadcastRequestStepUnionParamTemplate) GetBody() *string {
	switch vt := u.any.(type) {
	case *WebhookTemplateParam:
		return paramutil.AddrIfPresent(vt.Body)
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u broadcastRequestStepUnionParamTemplate) GetHeaders() []WebhookTemplateHeaderParam {
	switch vt := u.any.(type) {
	case *WebhookTemplateParam:
		return vt.Headers
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u broadcastRequestStepUnionParamTemplate) GetQueryParams() []WebhookTemplateQueryParamParam {
	switch vt := u.any.(type) {
	case *WebhookTemplateParam:
		return vt.QueryParams
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u broadcastRequestStepUnionParamTemplate) GetActionButtons() []InAppFeedTemplateActionButtonParam {
	switch vt := u.any.(type) {
	case *InAppFeedTemplateParam:
		return vt.ActionButtons
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u broadcastRequestStepUnionParamTemplate) GetActionURL() *string {
	switch vt := u.any.(type) {
	case *InAppFeedTemplateParam:
		return paramutil.AddrIfPresent(vt.ActionURL)
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u broadcastRequestStepUnionParamTemplate) GetJsonBody() *string {
	switch vt := u.any.(type) {
	case *ChatTemplateParam:
		return paramutil.AddrIfPresent(vt.JsonBody)
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u broadcastRequestStepUnionParamTemplate) GetSummary() *string {
	switch vt := u.any.(type) {
	case *ChatTemplateParam:
		return paramutil.AddrIfPresent(vt.Summary)
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u broadcastRequestStepUnionParamTemplate) GetTitle() *string {
	switch vt := u.any.(type) {
	case *PushTemplateParam:
		return paramutil.AddrIfPresent(vt.Title)
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u broadcastRequestStepUnionParamTemplate) GetSubject() *string {
	switch vt := u.any.(type) {
	case *EmailTemplateParam:
		return &vt.Subject
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u broadcastRequestStepUnionParamTemplate) GetHTMLBody() *string {
	switch vt := u.any.(type) {
	case *EmailTemplateParam:
		return paramutil.AddrIfPresent(vt.HTMLBody)
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u broadcastRequestStepUnionParamTemplate) GetIsMjml() *bool {
	switch vt := u.any.(type) {
	case *EmailTemplateParam:
		return paramutil.AddrIfPresent(vt.IsMjml)
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u broadcastRequestStepUnionParamTemplate) GetPreviewText() *string {
	switch vt := u.any.(type) {
	case *EmailTemplateParam:
		return paramutil.AddrIfPresent(vt.PreviewText)
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u broadcastRequestStepUnionParamTemplate) GetVisualBlocks() []EmailTemplateVisualBlockUnionParam {
	switch vt := u.any.(type) {
	case *EmailTemplateParam:
		return vt.VisualBlocks
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u broadcastRequestStepUnionParamTemplate) GetMarkdownBody() *string {
	switch vt := u.any.(type) {
	case *InAppFeedTemplateParam:
		return (*string)(&vt.MarkdownBody)
	case *ChatTemplateParam:
		return paramutil.AddrIfPresent(vt.MarkdownBody)
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u broadcastRequestStepUnionParamTemplate) GetTextBody() *string {
	switch vt := u.any.(type) {
	case *SMSTemplateParam:
		return (*string)(&vt.TextBody)
	case *PushTemplateParam:
		return (*string)(&vt.TextBody)
	case *EmailTemplateParam:
		return paramutil.AddrIfPresent(vt.TextBody)
	}
	return nil
}

// Returns a subunion which exports methods to access subproperties
//
// Or use AsAny() to get the underlying value
func (u broadcastRequestStepUnionParamTemplate) GetSettings() (res broadcastRequestStepUnionParamTemplateSettings) {
	switch vt := u.any.(type) {
	case *ChatTemplateParam:
		res.any = &vt.Settings
	case *SMSTemplateParam:
		res.any = &vt.Settings
	case *PushTemplateParam:
		res.any = &vt.Settings
	case *EmailTemplateParam:
		res.any = &vt.Settings
	}
	return res
}

// Can have the runtime types [*ChatTemplateSettingsParam],
// [*SMSTemplateSettingsParam], [*PushTemplateSettingsParam],
// [*EmailTemplateSettingsParam]
type broadcastRequestStepUnionParamTemplateSettings struct{ any }

// Use the following switch statement to get the type of the union:
//
//	switch u.AsAny().(type) {
//	case *knockmapi.ChatTemplateSettingsParam:
//	case *knockmapi.SMSTemplateSettingsParam:
//	case *knockmapi.PushTemplateSettingsParam:
//	case *knockmapi.EmailTemplateSettingsParam:
//	default:
//	    fmt.Errorf("not present")
//	}
func (u broadcastRequestStepUnionParamTemplateSettings) AsAny() any { return u.any }

// Returns a pointer to the underlying variant's property, if present.
func (u broadcastRequestStepUnionParamTemplateSettings) GetRecipientConnection() *string {
	switch vt := u.any.(type) {
	case *ChatTemplateSettingsParam:
		return paramutil.AddrIfPresent(vt.RecipientConnection)
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u broadcastRequestStepUnionParamTemplateSettings) GetToNumber() *string {
	switch vt := u.any.(type) {
	case *SMSTemplateSettingsParam:
		return paramutil.AddrIfPresent(vt.ToNumber)
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u broadcastRequestStepUnionParamTemplateSettings) GetDeliveryType() *string {
	switch vt := u.any.(type) {
	case *PushTemplateSettingsParam:
		return &vt.DeliveryType
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u broadcastRequestStepUnionParamTemplateSettings) GetAttachmentKey() *string {
	switch vt := u.any.(type) {
	case *EmailTemplateSettingsParam:
		return paramutil.AddrIfPresent(vt.AttachmentKey)
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u broadcastRequestStepUnionParamTemplateSettings) GetLayoutKey() *string {
	switch vt := u.any.(type) {
	case *EmailTemplateSettingsParam:
		return paramutil.AddrIfPresent(vt.LayoutKey)
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u broadcastRequestStepUnionParamTemplateSettings) GetPreContent() *string {
	switch vt := u.any.(type) {
	case *EmailTemplateSettingsParam:
		return paramutil.AddrIfPresent(vt.PreContent)
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u broadcastRequestStepUnionParamTemplateSettings) GetPayloadOverrides() *string {
	switch vt := u.any.(type) {
	case *SMSTemplateSettingsParam:
		return paramutil.AddrIfPresent(vt.PayloadOverrides)
	case *PushTemplateSettingsParam:
		return paramutil.AddrIfPresent(vt.PayloadOverrides)
	}
	return nil
}

// Returns a pointer to the underlying variant's Conditions property, if present.
func (u BroadcastRequestStepUnionParam) GetConditions() *ConditionGroupUnionParam {
	if vt := u.OfWorkflowWebhookStep; vt != nil {
		return &vt.Conditions
	} else if vt := u.OfWorkflowInAppFeedStep; vt != nil {
		return &vt.Conditions
	} else if vt := u.OfWorkflowInAppGuideStep; vt != nil {
		return &vt.Conditions
	} else if vt := u.OfWorkflowChatStep; vt != nil {
		return &vt.Conditions
	} else if vt := u.OfWorkflowSMSStep; vt != nil {
		return &vt.Conditions
	} else if vt := u.OfWorkflowPushStep; vt != nil {
		return &vt.Conditions
	} else if vt := u.OfWorkflowEmailStep; vt != nil {
		return &vt.Conditions
	} else if vt := u.OfWorkflowDelayStep; vt != nil {
		return &vt.Conditions
	} else if vt := u.OfWorkflowUpdateDataStep; vt != nil {
		return &vt.Conditions
	} else if vt := u.OfWorkflowUpdateObjectStep; vt != nil {
		return &vt.Conditions
	} else if vt := u.OfWorkflowUpdateTenantStep; vt != nil {
		return &vt.Conditions
	} else if vt := u.OfWorkflowUpdateUserStep; vt != nil {
		return &vt.Conditions
	} else if vt := u.OfWorkflowWaitForEventStep; vt != nil {
		return &vt.Conditions
	}
	return nil
}

// Returns a pointer to the underlying variant's SendWindows property, if present.
func (u BroadcastRequestStepUnionParam) GetSendWindows() []SendWindowParam {
	if vt := u.OfWorkflowWebhookStep; vt != nil {
		return vt.SendWindows
	} else if vt := u.OfWorkflowInAppFeedStep; vt != nil {
		return vt.SendWindows
	} else if vt := u.OfWorkflowInAppGuideStep; vt != nil {
		return vt.SendWindows
	} else if vt := u.OfWorkflowChatStep; vt != nil {
		return vt.SendWindows
	} else if vt := u.OfWorkflowSMSStep; vt != nil {
		return vt.SendWindows
	} else if vt := u.OfWorkflowPushStep; vt != nil {
		return vt.SendWindows
	} else if vt := u.OfWorkflowEmailStep; vt != nil {
		return vt.SendWindows
	}
	return nil
}

// Returns a subunion which exports methods to access subproperties
//
// Or use AsAny() to get the underlying value
func (u BroadcastRequestStepUnionParam) GetChannelOverrides() (res broadcastRequestStepUnionParamChannelOverrides) {
	if vt := u.OfWorkflowInAppFeedStep; vt != nil {
		res.any = &vt.ChannelOverrides
	} else if vt := u.OfWorkflowChatStep; vt != nil {
		res.any = &vt.ChannelOverrides
	} else if vt := u.OfWorkflowSMSStep; vt != nil {
		res.any = &vt.ChannelOverrides
	} else if vt := u.OfWorkflowPushStep; vt != nil {
		res.any = &vt.ChannelOverrides
	} else if vt := u.OfWorkflowEmailStep; vt != nil {
		res.any = &vt.ChannelOverrides
	}
	return
}

// Can have the runtime types [*InAppFeedChannelSettingsParam],
// [*ChatChannelSettingsParam], [*SMSChannelSettingsParam],
// [*PushChannelSettingsParam], [*EmailChannelSettingsParam]
type broadcastRequestStepUnionParamChannelOverrides struct{ any }

// Use the following switch statement to get the type of the union:
//
//	switch u.AsAny().(type) {
//	case *knockmapi.InAppFeedChannelSettingsParam:
//	case *knockmapi.ChatChannelSettingsParam:
//	case *knockmapi.SMSChannelSettingsParam:
//	case *knockmapi.PushChannelSettingsParam:
//	case *knockmapi.EmailChannelSettingsParam:
//	default:
//	    fmt.Errorf("not present")
//	}
func (u broadcastRequestStepUnionParamChannelOverrides) AsAny() any { return u.any }

// Returns a pointer to the underlying variant's property, if present.
func (u broadcastRequestStepUnionParamChannelOverrides) GetEmailBasedUserIDResolution() *bool {
	switch vt := u.any.(type) {
	case *ChatChannelSettingsParam:
		return paramutil.AddrIfPresent(vt.EmailBasedUserIDResolution)
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u broadcastRequestStepUnionParamChannelOverrides) GetLinkTrackingUsesShortLinks() *bool {
	switch vt := u.any.(type) {
	case *ChatChannelSettingsParam:
		return paramutil.AddrIfPresent(vt.LinkTrackingUsesShortLinks)
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u broadcastRequestStepUnionParamChannelOverrides) GetTokenDeregistration() *bool {
	switch vt := u.any.(type) {
	case *PushChannelSettingsParam:
		return paramutil.AddrIfPresent(vt.TokenDeregistration)
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u broadcastRequestStepUnionParamChannelOverrides) GetBccAddress() *string {
	switch vt := u.any.(type) {
	case *EmailChannelSettingsParam:
		return paramutil.AddrIfPresent(vt.BccAddress)
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u broadcastRequestStepUnionParamChannelOverrides) GetCcAddress() *string {
	switch vt := u.any.(type) {
	case *EmailChannelSettingsParam:
		return paramutil.AddrIfPresent(vt.CcAddress)
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u broadcastRequestStepUnionParamChannelOverrides) GetCssInliningEnabled() *bool {
	switch vt := u.any.(type) {
	case *EmailChannelSettingsParam:
		return paramutil.AddrIfPresent(vt.CssInliningEnabled)
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u broadcastRequestStepUnionParamChannelOverrides) GetFromAddress() *string {
	switch vt := u.any.(type) {
	case *EmailChannelSettingsParam:
		return paramutil.AddrIfPresent(vt.FromAddress)
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u broadcastRequestStepUnionParamChannelOverrides) GetFromName() *string {
	switch vt := u.any.(type) {
	case *EmailChannelSettingsParam:
		return paramutil.AddrIfPresent(vt.FromName)
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u broadcastRequestStepUnionParamChannelOverrides) GetOpenTracking() *bool {
	switch vt := u.any.(type) {
	case *EmailChannelSettingsParam:
		return paramutil.AddrIfPresent(vt.OpenTracking)
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u broadcastRequestStepUnionParamChannelOverrides) GetReplyToAddress() *string {
	switch vt := u.any.(type) {
	case *EmailChannelSettingsParam:
		return paramutil.AddrIfPresent(vt.ReplyToAddress)
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u broadcastRequestStepUnionParamChannelOverrides) GetToAddress() *string {
	switch vt := u.any.(type) {
	case *EmailChannelSettingsParam:
		return paramutil.AddrIfPresent(vt.ToAddress)
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u broadcastRequestStepUnionParamChannelOverrides) GetLinkTracking() *bool {
	switch vt := u.any.(type) {
	case *InAppFeedChannelSettingsParam:
		return paramutil.AddrIfPresent(vt.LinkTracking)
	case *ChatChannelSettingsParam:
		return paramutil.AddrIfPresent(vt.LinkTracking)
	case *SMSChannelSettingsParam:
		return paramutil.AddrIfPresent(vt.LinkTracking)
	case *EmailChannelSettingsParam:
		return paramutil.AddrIfPresent(vt.LinkTracking)
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u broadcastRequestStepUnionParamChannelOverrides) GetJsonOverrides() *string {
	switch vt := u.any.(type) {
	case *SMSChannelSettingsParam:
		return paramutil.AddrIfPresent(vt.JsonOverrides)
	case *PushChannelSettingsParam:
		return paramutil.AddrIfPresent(vt.JsonOverrides)
	case *EmailChannelSettingsParam:
		return paramutil.AddrIfPresent(vt.JsonOverrides)
	}
	return nil
}

// Returns a subunion which exports methods to access subproperties
//
// Or use AsAny() to get the underlying value
func (u BroadcastRequestStepUnionParam) GetSettings() (res broadcastRequestStepUnionParamSettings) {
	if vt := u.OfWorkflowDelayStep; vt != nil {
		res.any = &vt.Settings
	} else if vt := u.OfWorkflowUpdateDataStep; vt != nil {
		res.any = &vt.Settings
	} else if vt := u.OfWorkflowUpdateObjectStep; vt != nil {
		res.any = &vt.Settings
	} else if vt := u.OfWorkflowUpdateTenantStep; vt != nil {
		res.any = &vt.Settings
	} else if vt := u.OfWorkflowUpdateUserStep; vt != nil {
		res.any = &vt.Settings
	} else if vt := u.OfWorkflowWaitForEventStep; vt != nil {
		res.any = vt.Settings.asAny()
	}
	return
}

// Can have the runtime types [*WorkflowDelayStepSettingsParam],
// [*WorkflowUpdateDataStepSettingsParam],
// [*WorkflowUpdateObjectStepSettingsParam],
// [*WorkflowUpdateTenantStepSettingsParam],
// [*WorkflowUpdateUserStepSettingsParam],
// [*WorkflowWaitForEventStepSettingsObjectParam],
// [*WorkflowWaitForEventStepSettingsObject2Param],
// [*WorkflowWaitForEventStepSettingsObject3Param],
// [*WorkflowWaitForEventStepSettingsObject4Param],
// [*WorkflowWaitForEventStepSettingsObject5Param]
type broadcastRequestStepUnionParamSettings struct{ any }

// Use the following switch statement to get the type of the union:
//
//	switch u.AsAny().(type) {
//	case *knockmapi.WorkflowDelayStepSettingsParam:
//	case *knockmapi.WorkflowUpdateDataStepSettingsParam:
//	case *knockmapi.WorkflowUpdateObjectStepSettingsParam:
//	case *knockmapi.WorkflowUpdateTenantStepSettingsParam:
//	case *knockmapi.WorkflowUpdateUserStepSettingsParam:
//	case *knockmapi.WorkflowWaitForEventStepSettingsObjectParam:
//	case *knockmapi.WorkflowWaitForEventStepSettingsObject2Param:
//	case *knockmapi.WorkflowWaitForEventStepSettingsObject3Param:
//	case *knockmapi.WorkflowWaitForEventStepSettingsObject4Param:
//	case *knockmapi.WorkflowWaitForEventStepSettingsObject5Param:
//	default:
//	    fmt.Errorf("not present")
//	}
func (u broadcastRequestStepUnionParamSettings) AsAny() any { return u.any }

// Returns a pointer to the underlying variant's property, if present.
func (u broadcastRequestStepUnionParamSettings) GetDelayFor() *DurationParam {
	switch vt := u.any.(type) {
	case *WorkflowDelayStepSettingsParam:
		return &vt.DelayFor
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u broadcastRequestStepUnionParamSettings) GetDelayUntilFieldPath() *string {
	switch vt := u.any.(type) {
	case *WorkflowDelayStepSettingsParam:
		return paramutil.AddrIfPresent(vt.DelayUntilFieldPath)
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u broadcastRequestStepUnionParamSettings) GetDelayUntilTimeWindows() []WorkflowDelayStepSettingsDelayUntilTimeWindowParam {
	switch vt := u.any.(type) {
	case *WorkflowDelayStepSettingsParam:
		return vt.DelayUntilTimeWindows
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u broadcastRequestStepUnionParamSettings) GetWorkflowVersionMode() *string {
	switch vt := u.any.(type) {
	case *WorkflowDelayStepSettingsParam:
		return &vt.WorkflowVersionMode
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u broadcastRequestStepUnionParamSettings) GetData() *string {
	switch vt := u.any.(type) {
	case *WorkflowUpdateDataStepSettingsParam:
		return &vt.Data
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u broadcastRequestStepUnionParamSettings) GetRecipientGid() *string {
	switch vt := u.any.(type) {
	case *WorkflowUpdateObjectStepSettingsParam:
		return (*string)(&vt.RecipientGid)
	case *WorkflowUpdateTenantStepSettingsParam:
		return paramutil.AddrIfPresent(vt.RecipientGid)
	case *WorkflowUpdateUserStepSettingsParam:
		return paramutil.AddrIfPresent(vt.RecipientGid)
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u broadcastRequestStepUnionParamSettings) GetUpdateProperties() *string {
	switch vt := u.any.(type) {
	case *WorkflowUpdateObjectStepSettingsParam:
		return (*string)(&vt.UpdateProperties)
	case *WorkflowUpdateTenantStepSettingsParam:
		return (*string)(&vt.UpdateProperties)
	case *WorkflowUpdateUserStepSettingsParam:
		return (*string)(&vt.UpdateProperties)
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u broadcastRequestStepUnionParamSettings) GetRecipientMode() *string {
	switch vt := u.any.(type) {
	case *WorkflowUpdateObjectStepSettingsParam:
		return (*string)(&vt.RecipientMode)
	case *WorkflowUpdateTenantStepSettingsParam:
		return (*string)(&vt.RecipientMode)
	case *WorkflowUpdateUserStepSettingsParam:
		return (*string)(&vt.RecipientMode)
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u broadcastRequestStepUnionParamSettings) GetOnMatch() *string {
	switch vt := u.any.(type) {
	case *WorkflowWaitForEventStepSettingsUnionParam:
		return vt.GetOnMatch()
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u broadcastRequestStepUnionParamSettings) GetOnTimeout() *string {
	switch vt := u.any.(type) {
	case *WorkflowWaitForEventStepSettingsUnionParam:
		return vt.GetOnTimeout()
	}
	return nil
}

// Returns a subunion which exports methods to access subproperties
//
// Or use AsAny() to get the underlying value
func (u broadcastRequestStepUnionParamSettings) GetEvent() (res broadcastRequestStepUnionParamSettingsEvent) {
	switch vt := u.any.(type) {
	case *WorkflowWaitForEventStepSettingsUnionParam:
		res.any = vt.GetEvent()
	}
	return res
}

// Can have the runtime types [*WorkflowWaitForEventIntegrationSourceEventParam],
// [*WorkflowWaitForEventStepSettingsObject2EventParam],
// [*WorkflowWaitForEventStepSettingsObject3EventParam],
// [*WorkflowWaitForEventAudienceEventParam],
// [*WorkflowWaitForEventStepSettingsObject5EventParam]
type broadcastRequestStepUnionParamSettingsEvent struct{ any }

// Use the following switch statement to get the type of the union:
//
//	switch u.AsAny().(type) {
//	case *knockmapi.WorkflowWaitForEventIntegrationSourceEventParam:
//	case *knockmapi.WorkflowWaitForEventStepSettingsObject2EventParam:
//	case *knockmapi.WorkflowWaitForEventStepSettingsObject3EventParam:
//	case *knockmapi.WorkflowWaitForEventAudienceEventParam:
//	case *knockmapi.WorkflowWaitForEventStepSettingsObject5EventParam:
//	default:
//	    fmt.Errorf("not present")
//	}
func (u broadcastRequestStepUnionParamSettingsEvent) AsAny() any { return u.any }

// Returns a pointer to the underlying variant's property, if present.
func (u broadcastRequestStepUnionParamSettingsEvent) GetIntegrationSourceKey() *string {
	switch vt := u.any.(type) {
	case *WorkflowWaitForEventIntegrationSourceEventParam:
		return &vt.IntegrationSourceKey
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u broadcastRequestStepUnionParamSettingsEvent) GetRecipientPath() *string {
	switch vt := u.any.(type) {
	case *WorkflowWaitForEventIntegrationSourceEventParam:
		return paramutil.AddrIfPresent(vt.RecipientPath)
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u broadcastRequestStepUnionParamSettingsEvent) GetSourceType() *string {
	switch vt := u.any.(type) {
	case *WorkflowWaitForEventStepSettingsObject2EventParam:
		return &vt.SourceType
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u broadcastRequestStepUnionParamSettingsEvent) GetAudienceKey() *string {
	switch vt := u.any.(type) {
	case *WorkflowWaitForEventAudienceEventParam:
		return &vt.AudienceKey
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u broadcastRequestStepUnionParamSettingsEvent) GetEventKey() *string {
	switch vt := u.any.(type) {
	case *WorkflowWaitForEventIntegrationSourceEventParam:
		return (*string)(&vt.EventKey)
	case *WorkflowWaitForEventStepSettingsObject2EventParam:
		return (*string)(&vt.EventKey)
	case *WorkflowWaitForEventStepSettingsObject3EventParam:
		return (*string)(&vt.EventKey)
	case *WorkflowWaitForEventAudienceEventParam:
		return (*string)(&vt.EventKey)
	case *WorkflowWaitForEventStepSettingsObject5EventParam:
		return (*string)(&vt.EventKey)
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u broadcastRequestStepUnionParamSettingsEvent) GetEventType() *string {
	switch vt := u.any.(type) {
	case *WorkflowWaitForEventIntegrationSourceEventParam:
		return (*string)(&vt.EventType)
	case *WorkflowWaitForEventStepSettingsObject2EventParam:
		return (*string)(&vt.EventType)
	case *WorkflowWaitForEventStepSettingsObject3EventParam:
		return (*string)(&vt.EventType)
	case *WorkflowWaitForEventAudienceEventParam:
		return (*string)(&vt.EventType)
	case *WorkflowWaitForEventStepSettingsObject5EventParam:
		return (*string)(&vt.EventType)
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u broadcastRequestStepUnionParamSettingsEvent) GetSourceKey() *string {
	switch vt := u.any.(type) {
	case *WorkflowWaitForEventStepSettingsObject2EventParam:
		return (*string)(&vt.SourceKey)
	case *WorkflowWaitForEventStepSettingsObject3EventParam:
		return (*string)(&vt.SourceKey)
	}
	return nil
}

// Returns a pointer to the underlying variant's ExpiresAfter property, if present.
func (u broadcastRequestStepUnionParamSettings) GetExpiresAfter() *DurationParam {
	switch vt := u.any.(type) {
	case *WorkflowWaitForEventStepSettingsUnionParam:
		return vt.GetExpiresAfter()
	}
	return nil
}

// Returns a subunion which exports methods to access subproperties
//
// Or use AsAny() to get the underlying value
func (u broadcastRequestStepUnionParamSettings) GetMatchConditions() (res broadcastRequestStepUnionParamSettingsMatchConditions) {
	switch vt := u.any.(type) {
	case *WorkflowWaitForEventStepSettingsUnionParam:
		res.any = vt.GetMatchConditions()
	}
	return res
}

// Can have the runtime types
// [_[]WorkflowWaitForEventStepSettingsObjectMatchConditionParam],
// [_[]WorkflowWaitForEventStepSettingsObject2MatchConditionParam],
// [_[]WorkflowWaitForEventStepSettingsObject3MatchConditionParam],
// [_[]WorkflowWaitForEventStepSettingsObject4MatchConditionParam],
// [\*[]WorkflowWaitForEventStepSettingsObject5MatchConditionParam]
type broadcastRequestStepUnionParamSettingsMatchConditions struct{ any }

// Use the following switch statement to get the type of the union:
//
//	switch u.AsAny().(type) {
//	case *[]knockmapi.WorkflowWaitForEventStepSettingsObjectMatchConditionParam:
//	case *[]knockmapi.WorkflowWaitForEventStepSettingsObject2MatchConditionParam:
//	case *[]knockmapi.WorkflowWaitForEventStepSettingsObject3MatchConditionParam:
//	case *[]knockmapi.WorkflowWaitForEventStepSettingsObject4MatchConditionParam:
//	case *[]knockmapi.WorkflowWaitForEventStepSettingsObject5MatchConditionParam:
//	default:
//	    fmt.Errorf("not present")
//	}
func (u broadcastRequestStepUnionParamSettingsMatchConditions) AsAny() any { return u.any }

// A map of broadcast settings.
type BroadcastRequestSettingsParam struct {
	// Whether the broadcast is commercial. Defaults to true.
	IsCommercial param.Opt[bool] `json:"is_commercial,omitzero"`
	// Whether to ignore recipient preferences for a given type of notification. If
	// true, will send for every channel in the workflow even if the recipient has
	// opted out of a certain kind. Defaults to false.
	OverridePreferences param.Opt[bool] `json:"override_preferences,omitzero"`
	paramObj
}

func (r BroadcastRequestSettingsParam) MarshalJSON() (data []byte, err error) {
	type shadow BroadcastRequestSettingsParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *BroadcastRequestSettingsParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// A wait for event function step that pauses a workflow until a matching event is
// received.
type WorkflowWaitForEventStep struct {
	// The reference key of the workflow step. Must be unique per workflow.
	Ref string `json:"ref" api:"required"`
	// The settings for the wait for event step. When `event.event_type` is `message`
	// or `workflow`, `match_conditions` is required.
	Settings WorkflowWaitForEventStepSettingsUnion `json:"settings" api:"required"`
	// The type of the workflow step.
	//
	// Any of "wait_for_event".
	Type WorkflowWaitForEventStepType `json:"type" api:"required"`
	// A group of conditions to be evaluated.
	Conditions ConditionGroupUnion `json:"conditions" api:"nullable"`
	// An arbitrary string attached to a workflow step. Useful for adding notes about
	// the workflow for internal purposes.
	Description string `json:"description" api:"nullable"`
	// A name for the workflow step.
	Name string `json:"name" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Ref         respjson.Field
		Settings    respjson.Field
		Type        respjson.Field
		Conditions  respjson.Field
		Description respjson.Field
		Name        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkflowWaitForEventStep) RawJSON() string { return r.JSON.raw }
func (r *WorkflowWaitForEventStep) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// ToParam converts this WorkflowWaitForEventStep to a
// WorkflowWaitForEventStepParam.
//
// Warning: the fields of the param type will not be present. ToParam should only
// be used at the last possible moment before sending a request. Test for this with
// WorkflowWaitForEventStepParam.Overrides()
func (r WorkflowWaitForEventStep) ToParam() WorkflowWaitForEventStepParam {
	return param.Override[WorkflowWaitForEventStepParam](json.RawMessage(r.RawJSON()))
}

// WorkflowWaitForEventStepSettingsUnion contains all possible properties and
// values from [WorkflowWaitForEventStepSettingsObject],
// [WorkflowWaitForEventStepSettingsObject2],
// [WorkflowWaitForEventStepSettingsObject3],
// [WorkflowWaitForEventStepSettingsObject4],
// [WorkflowWaitForEventStepSettingsObject5].
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
type WorkflowWaitForEventStepSettingsUnion struct {
	// This field is a union of [WorkflowWaitForEventIntegrationSourceEvent],
	// [WorkflowWaitForEventStepSettingsObject2Event],
	// [WorkflowWaitForEventStepSettingsObject3Event],
	// [WorkflowWaitForEventAudienceEvent],
	// [WorkflowWaitForEventStepSettingsObject5Event]
	Event WorkflowWaitForEventStepSettingsUnionEvent `json:"event"`
	// This field is from variant [WorkflowWaitForEventStepSettingsObject].
	ExpiresAfter Duration `json:"expires_after"`
	// This field is a union of
	// [[]WorkflowWaitForEventStepSettingsObjectMatchCondition],
	// [[]WorkflowWaitForEventStepSettingsObject2MatchCondition],
	// [[]WorkflowWaitForEventStepSettingsObject3MatchCondition],
	// [[]WorkflowWaitForEventStepSettingsObject4MatchCondition],
	// [[]WorkflowWaitForEventStepSettingsObject5MatchCondition]
	MatchConditions WorkflowWaitForEventStepSettingsUnionMatchConditions `json:"match_conditions"`
	OnMatch         string                                               `json:"on_match"`
	OnTimeout       string                                               `json:"on_timeout"`
	JSON            struct {
		Event           respjson.Field
		ExpiresAfter    respjson.Field
		MatchConditions respjson.Field
		OnMatch         respjson.Field
		OnTimeout       respjson.Field
		raw             string
	} `json:"-"`
}

func (u WorkflowWaitForEventStepSettingsUnion) AsWorkflowWaitForEventStepSettingsObject() (v WorkflowWaitForEventStepSettingsObject) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u WorkflowWaitForEventStepSettingsUnion) AsWorkflowWaitForEventStepSettingsObject2() (v WorkflowWaitForEventStepSettingsObject2) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u WorkflowWaitForEventStepSettingsUnion) AsWorkflowWaitForEventStepSettingsObject3() (v WorkflowWaitForEventStepSettingsObject3) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u WorkflowWaitForEventStepSettingsUnion) AsWorkflowWaitForEventStepSettingsObject4() (v WorkflowWaitForEventStepSettingsObject4) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u WorkflowWaitForEventStepSettingsUnion) AsWorkflowWaitForEventStepSettingsObject5() (v WorkflowWaitForEventStepSettingsObject5) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u WorkflowWaitForEventStepSettingsUnion) RawJSON() string { return u.JSON.raw }

func (r *WorkflowWaitForEventStepSettingsUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// WorkflowWaitForEventStepSettingsUnionEvent is an implicit subunion of
// [WorkflowWaitForEventStepSettingsUnion].
// WorkflowWaitForEventStepSettingsUnionEvent provides convenient access to the
// sub-properties of the union.
//
// For type safety it is recommended to directly use a variant of the
// [WorkflowWaitForEventStepSettingsUnion].
type WorkflowWaitForEventStepSettingsUnionEvent struct {
	EventKey  string `json:"event_key"`
	EventType string `json:"event_type"`
	// This field is from variant [WorkflowWaitForEventIntegrationSourceEvent].
	IntegrationSourceKey string `json:"integration_source_key"`
	// This field is from variant [WorkflowWaitForEventIntegrationSourceEvent].
	RecipientPath string `json:"recipient_path"`
	SourceKey     string `json:"source_key"`
	// This field is from variant [WorkflowWaitForEventStepSettingsObject2Event].
	SourceType string `json:"source_type"`
	// This field is from variant [WorkflowWaitForEventAudienceEvent].
	AudienceKey string `json:"audience_key"`
	JSON        struct {
		EventKey             respjson.Field
		EventType            respjson.Field
		IntegrationSourceKey respjson.Field
		RecipientPath        respjson.Field
		SourceKey            respjson.Field
		SourceType           respjson.Field
		AudienceKey          respjson.Field
		raw                  string
	} `json:"-"`
}

func (r *WorkflowWaitForEventStepSettingsUnionEvent) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// WorkflowWaitForEventStepSettingsUnionMatchConditions is an implicit subunion of
// [WorkflowWaitForEventStepSettingsUnion].
// WorkflowWaitForEventStepSettingsUnionMatchConditions provides convenient access
// to the sub-properties of the union.
//
// For type safety it is recommended to directly use a variant of the
// [WorkflowWaitForEventStepSettingsUnion].
//
// If the underlying value is not a json object, one of the following properties
// will be valid: OfWorkflowWaitForEventStepSettingsObjectMatchConditions
// OfWorkflowWaitForEventStepSettingsObject2MatchConditions
// OfWorkflowWaitForEventStepSettingsObject3MatchConditions
// OfWorkflowWaitForEventStepSettingsObject4MatchConditions
// OfWorkflowWaitForEventStepSettingsObject5MatchConditions]
type WorkflowWaitForEventStepSettingsUnionMatchConditions struct {
	// This field will be present if the value is a
	// [[]WorkflowWaitForEventStepSettingsObjectMatchCondition] instead of an object.
	OfWorkflowWaitForEventStepSettingsObjectMatchConditions []WorkflowWaitForEventStepSettingsObjectMatchCondition `json:",inline"`
	// This field will be present if the value is a
	// [[]WorkflowWaitForEventStepSettingsObject2MatchCondition] instead of an object.
	OfWorkflowWaitForEventStepSettingsObject2MatchConditions []WorkflowWaitForEventStepSettingsObject2MatchCondition `json:",inline"`
	// This field will be present if the value is a
	// [[]WorkflowWaitForEventStepSettingsObject3MatchCondition] instead of an object.
	OfWorkflowWaitForEventStepSettingsObject3MatchConditions []WorkflowWaitForEventStepSettingsObject3MatchCondition `json:",inline"`
	// This field will be present if the value is a
	// [[]WorkflowWaitForEventStepSettingsObject4MatchCondition] instead of an object.
	OfWorkflowWaitForEventStepSettingsObject4MatchConditions []WorkflowWaitForEventStepSettingsObject4MatchCondition `json:",inline"`
	// This field will be present if the value is a
	// [[]WorkflowWaitForEventStepSettingsObject5MatchCondition] instead of an object.
	OfWorkflowWaitForEventStepSettingsObject5MatchConditions []WorkflowWaitForEventStepSettingsObject5MatchCondition `json:",inline"`
	JSON                                                     struct {
		OfWorkflowWaitForEventStepSettingsObjectMatchConditions  respjson.Field
		OfWorkflowWaitForEventStepSettingsObject2MatchConditions respjson.Field
		OfWorkflowWaitForEventStepSettingsObject3MatchConditions respjson.Field
		OfWorkflowWaitForEventStepSettingsObject4MatchConditions respjson.Field
		OfWorkflowWaitForEventStepSettingsObject5MatchConditions respjson.Field
		raw                                                      string
	} `json:"-"`
}

func (r *WorkflowWaitForEventStepSettingsUnionMatchConditions) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Settings for waiting on an integration source event.
type WorkflowWaitForEventStepSettingsObject struct {
	// An integration source event to wait for.
	Event WorkflowWaitForEventIntegrationSourceEvent `json:"event" api:"required"`
	// A duration of time, represented as a unit and a value.
	ExpiresAfter Duration `json:"expires_after" api:"nullable"`
	// A list of condition groups the incoming event must match to resolve the wait.
	MatchConditions []WorkflowWaitForEventStepSettingsObjectMatchCondition `json:"match_conditions"`
	// The action to take when a matching event is received.
	//
	// Any of "continue", "halt".
	OnMatch string `json:"on_match"`
	// The action to take when the wait expires before a match.
	//
	// Any of "continue", "halt".
	OnTimeout string `json:"on_timeout"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Event           respjson.Field
		ExpiresAfter    respjson.Field
		MatchConditions respjson.Field
		OnMatch         respjson.Field
		OnTimeout       respjson.Field
		ExtraFields     map[string]respjson.Field
		raw             string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkflowWaitForEventStepSettingsObject) RawJSON() string { return r.JSON.raw }
func (r *WorkflowWaitForEventStepSettingsObject) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type WorkflowWaitForEventStepSettingsObjectMatchCondition struct {
	// A list of conditions.
	Conditions []Condition `json:"conditions"`
	// The operator used to join the conditions in the group.
	//
	// Any of "and".
	Operator string `json:"operator"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Conditions  respjson.Field
		Operator    respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkflowWaitForEventStepSettingsObjectMatchCondition) RawJSON() string { return r.JSON.raw }
func (r *WorkflowWaitForEventStepSettingsObjectMatchCondition) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Settings for waiting on a message event.
type WorkflowWaitForEventStepSettingsObject2 struct {
	// A message event to wait for from a message source.
	Event WorkflowWaitForEventStepSettingsObject2Event `json:"event" api:"required"`
	// Required when waiting for a message event. A list of condition groups the
	// incoming event must match to resolve the wait.
	MatchConditions []WorkflowWaitForEventStepSettingsObject2MatchCondition `json:"match_conditions" api:"required"`
	// A duration of time, represented as a unit and a value.
	ExpiresAfter Duration `json:"expires_after" api:"nullable"`
	// The action to take when a matching event is received.
	//
	// Any of "continue", "halt".
	OnMatch string `json:"on_match"`
	// The action to take when the wait expires before a match.
	//
	// Any of "continue", "halt".
	OnTimeout string `json:"on_timeout"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Event           respjson.Field
		MatchConditions respjson.Field
		ExpiresAfter    respjson.Field
		OnMatch         respjson.Field
		OnTimeout       respjson.Field
		ExtraFields     map[string]respjson.Field
		raw             string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkflowWaitForEventStepSettingsObject2) RawJSON() string { return r.JSON.raw }
func (r *WorkflowWaitForEventStepSettingsObject2) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// A message event to wait for from a message source.
type WorkflowWaitForEventStepSettingsObject2Event struct {
	// The message lifecycle event to wait for.
	//
	// Any of "created", "queued", "sent", "not_sent", "delivered",
	// "delivery_attempted", "undelivered", "bounced", "complaint", "read", "unread",
	// "seen", "unseen", "archived", "unarchived", "interacted", "link_clicked".
	EventKey string `json:"event_key" api:"required"`
	// The type of event to wait for.
	//
	// Any of "message".
	EventType string `json:"event_type" api:"required"`
	// The key of the message source to scope the wait to.
	SourceKey string `json:"source_key" api:"required"`
	// The type of message source to scope the wait to.
	//
	// Any of "workflow", "broadcast", "guide".
	SourceType string `json:"source_type" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		EventKey    respjson.Field
		EventType   respjson.Field
		SourceKey   respjson.Field
		SourceType  respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkflowWaitForEventStepSettingsObject2Event) RawJSON() string { return r.JSON.raw }
func (r *WorkflowWaitForEventStepSettingsObject2Event) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type WorkflowWaitForEventStepSettingsObject2MatchCondition struct {
	// A list of conditions.
	Conditions []Condition `json:"conditions"`
	// The operator used to join the conditions in the group.
	//
	// Any of "and".
	Operator string `json:"operator"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Conditions  respjson.Field
		Operator    respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkflowWaitForEventStepSettingsObject2MatchCondition) RawJSON() string { return r.JSON.raw }
func (r *WorkflowWaitForEventStepSettingsObject2MatchCondition) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Settings for waiting on a workflow event.
type WorkflowWaitForEventStepSettingsObject3 struct {
	// A workflow lifecycle event to wait for from a child workflow run for the same
	// recipient.
	Event WorkflowWaitForEventStepSettingsObject3Event `json:"event" api:"required"`
	// Required when waiting for a workflow event. A list of condition groups the
	// incoming event must match to resolve the wait.
	MatchConditions []WorkflowWaitForEventStepSettingsObject3MatchCondition `json:"match_conditions" api:"required"`
	// A duration of time, represented as a unit and a value.
	ExpiresAfter Duration `json:"expires_after" api:"nullable"`
	// The action to take when a matching event is received.
	//
	// Any of "continue", "halt".
	OnMatch string `json:"on_match"`
	// The action to take when the wait expires before a match.
	//
	// Any of "continue", "halt".
	OnTimeout string `json:"on_timeout"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Event           respjson.Field
		MatchConditions respjson.Field
		ExpiresAfter    respjson.Field
		OnMatch         respjson.Field
		OnTimeout       respjson.Field
		ExtraFields     map[string]respjson.Field
		raw             string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkflowWaitForEventStepSettingsObject3) RawJSON() string { return r.JSON.raw }
func (r *WorkflowWaitForEventStepSettingsObject3) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// A workflow lifecycle event to wait for from a child workflow run for the same
// recipient.
type WorkflowWaitForEventStepSettingsObject3Event struct {
	// The workflow lifecycle event to wait for.
	//
	// Any of "started", "completed".
	EventKey string `json:"event_key" api:"required"`
	// The type of event to wait for.
	//
	// Any of "workflow".
	EventType string `json:"event_type" api:"required"`
	// The key of the workflow whose lifecycle event should match this wait.
	SourceKey string `json:"source_key" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		EventKey    respjson.Field
		EventType   respjson.Field
		SourceKey   respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkflowWaitForEventStepSettingsObject3Event) RawJSON() string { return r.JSON.raw }
func (r *WorkflowWaitForEventStepSettingsObject3Event) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type WorkflowWaitForEventStepSettingsObject3MatchCondition struct {
	// A list of conditions.
	Conditions []Condition `json:"conditions"`
	// The operator used to join the conditions in the group.
	//
	// Any of "and".
	Operator string `json:"operator"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Conditions  respjson.Field
		Operator    respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkflowWaitForEventStepSettingsObject3MatchCondition) RawJSON() string { return r.JSON.raw }
func (r *WorkflowWaitForEventStepSettingsObject3MatchCondition) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Settings for waiting on an audience membership event.
type WorkflowWaitForEventStepSettingsObject4 struct {
	// An audience membership event to wait for when a recipient enters or exits an
	// audience.
	Event WorkflowWaitForEventAudienceEvent `json:"event" api:"required"`
	// A duration of time, represented as a unit and a value.
	ExpiresAfter Duration `json:"expires_after" api:"nullable"`
	// A list of condition groups the incoming event must match to resolve the wait.
	MatchConditions []WorkflowWaitForEventStepSettingsObject4MatchCondition `json:"match_conditions"`
	// The action to take when a matching event is received.
	//
	// Any of "continue", "halt".
	OnMatch string `json:"on_match"`
	// The action to take when the wait expires before a match.
	//
	// Any of "continue", "halt".
	OnTimeout string `json:"on_timeout"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Event           respjson.Field
		ExpiresAfter    respjson.Field
		MatchConditions respjson.Field
		OnMatch         respjson.Field
		OnTimeout       respjson.Field
		ExtraFields     map[string]respjson.Field
		raw             string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkflowWaitForEventStepSettingsObject4) RawJSON() string { return r.JSON.raw }
func (r *WorkflowWaitForEventStepSettingsObject4) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type WorkflowWaitForEventStepSettingsObject4MatchCondition struct {
	// A list of conditions.
	Conditions []Condition `json:"conditions"`
	// The operator used to join the conditions in the group.
	//
	// Any of "and".
	Operator string `json:"operator"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Conditions  respjson.Field
		Operator    respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkflowWaitForEventStepSettingsObject4MatchCondition) RawJSON() string { return r.JSON.raw }
func (r *WorkflowWaitForEventStepSettingsObject4MatchCondition) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Settings for waiting on a recipient change event.
type WorkflowWaitForEventStepSettingsObject5 struct {
	// A recipient updated event to wait for from the workflow recipient.
	Event WorkflowWaitForEventStepSettingsObject5Event `json:"event" api:"required"`
	// A duration of time, represented as a unit and a value.
	ExpiresAfter Duration `json:"expires_after" api:"nullable"`
	// A list of condition groups the incoming event must match to resolve the wait.
	MatchConditions []WorkflowWaitForEventStepSettingsObject5MatchCondition `json:"match_conditions"`
	// The action to take when a matching event is received.
	//
	// Any of "continue", "halt".
	OnMatch string `json:"on_match"`
	// The action to take when the wait expires before a match.
	//
	// Any of "continue", "halt".
	OnTimeout string `json:"on_timeout"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Event           respjson.Field
		ExpiresAfter    respjson.Field
		MatchConditions respjson.Field
		OnMatch         respjson.Field
		OnTimeout       respjson.Field
		ExtraFields     map[string]respjson.Field
		raw             string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkflowWaitForEventStepSettingsObject5) RawJSON() string { return r.JSON.raw }
func (r *WorkflowWaitForEventStepSettingsObject5) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// A recipient updated event to wait for from the workflow recipient.
type WorkflowWaitForEventStepSettingsObject5Event struct {
	// The type of event to wait for.
	//
	// Any of "recipient".
	EventType string `json:"event_type" api:"required"`
	// Recipient lifecycle event to wait for. Always "updated" today.
	//
	// Any of "updated".
	EventKey string `json:"event_key"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		EventType   respjson.Field
		EventKey    respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkflowWaitForEventStepSettingsObject5Event) RawJSON() string { return r.JSON.raw }
func (r *WorkflowWaitForEventStepSettingsObject5Event) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type WorkflowWaitForEventStepSettingsObject5MatchCondition struct {
	// A list of conditions.
	Conditions []Condition `json:"conditions"`
	// The operator used to join the conditions in the group.
	//
	// Any of "and".
	Operator string `json:"operator"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Conditions  respjson.Field
		Operator    respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WorkflowWaitForEventStepSettingsObject5MatchCondition) RawJSON() string { return r.JSON.raw }
func (r *WorkflowWaitForEventStepSettingsObject5MatchCondition) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The type of the workflow step.
type WorkflowWaitForEventStepType string

const (
	WorkflowWaitForEventStepTypeWaitForEvent WorkflowWaitForEventStepType = "wait_for_event"
)

// A wait for event function step that pauses a workflow until a matching event is
// received.
//
// The properties Ref, Settings, Type are required.
type WorkflowWaitForEventStepParam struct {
	// The reference key of the workflow step. Must be unique per workflow.
	Ref string `json:"ref" api:"required"`
	// The settings for the wait for event step. When `event.event_type` is `message`
	// or `workflow`, `match_conditions` is required.
	Settings WorkflowWaitForEventStepSettingsUnionParam `json:"settings,omitzero" api:"required"`
	// The type of the workflow step.
	//
	// Any of "wait_for_event".
	Type WorkflowWaitForEventStepType `json:"type,omitzero" api:"required"`
	// An arbitrary string attached to a workflow step. Useful for adding notes about
	// the workflow for internal purposes.
	Description param.Opt[string] `json:"description,omitzero"`
	// A name for the workflow step.
	Name param.Opt[string] `json:"name,omitzero"`
	// A group of conditions to be evaluated.
	Conditions ConditionGroupUnionParam `json:"conditions,omitzero"`
	paramObj
}

func (r WorkflowWaitForEventStepParam) MarshalJSON() (data []byte, err error) {
	type shadow WorkflowWaitForEventStepParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *WorkflowWaitForEventStepParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Only one field can be non-zero.
//
// Use [param.IsOmitted] to confirm if a field is set.
type WorkflowWaitForEventStepSettingsUnionParam struct {
	OfWorkflowWaitForEventStepSettingsObject  *WorkflowWaitForEventStepSettingsObjectParam  `json:",omitzero,inline"`
	OfWorkflowWaitForEventStepSettingsObject2 *WorkflowWaitForEventStepSettingsObject2Param `json:",omitzero,inline"`
	OfWorkflowWaitForEventStepSettingsObject3 *WorkflowWaitForEventStepSettingsObject3Param `json:",omitzero,inline"`
	OfWorkflowWaitForEventStepSettingsObject4 *WorkflowWaitForEventStepSettingsObject4Param `json:",omitzero,inline"`
	OfWorkflowWaitForEventStepSettingsObject5 *WorkflowWaitForEventStepSettingsObject5Param `json:",omitzero,inline"`
	paramUnion
}

func (u WorkflowWaitForEventStepSettingsUnionParam) MarshalJSON() ([]byte, error) {
	return param.MarshalUnion(u, u.OfWorkflowWaitForEventStepSettingsObject,
		u.OfWorkflowWaitForEventStepSettingsObject2,
		u.OfWorkflowWaitForEventStepSettingsObject3,
		u.OfWorkflowWaitForEventStepSettingsObject4,
		u.OfWorkflowWaitForEventStepSettingsObject5)
}
func (u *WorkflowWaitForEventStepSettingsUnionParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, u)
}

func (u *WorkflowWaitForEventStepSettingsUnionParam) asAny() any {
	if !param.IsOmitted(u.OfWorkflowWaitForEventStepSettingsObject) {
		return u.OfWorkflowWaitForEventStepSettingsObject
	} else if !param.IsOmitted(u.OfWorkflowWaitForEventStepSettingsObject2) {
		return u.OfWorkflowWaitForEventStepSettingsObject2
	} else if !param.IsOmitted(u.OfWorkflowWaitForEventStepSettingsObject3) {
		return u.OfWorkflowWaitForEventStepSettingsObject3
	} else if !param.IsOmitted(u.OfWorkflowWaitForEventStepSettingsObject4) {
		return u.OfWorkflowWaitForEventStepSettingsObject4
	} else if !param.IsOmitted(u.OfWorkflowWaitForEventStepSettingsObject5) {
		return u.OfWorkflowWaitForEventStepSettingsObject5
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u WorkflowWaitForEventStepSettingsUnionParam) GetOnMatch() *string {
	if vt := u.OfWorkflowWaitForEventStepSettingsObject; vt != nil {
		return (*string)(&vt.OnMatch)
	} else if vt := u.OfWorkflowWaitForEventStepSettingsObject2; vt != nil {
		return (*string)(&vt.OnMatch)
	} else if vt := u.OfWorkflowWaitForEventStepSettingsObject3; vt != nil {
		return (*string)(&vt.OnMatch)
	} else if vt := u.OfWorkflowWaitForEventStepSettingsObject4; vt != nil {
		return (*string)(&vt.OnMatch)
	} else if vt := u.OfWorkflowWaitForEventStepSettingsObject5; vt != nil {
		return (*string)(&vt.OnMatch)
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u WorkflowWaitForEventStepSettingsUnionParam) GetOnTimeout() *string {
	if vt := u.OfWorkflowWaitForEventStepSettingsObject; vt != nil {
		return (*string)(&vt.OnTimeout)
	} else if vt := u.OfWorkflowWaitForEventStepSettingsObject2; vt != nil {
		return (*string)(&vt.OnTimeout)
	} else if vt := u.OfWorkflowWaitForEventStepSettingsObject3; vt != nil {
		return (*string)(&vt.OnTimeout)
	} else if vt := u.OfWorkflowWaitForEventStepSettingsObject4; vt != nil {
		return (*string)(&vt.OnTimeout)
	} else if vt := u.OfWorkflowWaitForEventStepSettingsObject5; vt != nil {
		return (*string)(&vt.OnTimeout)
	}
	return nil
}

// Returns a subunion which exports methods to access subproperties
//
// Or use AsAny() to get the underlying value
func (u WorkflowWaitForEventStepSettingsUnionParam) GetEvent() (res workflowWaitForEventStepSettingsUnionParamEvent) {
	if vt := u.OfWorkflowWaitForEventStepSettingsObject; vt != nil {
		res.any = &vt.Event
	} else if vt := u.OfWorkflowWaitForEventStepSettingsObject2; vt != nil {
		res.any = &vt.Event
	} else if vt := u.OfWorkflowWaitForEventStepSettingsObject3; vt != nil {
		res.any = &vt.Event
	} else if vt := u.OfWorkflowWaitForEventStepSettingsObject4; vt != nil {
		res.any = &vt.Event
	} else if vt := u.OfWorkflowWaitForEventStepSettingsObject5; vt != nil {
		res.any = &vt.Event
	}
	return
}

// Can have the runtime types [*WorkflowWaitForEventIntegrationSourceEventParam],
// [*WorkflowWaitForEventStepSettingsObject2EventParam],
// [*WorkflowWaitForEventStepSettingsObject3EventParam],
// [*WorkflowWaitForEventAudienceEventParam],
// [*WorkflowWaitForEventStepSettingsObject5EventParam]
type workflowWaitForEventStepSettingsUnionParamEvent struct{ any }

// Use the following switch statement to get the type of the union:
//
//	switch u.AsAny().(type) {
//	case *knockmapi.WorkflowWaitForEventIntegrationSourceEventParam:
//	case *knockmapi.WorkflowWaitForEventStepSettingsObject2EventParam:
//	case *knockmapi.WorkflowWaitForEventStepSettingsObject3EventParam:
//	case *knockmapi.WorkflowWaitForEventAudienceEventParam:
//	case *knockmapi.WorkflowWaitForEventStepSettingsObject5EventParam:
//	default:
//	    fmt.Errorf("not present")
//	}
func (u workflowWaitForEventStepSettingsUnionParamEvent) AsAny() any { return u.any }

// Returns a pointer to the underlying variant's property, if present.
func (u workflowWaitForEventStepSettingsUnionParamEvent) GetIntegrationSourceKey() *string {
	switch vt := u.any.(type) {
	case *WorkflowWaitForEventIntegrationSourceEventParam:
		return &vt.IntegrationSourceKey
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u workflowWaitForEventStepSettingsUnionParamEvent) GetRecipientPath() *string {
	switch vt := u.any.(type) {
	case *WorkflowWaitForEventIntegrationSourceEventParam:
		return paramutil.AddrIfPresent(vt.RecipientPath)
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u workflowWaitForEventStepSettingsUnionParamEvent) GetSourceType() *string {
	switch vt := u.any.(type) {
	case *WorkflowWaitForEventStepSettingsObject2EventParam:
		return &vt.SourceType
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u workflowWaitForEventStepSettingsUnionParamEvent) GetAudienceKey() *string {
	switch vt := u.any.(type) {
	case *WorkflowWaitForEventAudienceEventParam:
		return &vt.AudienceKey
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u workflowWaitForEventStepSettingsUnionParamEvent) GetEventKey() *string {
	switch vt := u.any.(type) {
	case *WorkflowWaitForEventIntegrationSourceEventParam:
		return (*string)(&vt.EventKey)
	case *WorkflowWaitForEventStepSettingsObject2EventParam:
		return (*string)(&vt.EventKey)
	case *WorkflowWaitForEventStepSettingsObject3EventParam:
		return (*string)(&vt.EventKey)
	case *WorkflowWaitForEventAudienceEventParam:
		return (*string)(&vt.EventKey)
	case *WorkflowWaitForEventStepSettingsObject5EventParam:
		return (*string)(&vt.EventKey)
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u workflowWaitForEventStepSettingsUnionParamEvent) GetEventType() *string {
	switch vt := u.any.(type) {
	case *WorkflowWaitForEventIntegrationSourceEventParam:
		return (*string)(&vt.EventType)
	case *WorkflowWaitForEventStepSettingsObject2EventParam:
		return (*string)(&vt.EventType)
	case *WorkflowWaitForEventStepSettingsObject3EventParam:
		return (*string)(&vt.EventType)
	case *WorkflowWaitForEventAudienceEventParam:
		return (*string)(&vt.EventType)
	case *WorkflowWaitForEventStepSettingsObject5EventParam:
		return (*string)(&vt.EventType)
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u workflowWaitForEventStepSettingsUnionParamEvent) GetSourceKey() *string {
	switch vt := u.any.(type) {
	case *WorkflowWaitForEventStepSettingsObject2EventParam:
		return (*string)(&vt.SourceKey)
	case *WorkflowWaitForEventStepSettingsObject3EventParam:
		return (*string)(&vt.SourceKey)
	}
	return nil
}

// Returns a pointer to the underlying variant's ExpiresAfter property, if present.
func (u WorkflowWaitForEventStepSettingsUnionParam) GetExpiresAfter() *DurationParam {
	if vt := u.OfWorkflowWaitForEventStepSettingsObject; vt != nil {
		return &vt.ExpiresAfter
	} else if vt := u.OfWorkflowWaitForEventStepSettingsObject2; vt != nil {
		return &vt.ExpiresAfter
	} else if vt := u.OfWorkflowWaitForEventStepSettingsObject3; vt != nil {
		return &vt.ExpiresAfter
	} else if vt := u.OfWorkflowWaitForEventStepSettingsObject4; vt != nil {
		return &vt.ExpiresAfter
	} else if vt := u.OfWorkflowWaitForEventStepSettingsObject5; vt != nil {
		return &vt.ExpiresAfter
	}
	return nil
}

// Returns a subunion which exports methods to access subproperties
//
// Or use AsAny() to get the underlying value
func (u WorkflowWaitForEventStepSettingsUnionParam) GetMatchConditions() (res workflowWaitForEventStepSettingsUnionParamMatchConditions) {
	if vt := u.OfWorkflowWaitForEventStepSettingsObject; vt != nil {
		res.any = &vt.MatchConditions
	} else if vt := u.OfWorkflowWaitForEventStepSettingsObject2; vt != nil {
		res.any = &vt.MatchConditions
	} else if vt := u.OfWorkflowWaitForEventStepSettingsObject3; vt != nil {
		res.any = &vt.MatchConditions
	} else if vt := u.OfWorkflowWaitForEventStepSettingsObject4; vt != nil {
		res.any = &vt.MatchConditions
	} else if vt := u.OfWorkflowWaitForEventStepSettingsObject5; vt != nil {
		res.any = &vt.MatchConditions
	}
	return
}

// Can have the runtime types
// [_[]WorkflowWaitForEventStepSettingsObjectMatchConditionParam],
// [_[]WorkflowWaitForEventStepSettingsObject2MatchConditionParam],
// [_[]WorkflowWaitForEventStepSettingsObject3MatchConditionParam],
// [_[]WorkflowWaitForEventStepSettingsObject4MatchConditionParam],
// [\*[]WorkflowWaitForEventStepSettingsObject5MatchConditionParam]
type workflowWaitForEventStepSettingsUnionParamMatchConditions struct{ any }

// Use the following switch statement to get the type of the union:
//
//	switch u.AsAny().(type) {
//	case *[]knockmapi.WorkflowWaitForEventStepSettingsObjectMatchConditionParam:
//	case *[]knockmapi.WorkflowWaitForEventStepSettingsObject2MatchConditionParam:
//	case *[]knockmapi.WorkflowWaitForEventStepSettingsObject3MatchConditionParam:
//	case *[]knockmapi.WorkflowWaitForEventStepSettingsObject4MatchConditionParam:
//	case *[]knockmapi.WorkflowWaitForEventStepSettingsObject5MatchConditionParam:
//	default:
//	    fmt.Errorf("not present")
//	}
func (u workflowWaitForEventStepSettingsUnionParamMatchConditions) AsAny() any { return u.any }

// Settings for waiting on an integration source event.
//
// The property Event is required.
type WorkflowWaitForEventStepSettingsObjectParam struct {
	// An integration source event to wait for.
	Event WorkflowWaitForEventIntegrationSourceEventParam `json:"event,omitzero" api:"required"`
	// A duration of time, represented as a unit and a value.
	ExpiresAfter DurationParam `json:"expires_after,omitzero"`
	// A list of condition groups the incoming event must match to resolve the wait.
	MatchConditions []WorkflowWaitForEventStepSettingsObjectMatchConditionParam `json:"match_conditions,omitzero"`
	// The action to take when a matching event is received.
	//
	// Any of "continue", "halt".
	OnMatch string `json:"on_match,omitzero"`
	// The action to take when the wait expires before a match.
	//
	// Any of "continue", "halt".
	OnTimeout string `json:"on_timeout,omitzero"`
	paramObj
}

func (r WorkflowWaitForEventStepSettingsObjectParam) MarshalJSON() (data []byte, err error) {
	type shadow WorkflowWaitForEventStepSettingsObjectParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *WorkflowWaitForEventStepSettingsObjectParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func init() {
	apijson.RegisterFieldValidator[WorkflowWaitForEventStepSettingsObjectParam](
		"on_match", "continue", "halt",
	)
	apijson.RegisterFieldValidator[WorkflowWaitForEventStepSettingsObjectParam](
		"on_timeout", "continue", "halt",
	)
}

type WorkflowWaitForEventStepSettingsObjectMatchConditionParam struct {
	// A list of conditions.
	Conditions []ConditionParam `json:"conditions,omitzero"`
	// The operator used to join the conditions in the group.
	//
	// Any of "and".
	Operator string `json:"operator,omitzero"`
	paramObj
}

func (r WorkflowWaitForEventStepSettingsObjectMatchConditionParam) MarshalJSON() (data []byte, err error) {
	type shadow WorkflowWaitForEventStepSettingsObjectMatchConditionParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *WorkflowWaitForEventStepSettingsObjectMatchConditionParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func init() {
	apijson.RegisterFieldValidator[WorkflowWaitForEventStepSettingsObjectMatchConditionParam](
		"operator", "and",
	)
}

// Settings for waiting on a message event.
//
// The properties Event, MatchConditions are required.
type WorkflowWaitForEventStepSettingsObject2Param struct {
	// A message event to wait for from a message source.
	Event WorkflowWaitForEventStepSettingsObject2EventParam `json:"event,omitzero" api:"required"`
	// Required when waiting for a message event. A list of condition groups the
	// incoming event must match to resolve the wait.
	MatchConditions []WorkflowWaitForEventStepSettingsObject2MatchConditionParam `json:"match_conditions,omitzero" api:"required"`
	// A duration of time, represented as a unit and a value.
	ExpiresAfter DurationParam `json:"expires_after,omitzero"`
	// The action to take when a matching event is received.
	//
	// Any of "continue", "halt".
	OnMatch string `json:"on_match,omitzero"`
	// The action to take when the wait expires before a match.
	//
	// Any of "continue", "halt".
	OnTimeout string `json:"on_timeout,omitzero"`
	paramObj
}

func (r WorkflowWaitForEventStepSettingsObject2Param) MarshalJSON() (data []byte, err error) {
	type shadow WorkflowWaitForEventStepSettingsObject2Param
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *WorkflowWaitForEventStepSettingsObject2Param) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func init() {
	apijson.RegisterFieldValidator[WorkflowWaitForEventStepSettingsObject2Param](
		"on_match", "continue", "halt",
	)
	apijson.RegisterFieldValidator[WorkflowWaitForEventStepSettingsObject2Param](
		"on_timeout", "continue", "halt",
	)
}

// A message event to wait for from a message source.
//
// The properties EventKey, EventType, SourceKey, SourceType are required.
type WorkflowWaitForEventStepSettingsObject2EventParam struct {
	// The message lifecycle event to wait for.
	//
	// Any of "created", "queued", "sent", "not_sent", "delivered",
	// "delivery_attempted", "undelivered", "bounced", "complaint", "read", "unread",
	// "seen", "unseen", "archived", "unarchived", "interacted", "link_clicked".
	EventKey string `json:"event_key,omitzero" api:"required"`
	// The type of event to wait for.
	//
	// Any of "message".
	EventType string `json:"event_type,omitzero" api:"required"`
	// The key of the message source to scope the wait to.
	SourceKey string `json:"source_key" api:"required"`
	// The type of message source to scope the wait to.
	//
	// Any of "workflow", "broadcast", "guide".
	SourceType string `json:"source_type,omitzero" api:"required"`
	paramObj
}

func (r WorkflowWaitForEventStepSettingsObject2EventParam) MarshalJSON() (data []byte, err error) {
	type shadow WorkflowWaitForEventStepSettingsObject2EventParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *WorkflowWaitForEventStepSettingsObject2EventParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func init() {
	apijson.RegisterFieldValidator[WorkflowWaitForEventStepSettingsObject2EventParam](
		"event_key", "created", "queued", "sent", "not_sent", "delivered", "delivery_attempted", "undelivered", "bounced", "complaint", "read", "unread", "seen", "unseen", "archived", "unarchived", "interacted", "link_clicked",
	)
	apijson.RegisterFieldValidator[WorkflowWaitForEventStepSettingsObject2EventParam](
		"event_type", "message",
	)
	apijson.RegisterFieldValidator[WorkflowWaitForEventStepSettingsObject2EventParam](
		"source_type", "workflow", "broadcast", "guide",
	)
}

type WorkflowWaitForEventStepSettingsObject2MatchConditionParam struct {
	// A list of conditions.
	Conditions []ConditionParam `json:"conditions,omitzero"`
	// The operator used to join the conditions in the group.
	//
	// Any of "and".
	Operator string `json:"operator,omitzero"`
	paramObj
}

func (r WorkflowWaitForEventStepSettingsObject2MatchConditionParam) MarshalJSON() (data []byte, err error) {
	type shadow WorkflowWaitForEventStepSettingsObject2MatchConditionParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *WorkflowWaitForEventStepSettingsObject2MatchConditionParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func init() {
	apijson.RegisterFieldValidator[WorkflowWaitForEventStepSettingsObject2MatchConditionParam](
		"operator", "and",
	)
}

// Settings for waiting on a workflow event.
//
// The properties Event, MatchConditions are required.
type WorkflowWaitForEventStepSettingsObject3Param struct {
	// A workflow lifecycle event to wait for from a child workflow run for the same
	// recipient.
	Event WorkflowWaitForEventStepSettingsObject3EventParam `json:"event,omitzero" api:"required"`
	// Required when waiting for a workflow event. A list of condition groups the
	// incoming event must match to resolve the wait.
	MatchConditions []WorkflowWaitForEventStepSettingsObject3MatchConditionParam `json:"match_conditions,omitzero" api:"required"`
	// A duration of time, represented as a unit and a value.
	ExpiresAfter DurationParam `json:"expires_after,omitzero"`
	// The action to take when a matching event is received.
	//
	// Any of "continue", "halt".
	OnMatch string `json:"on_match,omitzero"`
	// The action to take when the wait expires before a match.
	//
	// Any of "continue", "halt".
	OnTimeout string `json:"on_timeout,omitzero"`
	paramObj
}

func (r WorkflowWaitForEventStepSettingsObject3Param) MarshalJSON() (data []byte, err error) {
	type shadow WorkflowWaitForEventStepSettingsObject3Param
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *WorkflowWaitForEventStepSettingsObject3Param) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func init() {
	apijson.RegisterFieldValidator[WorkflowWaitForEventStepSettingsObject3Param](
		"on_match", "continue", "halt",
	)
	apijson.RegisterFieldValidator[WorkflowWaitForEventStepSettingsObject3Param](
		"on_timeout", "continue", "halt",
	)
}

// A workflow lifecycle event to wait for from a child workflow run for the same
// recipient.
//
// The properties EventKey, EventType, SourceKey are required.
type WorkflowWaitForEventStepSettingsObject3EventParam struct {
	// The workflow lifecycle event to wait for.
	//
	// Any of "started", "completed".
	EventKey string `json:"event_key,omitzero" api:"required"`
	// The type of event to wait for.
	//
	// Any of "workflow".
	EventType string `json:"event_type,omitzero" api:"required"`
	// The key of the workflow whose lifecycle event should match this wait.
	SourceKey string `json:"source_key" api:"required"`
	paramObj
}

func (r WorkflowWaitForEventStepSettingsObject3EventParam) MarshalJSON() (data []byte, err error) {
	type shadow WorkflowWaitForEventStepSettingsObject3EventParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *WorkflowWaitForEventStepSettingsObject3EventParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func init() {
	apijson.RegisterFieldValidator[WorkflowWaitForEventStepSettingsObject3EventParam](
		"event_key", "started", "completed",
	)
	apijson.RegisterFieldValidator[WorkflowWaitForEventStepSettingsObject3EventParam](
		"event_type", "workflow",
	)
}

type WorkflowWaitForEventStepSettingsObject3MatchConditionParam struct {
	// A list of conditions.
	Conditions []ConditionParam `json:"conditions,omitzero"`
	// The operator used to join the conditions in the group.
	//
	// Any of "and".
	Operator string `json:"operator,omitzero"`
	paramObj
}

func (r WorkflowWaitForEventStepSettingsObject3MatchConditionParam) MarshalJSON() (data []byte, err error) {
	type shadow WorkflowWaitForEventStepSettingsObject3MatchConditionParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *WorkflowWaitForEventStepSettingsObject3MatchConditionParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func init() {
	apijson.RegisterFieldValidator[WorkflowWaitForEventStepSettingsObject3MatchConditionParam](
		"operator", "and",
	)
}

// Settings for waiting on an audience membership event.
//
// The property Event is required.
type WorkflowWaitForEventStepSettingsObject4Param struct {
	// An audience membership event to wait for when a recipient enters or exits an
	// audience.
	Event WorkflowWaitForEventAudienceEventParam `json:"event,omitzero" api:"required"`
	// A duration of time, represented as a unit and a value.
	ExpiresAfter DurationParam `json:"expires_after,omitzero"`
	// A list of condition groups the incoming event must match to resolve the wait.
	MatchConditions []WorkflowWaitForEventStepSettingsObject4MatchConditionParam `json:"match_conditions,omitzero"`
	// The action to take when a matching event is received.
	//
	// Any of "continue", "halt".
	OnMatch string `json:"on_match,omitzero"`
	// The action to take when the wait expires before a match.
	//
	// Any of "continue", "halt".
	OnTimeout string `json:"on_timeout,omitzero"`
	paramObj
}

func (r WorkflowWaitForEventStepSettingsObject4Param) MarshalJSON() (data []byte, err error) {
	type shadow WorkflowWaitForEventStepSettingsObject4Param
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *WorkflowWaitForEventStepSettingsObject4Param) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func init() {
	apijson.RegisterFieldValidator[WorkflowWaitForEventStepSettingsObject4Param](
		"on_match", "continue", "halt",
	)
	apijson.RegisterFieldValidator[WorkflowWaitForEventStepSettingsObject4Param](
		"on_timeout", "continue", "halt",
	)
}

type WorkflowWaitForEventStepSettingsObject4MatchConditionParam struct {
	// A list of conditions.
	Conditions []ConditionParam `json:"conditions,omitzero"`
	// The operator used to join the conditions in the group.
	//
	// Any of "and".
	Operator string `json:"operator,omitzero"`
	paramObj
}

func (r WorkflowWaitForEventStepSettingsObject4MatchConditionParam) MarshalJSON() (data []byte, err error) {
	type shadow WorkflowWaitForEventStepSettingsObject4MatchConditionParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *WorkflowWaitForEventStepSettingsObject4MatchConditionParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func init() {
	apijson.RegisterFieldValidator[WorkflowWaitForEventStepSettingsObject4MatchConditionParam](
		"operator", "and",
	)
}

// Settings for waiting on a recipient change event.
//
// The property Event is required.
type WorkflowWaitForEventStepSettingsObject5Param struct {
	// A recipient updated event to wait for from the workflow recipient.
	Event WorkflowWaitForEventStepSettingsObject5EventParam `json:"event,omitzero" api:"required"`
	// A duration of time, represented as a unit and a value.
	ExpiresAfter DurationParam `json:"expires_after,omitzero"`
	// A list of condition groups the incoming event must match to resolve the wait.
	MatchConditions []WorkflowWaitForEventStepSettingsObject5MatchConditionParam `json:"match_conditions,omitzero"`
	// The action to take when a matching event is received.
	//
	// Any of "continue", "halt".
	OnMatch string `json:"on_match,omitzero"`
	// The action to take when the wait expires before a match.
	//
	// Any of "continue", "halt".
	OnTimeout string `json:"on_timeout,omitzero"`
	paramObj
}

func (r WorkflowWaitForEventStepSettingsObject5Param) MarshalJSON() (data []byte, err error) {
	type shadow WorkflowWaitForEventStepSettingsObject5Param
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *WorkflowWaitForEventStepSettingsObject5Param) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func init() {
	apijson.RegisterFieldValidator[WorkflowWaitForEventStepSettingsObject5Param](
		"on_match", "continue", "halt",
	)
	apijson.RegisterFieldValidator[WorkflowWaitForEventStepSettingsObject5Param](
		"on_timeout", "continue", "halt",
	)
}

// A recipient updated event to wait for from the workflow recipient.
//
// The property EventType is required.
type WorkflowWaitForEventStepSettingsObject5EventParam struct {
	// The type of event to wait for.
	//
	// Any of "recipient".
	EventType string `json:"event_type,omitzero" api:"required"`
	// Recipient lifecycle event to wait for. Always "updated" today.
	//
	// Any of "updated".
	EventKey string `json:"event_key,omitzero"`
	paramObj
}

func (r WorkflowWaitForEventStepSettingsObject5EventParam) MarshalJSON() (data []byte, err error) {
	type shadow WorkflowWaitForEventStepSettingsObject5EventParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *WorkflowWaitForEventStepSettingsObject5EventParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func init() {
	apijson.RegisterFieldValidator[WorkflowWaitForEventStepSettingsObject5EventParam](
		"event_type", "recipient",
	)
	apijson.RegisterFieldValidator[WorkflowWaitForEventStepSettingsObject5EventParam](
		"event_key", "updated",
	)
}

type WorkflowWaitForEventStepSettingsObject5MatchConditionParam struct {
	// A list of conditions.
	Conditions []ConditionParam `json:"conditions,omitzero"`
	// The operator used to join the conditions in the group.
	//
	// Any of "and".
	Operator string `json:"operator,omitzero"`
	paramObj
}

func (r WorkflowWaitForEventStepSettingsObject5MatchConditionParam) MarshalJSON() (data []byte, err error) {
	type shadow WorkflowWaitForEventStepSettingsObject5MatchConditionParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *WorkflowWaitForEventStepSettingsObject5MatchConditionParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func init() {
	apijson.RegisterFieldValidator[WorkflowWaitForEventStepSettingsObject5MatchConditionParam](
		"operator", "and",
	)
}

// The response from archiving a broadcast.
type BroadcastDeleteResponse struct {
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
func (r BroadcastDeleteResponse) RawJSON() string { return r.JSON.raw }
func (r *BroadcastDeleteResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Recipient, run, message and engagement counts for one sent broadcast, over all
// of its messages since it was sent.
type BroadcastAnalyticsResponse struct {
	// Engagement with messages.
	Engagement AnalyticsMessageEngagement `json:"engagement" api:"required"`
	// The number of message status events of each kind.
	Messages AnalyticsMessageCounts `json:"messages" api:"required"`
	// The number of workflow runs the broadcast triggered, one per recipient.
	Runs BroadcastAnalyticsResponseRuns `json:"runs" api:"required"`
	// When the broadcast was sent.
	SentAt time.Time `json:"sent_at" api:"required" format:"date-time"`
	// The number of distinct recipients the broadcast's messages went to. A recipient
	// who got messages in two tenants counts twice.
	UniqueRecipients int64 `json:"unique_recipients" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Engagement       respjson.Field
		Messages         respjson.Field
		Runs             respjson.Field
		SentAt           respjson.Field
		UniqueRecipients respjson.Field
		ExtraFields      map[string]respjson.Field
		raw              string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r BroadcastAnalyticsResponse) RawJSON() string { return r.JSON.raw }
func (r *BroadcastAnalyticsResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The number of workflow runs the broadcast triggered, one per recipient.
type BroadcastAnalyticsResponseRuns struct {
	// Runs triggered, whatever their outcome.
	Triggered int64 `json:"triggered" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Triggered   respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r BroadcastAnalyticsResponseRuns) RawJSON() string { return r.JSON.raw }
func (r *BroadcastAnalyticsResponseRuns) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Wraps the Broadcast response under the `broadcast` key.
type BroadcastCancelResponse struct {
	// A broadcast object.
	Broadcast Broadcast `json:"broadcast" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Broadcast   respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r BroadcastCancelResponse) RawJSON() string { return r.JSON.raw }
func (r *BroadcastCancelResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// A response to a broadcast run request.
type BroadcastRunResponse struct {
	// The ID of the broadcast run.
	BroadcastRunID string `json:"broadcast_run_id" api:"required" format:"uuid"`
	// The ID of the run request.
	RequestID string `json:"request_id" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		BroadcastRunID respjson.Field
		RequestID      respjson.Field
		ExtraFields    map[string]respjson.Field
		raw            string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r BroadcastRunResponse) RawJSON() string { return r.JSON.raw }
func (r *BroadcastRunResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Wraps the Broadcast response under the `broadcast` key.
type BroadcastSendResponse struct {
	// A broadcast object.
	Broadcast Broadcast `json:"broadcast" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Broadcast   respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r BroadcastSendResponse) RawJSON() string { return r.JSON.raw }
func (r *BroadcastSendResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Wraps the Broadcast response under the `broadcast` key.
type BroadcastUnarchiveResponse struct {
	// A broadcast object.
	Broadcast Broadcast `json:"broadcast" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Broadcast   respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r BroadcastUnarchiveResponse) RawJSON() string { return r.JSON.raw }
func (r *BroadcastUnarchiveResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Wraps the Broadcast response under the `broadcast` key.
type BroadcastUpsertResponse struct {
	// A broadcast object.
	Broadcast Broadcast `json:"broadcast" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Broadcast   respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r BroadcastUpsertResponse) RawJSON() string { return r.JSON.raw }
func (r *BroadcastUpsertResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Wraps the Broadcast response under the `broadcast` key.
type BroadcastValidateResponse struct {
	// A broadcast object.
	Broadcast Broadcast `json:"broadcast" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Broadcast   respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r BroadcastValidateResponse) RawJSON() string { return r.JSON.raw }
func (r *BroadcastValidateResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type BroadcastGetParams struct {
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

// URLQuery serializes [BroadcastGetParams]'s query parameters as `url.Values`.
func (r BroadcastGetParams) URLQuery() (v url.Values, err error) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatBrackets,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}

type BroadcastListParams struct {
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

// URLQuery serializes [BroadcastListParams]'s query parameters as `url.Values`.
func (r BroadcastListParams) URLQuery() (v url.Values, err error) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatBrackets,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}

type BroadcastDeleteParams struct {
	// The slug of a branch to use. When `environment` is omitted, the branch is
	// resolved from Development after the account default is injected. When
	// `environment` is supplied, it must be `"development"`.
	Branch param.Opt[string] `query:"branch,omitzero" json:"-"`
	// The environment slug. When omitted, the account's default environment is used.
	Environment param.Opt[string] `query:"environment,omitzero" json:"-"`
	paramObj
}

// URLQuery serializes [BroadcastDeleteParams]'s query parameters as `url.Values`.
func (r BroadcastDeleteParams) URLQuery() (v url.Values, err error) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatBrackets,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}

type BroadcastAnalyticsParams struct {
	// The slug of a branch to use. When `environment` is omitted, the branch is
	// resolved from Development after the account default is injected. When
	// `environment` is supplied, it must be `"development"`.
	Branch param.Opt[string] `query:"branch,omitzero" json:"-"`
	// The environment slug. When omitted, the account's default environment is used.
	Environment param.Opt[string] `query:"environment,omitzero" json:"-"`
	paramObj
}

// URLQuery serializes [BroadcastAnalyticsParams]'s query parameters as
// `url.Values`.
func (r BroadcastAnalyticsParams) URLQuery() (v url.Values, err error) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatBrackets,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}

type BroadcastCancelParams struct {
	// The slug of a branch to use. When `environment` is omitted, the branch is
	// resolved from Development after the account default is injected. When
	// `environment` is supplied, it must be `"development"`.
	Branch param.Opt[string] `query:"branch,omitzero" json:"-"`
	// The environment slug. When omitted, the account's default environment is used.
	Environment param.Opt[string] `query:"environment,omitzero" json:"-"`
	paramObj
}

// URLQuery serializes [BroadcastCancelParams]'s query parameters as `url.Values`.
func (r BroadcastCancelParams) URLQuery() (v url.Values, err error) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatBrackets,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}

type BroadcastRunParams struct {
	// The user to run the broadcast for.
	Recipient BroadcastRunParamsRecipient `json:"recipient,omitzero" api:"required"`
	// The id of a message-sending channel step to run on its own. Prefer `step_ref`,
	// which takes priority when both are set. Guide steps, legacy in-app steps, and
	// unknown ids are rejected.
	StepID param.Opt[string] `json:"step_id,omitzero" format:"uuid"`
	// When set, runs only the message-sending channel step with this `ref`. Takes
	// priority over `step_id`. Guide steps, legacy in-app steps, and unknown refs are
	// rejected.
	StepRef param.Opt[string] `json:"step_ref,omitzero"`
	// The tenant to associate the broadcast run with. Must not contain whitespace.
	Tenant param.Opt[string] `json:"tenant,omitzero"`
	// The slug of a branch to use. When `environment` is omitted, the branch is
	// resolved from Development after the account default is injected. When
	// `environment` is supplied, it must be `"development"`.
	Branch param.Opt[string] `query:"branch,omitzero" json:"-"`
	// The environment slug. When omitted, the account's default environment is used.
	Environment param.Opt[string] `query:"environment,omitzero" json:"-"`
	// Settings that control how the broadcast run executes.
	Settings BroadcastRunParamsSettings `json:"settings,omitzero"`
	paramObj
}

func (r BroadcastRunParams) MarshalJSON() (data []byte, err error) {
	type shadow BroadcastRunParams
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *BroadcastRunParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// URLQuery serializes [BroadcastRunParams]'s query parameters as `url.Values`.
func (r BroadcastRunParams) URLQuery() (v url.Values, err error) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatBrackets,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}

// The user to run the broadcast for.
//
// The property ID is required.
type BroadcastRunParamsRecipient struct {
	// The ID of the user.
	ID string `json:"id" api:"required"`
	paramObj
}

func (r BroadcastRunParamsRecipient) MarshalJSON() (data []byte, err error) {
	type shadow BroadcastRunParamsRecipient
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *BroadcastRunParamsRecipient) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Settings that control how the broadcast run executes.
type BroadcastRunParamsSettings struct {
	// Whether to generate messages without sending them to downstream providers. When
	// omitted, each channel's sandbox mode setting in the environment applies. When
	// false, messages are sent even through channels in sandbox mode.
	SandboxMode param.Opt[bool] `json:"sandbox_mode,omitzero"`
	// Whether to skip delay steps during the run.
	SkipDelay param.Opt[bool] `json:"skip_delay,omitzero"`
	paramObj
}

func (r BroadcastRunParamsSettings) MarshalJSON() (data []byte, err error) {
	type shadow BroadcastRunParamsSettings
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *BroadcastRunParamsSettings) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type BroadcastSendParams struct {
	// The slug of a branch to use. When `environment` is omitted, the branch is
	// resolved from Development after the account default is injected. When
	// `environment` is supplied, it must be `"development"`.
	Branch param.Opt[string] `query:"branch,omitzero" json:"-"`
	// The environment slug. When omitted, the account's default environment is used.
	Environment param.Opt[string] `query:"environment,omitzero" json:"-"`
	// When to send the broadcast. If provided, the broadcast will be scheduled to send
	// at this time. Must be in ISO 8601 UTC format. If not provided, the broadcast
	// will be sent immediately.
	SendAt param.Opt[time.Time] `json:"send_at,omitzero" format:"date-time"`
	paramObj
}

func (r BroadcastSendParams) MarshalJSON() (data []byte, err error) {
	type shadow BroadcastSendParams
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *BroadcastSendParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// URLQuery serializes [BroadcastSendParams]'s query parameters as `url.Values`.
func (r BroadcastSendParams) URLQuery() (v url.Values, err error) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatBrackets,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}

type BroadcastUnarchiveParams struct {
	// The slug of a branch to use. When `environment` is omitted, the branch is
	// resolved from Development after the account default is injected. When
	// `environment` is supplied, it must be `"development"`.
	Branch param.Opt[string] `query:"branch,omitzero" json:"-"`
	// The environment slug. When omitted, the account's default environment is used.
	Environment param.Opt[string] `query:"environment,omitzero" json:"-"`
	paramObj
}

// URLQuery serializes [BroadcastUnarchiveParams]'s query parameters as
// `url.Values`.
func (r BroadcastUnarchiveParams) URLQuery() (v url.Values, err error) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatBrackets,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}

type BroadcastUpsertParams struct {
	// A broadcast request for upserting a broadcast.
	Broadcast BroadcastRequestParam `json:"broadcast,omitzero" api:"required"`
	// Whether to annotate the resource. Only used in the Knock CLI.
	Annotate param.Opt[bool] `query:"annotate,omitzero" json:"-"`
	// The slug of a branch to use. When `environment` is omitted, the branch is
	// resolved from Development after the account default is injected. When
	// `environment` is supplied, it must be `"development"`.
	Branch param.Opt[string] `query:"branch,omitzero" json:"-"`
	// The environment slug. When omitted, the account's default environment is used.
	Environment param.Opt[string] `query:"environment,omitzero" json:"-"`
	paramObj
}

func (r BroadcastUpsertParams) MarshalJSON() (data []byte, err error) {
	type shadow BroadcastUpsertParams
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *BroadcastUpsertParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// URLQuery serializes [BroadcastUpsertParams]'s query parameters as `url.Values`.
func (r BroadcastUpsertParams) URLQuery() (v url.Values, err error) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatBrackets,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}

type BroadcastValidateParams struct {
	// A broadcast request for upserting a broadcast.
	Broadcast BroadcastRequestParam `json:"broadcast,omitzero" api:"required"`
	// The slug of a branch to use. When `environment` is omitted, the branch is
	// resolved from Development after the account default is injected. When
	// `environment` is supplied, it must be `"development"`.
	Branch param.Opt[string] `query:"branch,omitzero" json:"-"`
	// The environment slug. When omitted, the account's default environment is used.
	Environment param.Opt[string] `query:"environment,omitzero" json:"-"`
	paramObj
}

func (r BroadcastValidateParams) MarshalJSON() (data []byte, err error) {
	type shadow BroadcastValidateParams
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *BroadcastValidateParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// URLQuery serializes [BroadcastValidateParams]'s query parameters as
// `url.Values`.
func (r BroadcastValidateParams) URLQuery() (v url.Values, err error) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatBrackets,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}
