// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package knockmapi

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"slices"

	"github.com/knocklabs/knock-mgmt-go/internal/apijson"
	"github.com/knocklabs/knock-mgmt-go/internal/requestconfig"
	"github.com/knocklabs/knock-mgmt-go/option"
	"github.com/knocklabs/knock-mgmt-go/packages/respjson"
)

// ChannelProviderService contains methods and other services that help with
// interacting with the knock mgmt API.
//
// Note, unlike clients, this service does not read variables from the environment
// automatically. You should not instantiate this service directly, and instead use
// the [NewChannelProviderService] method instead.
type ChannelProviderService struct {
	Options []option.RequestOption
}

// NewChannelProviderService generates a new service that applies the given options
// to each request. These options are applied after the parent client's options (if
// there is one), and before any request-specific options.
func NewChannelProviderService(opts ...option.RequestOption) (r ChannelProviderService) {
	r = ChannelProviderService{}
	r.Options = opts
	return
}

// Returns a channel provider with the settings it takes. This includes providers
// that existing channels use but new channels can't, which `listChannelProviders`
// leaves out. Settings marked `secret` are write-only: a channel's secret values
// are never returned.
//
// Returns a 404 when no provider has the id, or when the provider isn't enabled
// for the account.
func (r *ChannelProviderService) Get(ctx context.Context, providerID string, opts ...option.RequestOption) (res *ChannelProvider, err error) {
	opts = slices.Concat(r.Options, opts)
	if providerID == "" {
		err = errors.New("missing required provider_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("v1/channel_providers/%s", providerID)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, nil, &res, opts...)
	return res, err
}

// Returns the providers available for creating channels, with the settings each
// provider takes. Providers that existing channels use but new channels can't are
// left out; get them with `getChannelProvider`. Settings marked `secret` are
// write-only: a channel's secret values are never returned.
//
// Some providers require more settings depending on another setting's value, such
// as the certificate or token fields for APNs' `auth_scheme`. Those are checked
// when the channel's settings are saved.
func (r *ChannelProviderService) List(ctx context.Context, opts ...option.RequestOption) (res *ChannelProviderListResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	path := "v1/channel_providers"
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, nil, &res, opts...)
	return res, err
}

// A channel provider, with the settings it takes.
type ChannelProvider struct {
	// The provider's id, used as a channel's `provider`.
	ID string `json:"id" api:"required"`
	// The type of channel the provider sends messages through.
	//
	// Any of "email", "in_app", "in_app_feed", "in_app_guide", "sms", "push", "chat",
	// "http".
	ChannelType ChannelProviderChannelType `json:"channel_type" api:"required"`
	// The provider's display name.
	Name string `json:"name" api:"required"`
	// The settings the provider takes in a channel's environment settings.
	Settings []ChannelProviderSetting `json:"settings" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		ChannelType respjson.Field
		Name        respjson.Field
		Settings    respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ChannelProvider) RawJSON() string { return r.JSON.raw }
func (r *ChannelProvider) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The type of channel the provider sends messages through.
type ChannelProviderChannelType string

const (
	ChannelProviderChannelTypeEmail      ChannelProviderChannelType = "email"
	ChannelProviderChannelTypeInApp      ChannelProviderChannelType = "in_app"
	ChannelProviderChannelTypeInAppFeed  ChannelProviderChannelType = "in_app_feed"
	ChannelProviderChannelTypeInAppGuide ChannelProviderChannelType = "in_app_guide"
	ChannelProviderChannelTypeSMS        ChannelProviderChannelType = "sms"
	ChannelProviderChannelTypePush       ChannelProviderChannelType = "push"
	ChannelProviderChannelTypeChat       ChannelProviderChannelType = "chat"
	ChannelProviderChannelTypeHTTP       ChannelProviderChannelType = "http"
)

// A setting a channel provider takes in a channel's environment settings.
type ChannelProviderSetting struct {
	// The value the setting takes when a channel doesn't set it, or null when it has
	// no default.
	Default any `json:"default" api:"required"`
	// The values the setting accepts, or null when it accepts any value.
	Enum []string `json:"enum" api:"required"`
	// The setting's key in a channel's provider settings.
	Name string `json:"name" api:"required"`
	// Whether the provider always requires the setting.
	Required bool `json:"required" api:"required"`
	// Whether the setting is a secret. Secret values are write-only and never
	// returned.
	Secret bool `json:"secret" api:"required"`
	// The JSON type of the setting's value.
	//
	// Any of "string", "boolean", "integer", "number", "object", "array".
	Type string `json:"type" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Default     respjson.Field
		Enum        respjson.Field
		Name        respjson.Field
		Required    respjson.Field
		Secret      respjson.Field
		Type        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ChannelProviderSetting) RawJSON() string { return r.JSON.raw }
func (r *ChannelProviderSetting) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Channel providers available for creating channels.
type ChannelProviderListResponse struct {
	// Channel providers.
	Entries []ChannelProvider `json:"entries" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Entries     respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ChannelProviderListResponse) RawJSON() string { return r.JSON.raw }
func (r *ChannelProviderListResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}
