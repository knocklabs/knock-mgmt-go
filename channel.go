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

// ChannelService contains methods and other services that help with interacting
// with the knock mgmt API.
//
// Note, unlike clients, this service does not read variables from the environment
// automatically. You should not instantiate this service directly, and instead use
// the [NewChannelService] method instead.
type ChannelService struct {
	Options []option.RequestOption
}

// NewChannelService generates a new service that applies the given options to each
// request. These options are applied after the parent client's options (if there
// is one), and before any request-specific options.
func NewChannelService(opts ...option.RequestOption) (r ChannelService) {
	r = ChannelService{}
	r.Options = opts
	return
}

// Returns a channel with all environment-specific settings. Secrets in provider
// settings are write-only and return as null, unless they are only a Liquid
// variable (e.g., `{{ vars.api_key }}`). Each environment's `provider_secrets`
// says which secrets are set.
func (r *ChannelService) Get(ctx context.Context, channelKey string, opts ...option.RequestOption) (res *Channel, err error) {
	opts = slices.Concat(r.Options, opts)
	if channelKey == "" {
		err = errors.New("missing required channel_key parameter")
		return nil, err
	}
	path := fmt.Sprintf("v1/channels/%s", channelKey)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, nil, &res, opts...)
	return res, err
}

// Creates or updates a channel by key. Channels are account-wide, so a change to
// the channel's name, description or visibility takes effect in every environment,
// without a commit. On an update, fields that are omitted or null are left
// unchanged, and an empty `description` clears it. The provider is required when
// creating a channel and can't be changed afterward.
//
// `environment_settings` sets the channel's settings per environment, keyed by
// environment slug. An environment that is omitted or null is left unchanged, and
// so is any field omitted from an environment's settings. `conditions: null`
// removes the environment's conditions. Environment settings aren't committed:
// they take effect in that environment, and its branches, as soon as the request
// succeeds. The request needs `channels:manage` in every environment it names. The
// Knock email channel's `from_address` is set by Knock and can't change.
//
// `provider_settings` sets the provider's credentials and options. Fields that are
// omitted or null are left unchanged, and an empty string clears a field. Secrets
// are write-only: reads return them as null, and `provider_secrets` says which are
// set. So a secret that isn't sent keeps its stored value, and the redacted
// placeholder `************` is refused. A secret that is only a Liquid variable,
// such as `{{ vars.api_key }}`, reads back as sent. Fields that Knock sets and
// keeps up to date, such as the Knock email channel's `allowed_emails`, are
// ignored whatever value is sent. Secrets that Knock sets, such as a Slack
// channel's `bot_token`, can only be sent as null. Knock manages the credentials
// of Knock-managed email and Slack channels, so their provider settings can't be
// set; they can be sent back as read, with secrets as null.
//
// The request is all or nothing: when any part is invalid, nothing is saved and
// the errors name the field, such as
// `environment_settings.production.channel_settings.from_address`. Errors never
// include the values sent.
//
// A new channel's provider must be one that `listChannelProviders` returns, other
// than Knock-managed email, which is set up in the dashboard. Otherwise the
// request returns a 422 with the code `provider_unavailable`.
func (r *ChannelService) Update(ctx context.Context, channelKey string, body ChannelUpdateParams, opts ...option.RequestOption) (res *ChannelUpdateResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	if channelKey == "" {
		err = errors.New("missing required channel_key parameter")
		return nil, err
	}
	path := fmt.Sprintf("v1/channels/%s", channelKey)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPut, path, body, &res, opts...)
	return res, err
}

// Returns a paginated list of channels. Note: the list of channels is across the
// entire account, not scoped to an environment.
func (r *ChannelService) List(ctx context.Context, query ChannelListParams, opts ...option.RequestOption) (res *pagination.EntriesCursor[Channel], err error) {
	var raw *http.Response
	opts = slices.Concat(r.Options, opts)
	opts = append([]option.RequestOption{option.WithResponseInto(&raw)}, opts...)
	path := "v1/channels"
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

// Returns a paginated list of channels. Note: the list of channels is across the
// entire account, not scoped to an environment.
func (r *ChannelService) ListAutoPaging(ctx context.Context, query ChannelListParams, opts ...option.RequestOption) *pagination.EntriesCursorAutoPager[Channel] {
	return pagination.NewEntriesCursorAutoPager(r.List(ctx, query, opts...))
}

// Archives (soft deletes) a channel by key. Channels are account-wide, so this
// archives the channel in every environment, and the token needs `channels:manage`
// in every environment. Workflow steps that already use the channel keep working,
// but the channel can't be chosen for new steps. An archived channel can't be
// restored, and its key can't be used for a new channel.
//
// Archiving a Knock-managed email channel also removes its sending domains.
// Archiving a Slack channel managed by the Knock Slack extension clears its
// credentials and detaches it from the extension, which stays installed.
//
// Returns a 422 with the code `channel_in_use` while a channel group includes the
// channel, and with the code `default_guide_channel` for the channel that guides
// send through.
func (r *ChannelService) Delete(ctx context.Context, channelKey string, opts ...option.RequestOption) (err error) {
	opts = slices.Concat(r.Options, opts)
	opts = append([]option.RequestOption{option.WithHeader("Accept", "*/*")}, opts...)
	if channelKey == "" {
		err = errors.New("missing required channel_key parameter")
		return err
	}
	path := fmt.Sprintf("v1/channels/%s", channelKey)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodDelete, path, nil, nil, opts...)
	return err
}

// Returns message and engagement counts for the messages sent through one channel
// in an environment over a time range.
//
// The range defaults to the 14 days before `ending_at`, which defaults to now, and
// can span at most 90 days. Events are counted in whole UTC hours, so the range is
// widened to the start of the hour that `starting_at` falls in and the end of the
// hour that `ending_at` falls in, or now if that's sooner. Ranges are cut to the
// account's data retention window, and the response returns the range that was
// counted.
//
// Message counts are the number of the channel's messages that reached each
// status. Engagement counts are the number of messages that reached each
// engagement status at least once, so a message read twice counts once.
func (r *ChannelService) Analytics(ctx context.Context, channelKey string, query ChannelAnalyticsParams, opts ...option.RequestOption) (res *ChannelAnalyticsResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	if channelKey == "" {
		err = errors.New("missing required channel_key parameter")
		return nil, err
	}
	path := fmt.Sprintf("v1/channels/%s/analytics", channelKey)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, query, &res, opts...)
	return res, err
}

// Validates a channel payload without saving it. Takes the same payload and checks
// the same permissions as `upsertChannel`, including every environment in
// `environment_settings`, and returns the channel as it would be saved. For a
// channel that doesn't exist yet, the `id` and timestamps in the response are
// placeholders: nothing is saved, and the channel gets new values when it's
// created.
func (r *ChannelService) Validate(ctx context.Context, channelKey string, body ChannelValidateParams, opts ...option.RequestOption) (res *ChannelValidateResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	if channelKey == "" {
		err = errors.New("missing required channel_key parameter")
		return nil, err
	}
	path := fmt.Sprintf("v1/channels/%s/validate", channelKey)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPut, path, body, &res, opts...)
	return res, err
}

// A configured channel, which is a way to route messages to a provider.
type Channel struct {
	// The unique identifier for the channel.
	ID string `json:"id" api:"required"`
	// The timestamp of when the channel was created.
	CreatedAt time.Time `json:"created_at" api:"required" format:"date-time"`
	// Unique identifier for the channel within a project (immutable once created).
	Key string `json:"key" api:"required"`
	// The human-readable name of the channel.
	Name string `json:"name" api:"required"`
	// The ID of the provider that this channel uses to deliver messages. Learn more
	// about the providers available
	// [in our documentation](https://docs.knock.app/integrations/overview).
	Provider string `json:"provider" api:"required"`
	// The type of channel, determining what kind of messages it can send.
	//
	// Any of "email", "in_app", "in_app_feed", "in_app_guide", "sms", "push", "chat",
	// "http".
	Type ChannelType `json:"type" api:"required"`
	// The timestamp of when the channel was last updated.
	UpdatedAt time.Time `json:"updated_at" api:"required" format:"date-time"`
	// The timestamp of when the channel was deleted.
	ArchivedAt time.Time `json:"archived_at" api:"nullable" format:"date-time"`
	// Optional URL to a custom icon for the channel. Only used for display purposes in
	// the dashboard.
	CustomIconURL string `json:"custom_icon_url" api:"nullable"`
	// Optional description of the channel's purpose or usage.
	Description string `json:"description" api:"nullable"`
	// Per-environment settings for this channel, keyed by environment slug (e.g.,
	// 'development', 'production'). Only included when requested via the `include`
	// parameter or when retrieving a single channel.
	EnvironmentSettings map[string]ChannelEnvironmentSettings `json:"environment_settings" api:"nullable"`
	// Whether the channel was created by a user or is managed by Knock (`system`).
	//
	// Any of "user", "system".
	Visibility ChannelVisibility `json:"visibility"`
	// The resources where this channel is visible as a step destination (e.g.
	// workflow, broadcast).
	//
	// Any of "workflow", "broadcast".
	VisibleIn []string `json:"visible_in"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID                  respjson.Field
		CreatedAt           respjson.Field
		Key                 respjson.Field
		Name                respjson.Field
		Provider            respjson.Field
		Type                respjson.Field
		UpdatedAt           respjson.Field
		ArchivedAt          respjson.Field
		CustomIconURL       respjson.Field
		Description         respjson.Field
		EnvironmentSettings respjson.Field
		Visibility          respjson.Field
		VisibleIn           respjson.Field
		ExtraFields         map[string]respjson.Field
		raw                 string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r Channel) RawJSON() string { return r.JSON.raw }
func (r *Channel) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The type of channel, determining what kind of messages it can send.
type ChannelType string

const (
	ChannelTypeEmail      ChannelType = "email"
	ChannelTypeInApp      ChannelType = "in_app"
	ChannelTypeInAppFeed  ChannelType = "in_app_feed"
	ChannelTypeInAppGuide ChannelType = "in_app_guide"
	ChannelTypeSMS        ChannelType = "sms"
	ChannelTypePush       ChannelType = "push"
	ChannelTypeChat       ChannelType = "chat"
	ChannelTypeHTTP       ChannelType = "http"
)

// Whether the channel was created by a user or is managed by Knock (`system`).
type ChannelVisibility string

const (
	ChannelVisibilityUser   ChannelVisibility = "user"
	ChannelVisibilitySystem ChannelVisibility = "system"
)

// Environment-specific settings for a channel.
type ChannelEnvironmentSettings struct {
	// The unique identifier for these environment settings.
	ID string `json:"id" api:"required" format:"uuid"`
	// Whether the channel is in sandbox mode for this environment. Sandbox mode may
	// prevent actual message delivery.
	IsSandbox bool `json:"is_sandbox" api:"required"`
	// Whether the channel configuration is valid and ready to send messages in this
	// environment.
	IsValid bool `json:"is_valid" api:"required"`
	// Channel-type-specific settings (e.g., from_address for email). Structure varies
	// by channel type.
	ChannelSettings map[string]any `json:"channel_settings" api:"nullable"`
	// A group of conditions to be evaluated.
	Conditions ConditionGroupUnion `json:"conditions" api:"nullable"`
	// Whether each of the provider's secrets is set, keyed by the secret's field in
	// `provider_settings`.
	ProviderSecrets map[string]ChannelEnvironmentSettingsProviderSecret `json:"provider_secrets" api:"nullable"`
	// Provider-specific settings (e.g., API keys, credentials). Structure varies by
	// provider. Secrets are write-only and return as null, unless they are only a
	// Liquid variable such as `{{ vars.api_key }}`.
	ProviderSettings map[string]any `json:"provider_settings" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID               respjson.Field
		IsSandbox        respjson.Field
		IsValid          respjson.Field
		ChannelSettings  respjson.Field
		Conditions       respjson.Field
		ProviderSecrets  respjson.Field
		ProviderSettings respjson.Field
		ExtraFields      map[string]respjson.Field
		raw              string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ChannelEnvironmentSettings) RawJSON() string { return r.JSON.raw }
func (r *ChannelEnvironmentSettings) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type ChannelEnvironmentSettingsProviderSecret struct {
	// Whether the secret has a value.
	Set bool `json:"set" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Set         respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ChannelEnvironmentSettingsProviderSecret) RawJSON() string { return r.JSON.raw }
func (r *ChannelEnvironmentSettingsProviderSecret) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// A request to create or update a channel.
type ChannelRequestParam struct {
	// An optional description of the channel's purpose or usage. When omitted or null
	// on an update, the existing description is kept. An empty string clears it.
	Description param.Opt[string] `json:"description,omitzero"`
	// The human-readable name of the channel. Required when creating a channel. When
	// omitted or null on an update, the existing name is kept.
	Name param.Opt[string] `json:"name,omitzero"`
	// The ID of the provider that this channel uses to deliver messages, such as
	// `email_sendgrid`. Required when creating a channel, and it can't be changed
	// afterward. List the providers with `listChannelProviders`.
	Provider param.Opt[string] `json:"provider,omitzero"`
	// Per-environment settings for the channel, keyed by root environment slug. An
	// environment that is omitted or null is left unchanged.
	EnvironmentSettings map[string]ChannelRequestEnvironmentSettingParam `json:"environment_settings,omitzero"`
	// The resources where this channel is visible as a step destination. Defaults to
	// both when creating a channel. When omitted or null on an update, the existing
	// value is kept.
	//
	// Any of "workflow", "broadcast".
	VisibleIn []string `json:"visible_in,omitzero"`
	paramObj
}

func (r ChannelRequestParam) MarshalJSON() (data []byte, err error) {
	type shadow ChannelRequestParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *ChannelRequestParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// A channel's settings in one environment. Fields that are omitted are left
// unchanged.
type ChannelRequestEnvironmentSettingParam struct {
	// Whether the channel is in sandbox mode in this environment. Sandbox mode doesn't
	// send messages to the provider.
	IsSandbox param.Opt[bool] `json:"is_sandbox,omitzero"`
	// Settings for the channel's type, such as `from_address` for an email channel.
	// Fields that are omitted are left unchanged.
	ChannelSettings map[string]any `json:"channel_settings,omitzero"`
	// A group of conditions to be evaluated.
	Conditions ConditionGroupUnionParam `json:"conditions,omitzero"`
	// The provider's credentials and options, such as `api_key`. Fields that are
	// omitted or null are left unchanged, and an empty string clears one. Secrets are
	// write-only, so a secret that isn't sent keeps its stored value. The redacted
	// placeholder `************` is refused. Knock-managed email and Slack channels
	// refuse provider settings.
	ProviderSettings map[string]any `json:"provider_settings,omitzero"`
	paramObj
}

func (r ChannelRequestEnvironmentSettingParam) MarshalJSON() (data []byte, err error) {
	type shadow ChannelRequestEnvironmentSettingParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *ChannelRequestEnvironmentSettingParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Chat channel settings. Only used as configuration as part of a workflow channel
// step.
type ChatChannelSettings struct {
	// Whether to resolve chat provider user IDs using a Knock user's email address.
	// Only relevant for Slack channels for the time being.
	EmailBasedUserIDResolution bool `json:"email_based_user_id_resolution"`
	// Whether to track link clicks on chat notifications.
	LinkTracking bool `json:"link_tracking"`
	// Whether tracked chat links should use compact short URLs instead of long tracked
	// links. Only applied when link tracking is enabled. Not used by WhatsApp, which
	// already uses short links.
	LinkTrackingUsesShortLinks bool `json:"link_tracking_uses_short_links"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		EmailBasedUserIDResolution respjson.Field
		LinkTracking               respjson.Field
		LinkTrackingUsesShortLinks respjson.Field
		ExtraFields                map[string]respjson.Field
		raw                        string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ChatChannelSettings) RawJSON() string { return r.JSON.raw }
func (r *ChatChannelSettings) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// ToParam converts this ChatChannelSettings to a ChatChannelSettingsParam.
//
// Warning: the fields of the param type will not be present. ToParam should only
// be used at the last possible moment before sending a request. Test for this with
// ChatChannelSettingsParam.Overrides()
func (r ChatChannelSettings) ToParam() ChatChannelSettingsParam {
	return param.Override[ChatChannelSettingsParam](json.RawMessage(r.RawJSON()))
}

// Chat channel settings. Only used as configuration as part of a workflow channel
// step.
type ChatChannelSettingsParam struct {
	// Whether to resolve chat provider user IDs using a Knock user's email address.
	// Only relevant for Slack channels for the time being.
	EmailBasedUserIDResolution param.Opt[bool] `json:"email_based_user_id_resolution,omitzero"`
	// Whether to track link clicks on chat notifications.
	LinkTracking param.Opt[bool] `json:"link_tracking,omitzero"`
	// Whether tracked chat links should use compact short URLs instead of long tracked
	// links. Only applied when link tracking is enabled. Not used by WhatsApp, which
	// already uses short links.
	LinkTrackingUsesShortLinks param.Opt[bool] `json:"link_tracking_uses_short_links,omitzero"`
	paramObj
}

func (r ChatChannelSettingsParam) MarshalJSON() (data []byte, err error) {
	type shadow ChatChannelSettingsParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *ChatChannelSettingsParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Email channel settings. Only used as configuration as part of a workflow channel
// step.
type EmailChannelSettings struct {
	// The BCC address on email notifications. Supports liquid.
	BccAddress string `json:"bcc_address" api:"nullable"`
	// The CC address on email notifications. Supports liquid.
	CcAddress string `json:"cc_address" api:"nullable"`
	// Whether Knock inlines CSS styles into HTML elements for better email client
	// compatibility. Defaults to `true`.
	CssInliningEnabled bool `json:"css_inlining_enabled"`
	// The email address from which this channel will send. Supports liquid.
	FromAddress string `json:"from_address" api:"nullable"`
	// The name from which this channel will send. Supports liquid.
	FromName string `json:"from_name" api:"nullable"`
	// A JSON template for any custom overrides to merge into the API payload that is
	// sent to the email provider. Supports liquid.
	JsonOverrides string `json:"json_overrides" api:"nullable"`
	// Whether to track link clicks on email notifications.
	LinkTracking bool `json:"link_tracking"`
	// Whether to track opens on email notifications.
	OpenTracking bool `json:"open_tracking"`
	// The Reply-to address on email notifications. Supports liquid.
	ReplyToAddress string `json:"reply_to_address" api:"nullable"`
	// The email address to which this channel will send. Defaults to
	// `recipient.email`. Supports liquid.
	ToAddress string `json:"to_address"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		BccAddress         respjson.Field
		CcAddress          respjson.Field
		CssInliningEnabled respjson.Field
		FromAddress        respjson.Field
		FromName           respjson.Field
		JsonOverrides      respjson.Field
		LinkTracking       respjson.Field
		OpenTracking       respjson.Field
		ReplyToAddress     respjson.Field
		ToAddress          respjson.Field
		ExtraFields        map[string]respjson.Field
		raw                string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r EmailChannelSettings) RawJSON() string { return r.JSON.raw }
func (r *EmailChannelSettings) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// ToParam converts this EmailChannelSettings to a EmailChannelSettingsParam.
//
// Warning: the fields of the param type will not be present. ToParam should only
// be used at the last possible moment before sending a request. Test for this with
// EmailChannelSettingsParam.Overrides()
func (r EmailChannelSettings) ToParam() EmailChannelSettingsParam {
	return param.Override[EmailChannelSettingsParam](json.RawMessage(r.RawJSON()))
}

// Email channel settings. Only used as configuration as part of a workflow channel
// step.
type EmailChannelSettingsParam struct {
	// The BCC address on email notifications. Supports liquid.
	BccAddress param.Opt[string] `json:"bcc_address,omitzero"`
	// The CC address on email notifications. Supports liquid.
	CcAddress param.Opt[string] `json:"cc_address,omitzero"`
	// The email address from which this channel will send. Supports liquid.
	FromAddress param.Opt[string] `json:"from_address,omitzero"`
	// The name from which this channel will send. Supports liquid.
	FromName param.Opt[string] `json:"from_name,omitzero"`
	// A JSON template for any custom overrides to merge into the API payload that is
	// sent to the email provider. Supports liquid.
	JsonOverrides param.Opt[string] `json:"json_overrides,omitzero"`
	// The Reply-to address on email notifications. Supports liquid.
	ReplyToAddress param.Opt[string] `json:"reply_to_address,omitzero"`
	// Whether Knock inlines CSS styles into HTML elements for better email client
	// compatibility. Defaults to `true`.
	CssInliningEnabled param.Opt[bool] `json:"css_inlining_enabled,omitzero"`
	// Whether to track link clicks on email notifications.
	LinkTracking param.Opt[bool] `json:"link_tracking,omitzero"`
	// Whether to track opens on email notifications.
	OpenTracking param.Opt[bool] `json:"open_tracking,omitzero"`
	// The email address to which this channel will send. Defaults to
	// `recipient.email`. Supports liquid.
	ToAddress param.Opt[string] `json:"to_address,omitzero"`
	paramObj
}

func (r EmailChannelSettingsParam) MarshalJSON() (data []byte, err error) {
	type shadow EmailChannelSettingsParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *EmailChannelSettingsParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// In-app feed channel settings. Only used as configuration as part of a workflow
// channel step.
type InAppFeedChannelSettings struct {
	// Whether to track link clicks on in-app feed notifications.
	LinkTracking bool `json:"link_tracking"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		LinkTracking respjson.Field
		ExtraFields  map[string]respjson.Field
		raw          string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r InAppFeedChannelSettings) RawJSON() string { return r.JSON.raw }
func (r *InAppFeedChannelSettings) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// ToParam converts this InAppFeedChannelSettings to a
// InAppFeedChannelSettingsParam.
//
// Warning: the fields of the param type will not be present. ToParam should only
// be used at the last possible moment before sending a request. Test for this with
// InAppFeedChannelSettingsParam.Overrides()
func (r InAppFeedChannelSettings) ToParam() InAppFeedChannelSettingsParam {
	return param.Override[InAppFeedChannelSettingsParam](json.RawMessage(r.RawJSON()))
}

// In-app feed channel settings. Only used as configuration as part of a workflow
// channel step.
type InAppFeedChannelSettingsParam struct {
	// Whether to track link clicks on in-app feed notifications.
	LinkTracking param.Opt[bool] `json:"link_tracking,omitzero"`
	paramObj
}

func (r InAppFeedChannelSettingsParam) MarshalJSON() (data []byte, err error) {
	type shadow InAppFeedChannelSettingsParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *InAppFeedChannelSettingsParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Push channel settings. Only used as configuration as part of a workflow channel
// step.
type PushChannelSettings struct {
	// A JSON template for any custom overrides to merge into the API payload that is
	// sent to the push provider. Supports liquid.
	JsonOverrides string `json:"json_overrides" api:"nullable"`
	// Whether to deregister a push-token when a push send hard bounces. This is to
	// prevent the same token from being used for future pushes.
	TokenDeregistration bool `json:"token_deregistration"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		JsonOverrides       respjson.Field
		TokenDeregistration respjson.Field
		ExtraFields         map[string]respjson.Field
		raw                 string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r PushChannelSettings) RawJSON() string { return r.JSON.raw }
func (r *PushChannelSettings) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// ToParam converts this PushChannelSettings to a PushChannelSettingsParam.
//
// Warning: the fields of the param type will not be present. ToParam should only
// be used at the last possible moment before sending a request. Test for this with
// PushChannelSettingsParam.Overrides()
func (r PushChannelSettings) ToParam() PushChannelSettingsParam {
	return param.Override[PushChannelSettingsParam](json.RawMessage(r.RawJSON()))
}

// Push channel settings. Only used as configuration as part of a workflow channel
// step.
type PushChannelSettingsParam struct {
	// A JSON template for any custom overrides to merge into the API payload that is
	// sent to the push provider. Supports liquid.
	JsonOverrides param.Opt[string] `json:"json_overrides,omitzero"`
	// Whether to deregister a push-token when a push send hard bounces. This is to
	// prevent the same token from being used for future pushes.
	TokenDeregistration param.Opt[bool] `json:"token_deregistration,omitzero"`
	paramObj
}

func (r PushChannelSettingsParam) MarshalJSON() (data []byte, err error) {
	type shadow PushChannelSettingsParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *PushChannelSettingsParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// SMS channel settings. Only used as configuration as part of a workflow channel
// step.
type SMSChannelSettings struct {
	// A JSON template for any custom overrides to merge into the API payload that is
	// sent to the SMS provider. Supports liquid.
	JsonOverrides string `json:"json_overrides" api:"nullable"`
	// Whether to track link clicks on SMS notifications.
	LinkTracking bool `json:"link_tracking"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		JsonOverrides respjson.Field
		LinkTracking  respjson.Field
		ExtraFields   map[string]respjson.Field
		raw           string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r SMSChannelSettings) RawJSON() string { return r.JSON.raw }
func (r *SMSChannelSettings) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// ToParam converts this SMSChannelSettings to a SMSChannelSettingsParam.
//
// Warning: the fields of the param type will not be present. ToParam should only
// be used at the last possible moment before sending a request. Test for this with
// SMSChannelSettingsParam.Overrides()
func (r SMSChannelSettings) ToParam() SMSChannelSettingsParam {
	return param.Override[SMSChannelSettingsParam](json.RawMessage(r.RawJSON()))
}

// SMS channel settings. Only used as configuration as part of a workflow channel
// step.
type SMSChannelSettingsParam struct {
	// A JSON template for any custom overrides to merge into the API payload that is
	// sent to the SMS provider. Supports liquid.
	JsonOverrides param.Opt[string] `json:"json_overrides,omitzero"`
	// Whether to track link clicks on SMS notifications.
	LinkTracking param.Opt[bool] `json:"link_tracking,omitzero"`
	paramObj
}

func (r SMSChannelSettingsParam) MarshalJSON() (data []byte, err error) {
	type shadow SMSChannelSettingsParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *SMSChannelSettingsParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Wraps the Channel response under the `channel` key.
type ChannelUpdateResponse struct {
	// A configured channel, which is a way to route messages to a provider.
	Channel Channel `json:"channel" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Channel     respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ChannelUpdateResponse) RawJSON() string { return r.JSON.raw }
func (r *ChannelUpdateResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Message and engagement counts for the messages sent through one channel in an
// environment over a time range.
type ChannelAnalyticsResponse struct {
	// The end of the range that was counted: the end of the hour that the requested
	// end falls in, or now if that's sooner.
	EndingAt time.Time `json:"ending_at" api:"required" format:"date-time"`
	// Engagement with messages.
	Engagement AnalyticsMessageEngagement `json:"engagement" api:"required"`
	// The number of message status events of each kind.
	Messages AnalyticsMessageCounts `json:"messages" api:"required"`
	// The start of the range that was counted, on the hour. Later than the requested
	// start when the account's data retention window cut the range.
	StartingAt time.Time `json:"starting_at" api:"required" format:"date-time"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		EndingAt    respjson.Field
		Engagement  respjson.Field
		Messages    respjson.Field
		StartingAt  respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ChannelAnalyticsResponse) RawJSON() string { return r.JSON.raw }
func (r *ChannelAnalyticsResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Wraps the Channel response under the `channel` key.
type ChannelValidateResponse struct {
	// A configured channel, which is a way to route messages to a provider.
	Channel Channel `json:"channel" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Channel     respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ChannelValidateResponse) RawJSON() string { return r.JSON.raw }
func (r *ChannelValidateResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type ChannelUpdateParams struct {
	// A request to create or update a channel.
	Channel ChannelRequestParam `json:"channel,omitzero" api:"required"`
	paramObj
}

func (r ChannelUpdateParams) MarshalJSON() (data []byte, err error) {
	type shadow ChannelUpdateParams
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *ChannelUpdateParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type ChannelListParams struct {
	// A channel id to filter the results by.
	ID param.Opt[string] `query:"id,omitzero" format:"uuid" json:"-"`
	// The cursor to fetch entries after.
	After param.Opt[string] `query:"after,omitzero" json:"-"`
	// The cursor to fetch entries before.
	Before param.Opt[string] `query:"before,omitzero" json:"-"`
	// The number of entries to fetch per-page.
	Limit param.Opt[int64] `query:"limit,omitzero" json:"-"`
	// Associated resources to include in the response. Accepts `environment_settings`
	// to include per-environment channel configuration.
	//
	// Any of "environment_settings".
	Include []string `query:"include,omitzero" json:"-"`
	paramObj
}

// URLQuery serializes [ChannelListParams]'s query parameters as `url.Values`.
func (r ChannelListParams) URLQuery() (v url.Values, err error) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatBrackets,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}

type ChannelAnalyticsParams struct {
	// The slug of a branch to use. When `environment` is omitted, the branch is
	// resolved from the account's default environment.
	Branch param.Opt[string] `query:"branch,omitzero" json:"-"`
	// The end of the range, as an RFC 3339 timestamp. Defaults to now.
	EndingAt param.Opt[time.Time] `query:"ending_at,omitzero" format:"date-time" json:"-"`
	// The environment slug. When omitted, the account's default environment is used.
	Environment param.Opt[string] `query:"environment,omitzero" json:"-"`
	// The start of the range, as an RFC 3339 timestamp. Defaults to the start of the
	// UTC day 14 days before `ending_at`.
	StartingAt param.Opt[time.Time] `query:"starting_at,omitzero" format:"date-time" json:"-"`
	paramObj
}

// URLQuery serializes [ChannelAnalyticsParams]'s query parameters as `url.Values`.
func (r ChannelAnalyticsParams) URLQuery() (v url.Values, err error) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatBrackets,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}

type ChannelValidateParams struct {
	// A request to create or update a channel.
	Channel ChannelRequestParam `json:"channel,omitzero" api:"required"`
	paramObj
}

func (r ChannelValidateParams) MarshalJSON() (data []byte, err error) {
	type shadow ChannelValidateParams
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *ChannelValidateParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}
