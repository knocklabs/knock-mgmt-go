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

// Domains are custom hostnames an account uses in place of Knock's, such as for
// the hosted preference center.
//
// DomainService contains methods and other services that help with interacting
// with the knock mgmt API.
//
// Note, unlike clients, this service does not read variables from the environment
// automatically. You should not instantiate this service directly, and instead use
// the [NewDomainService] method instead.
type DomainService struct {
	Options []option.RequestOption
}

// NewDomainService generates a new service that applies the given options to each
// request. These options are applied after the parent client's options (if there
// is one), and before any request-specific options.
func NewDomainService(opts ...option.RequestOption) (r DomainService) {
	r = DomainService{}
	r.Options = opts
	return
}

// Returns a custom domain by its hostname.
func (r *DomainService) Get(ctx context.Context, hostname string, opts ...option.RequestOption) (res *Domain, err error) {
	opts = slices.Concat(r.Options, opts)
	if hostname == "" {
		err = errors.New("missing required hostname parameter")
		return nil, err
	}
	path := fmt.Sprintf("v1/domains/%s", hostname)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, nil, &res, opts...)
	return res, err
}

// Creates a domain with this hostname, or updates the existing one. `type` is
// required when creating and can't change afterwards. Fields left out are
// unchanged.
//
// A domain's environments, and a tracking link domain's `link_types`, can only
// change once it is verified; sending different ones before then returns a 422
// with the code `domain_not_verified`. Sending the current values is a no-op, so a
// domain read with GET can always be sent back unchanged.
func (r *DomainService) Update(ctx context.Context, hostname string, body DomainUpdateParams, opts ...option.RequestOption) (res *DomainUpdateResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	if hostname == "" {
		err = errors.New("missing required hostname parameter")
		return nil, err
	}
	path := fmt.Sprintf("v1/domains/%s", hostname)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPut, path, body, &res, opts...)
	return res, err
}

// Returns a paginated list of the account's custom domains, newest first.
func (r *DomainService) List(ctx context.Context, query DomainListParams, opts ...option.RequestOption) (res *pagination.EntriesCursor[Domain], err error) {
	var raw *http.Response
	opts = slices.Concat(r.Options, opts)
	opts = append([]option.RequestOption{option.WithResponseInto(&raw)}, opts...)
	path := "v1/domains"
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

// Returns a paginated list of the account's custom domains, newest first.
func (r *DomainService) ListAutoPaging(ctx context.Context, query DomainListParams, opts ...option.RequestOption) *pagination.EntriesCursorAutoPager[Domain] {
	return pagination.NewEntriesCursorAutoPager(r.List(ctx, query, opts...))
}

// Deletes a domain. A preference center domain that is active in any environment
// returns a 422 with the code `domain_in_use`; set its `environments` to an empty
// list first. That only clears this project's environments, so a domain still
// active in another project of the account stays in use until it's removed there
// too. A tracking link domain can be deleted at any time.
func (r *DomainService) Delete(ctx context.Context, hostname string, opts ...option.RequestOption) (err error) {
	opts = slices.Concat(r.Options, opts)
	opts = append([]option.RequestOption{option.WithHeader("Accept", "*/*")}, opts...)
	if hostname == "" {
		err = errors.New("missing required hostname parameter")
		return err
	}
	path := fmt.Sprintf("v1/domains/%s", hostname)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodDelete, path, nil, nil, opts...)
	return err
}

// Starts checking the domain's DNS records and returns it with the status
// `pending`. Poll the domain until its status is `verified` or `failed`. A domain
// that is already pending or verified is returned unchanged.
func (r *DomainService) Verify(ctx context.Context, hostname string, opts ...option.RequestOption) (res *DomainVerifyResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	if hostname == "" {
		err = errors.New("missing required hostname parameter")
		return nil, err
	}
	path := fmt.Sprintf("v1/domains/%s/verify", hostname)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPut, path, nil, &res, opts...)
	return res, err
}

// A custom domain on the account. Every type has the same fields; a field the type
// doesn't use is null.
type Domain struct {
	// The timestamp of when the domain was created.
	CreatedAt time.Time `json:"created_at" api:"required" format:"date-time"`
	// The DNS records to publish so the domain can be verified.
	DNSRecords []DomainDNSRecord `json:"dns_records" api:"required"`
	// The domain's hostname, which identifies it within the account.
	Domain string `json:"domain" api:"required"`
	// The slugs of the environments in this project the domain is active in. Only
	// verified domains can be active.
	Environments []string `json:"environments" api:"required"`
	// For a tracking link domain, the kinds of tracking it serves. Null for other
	// types.
	//
	// Any of "longlink", "shortlink", "tracking_pixel".
	LinkTypes []string `json:"link_types" api:"required"`
	// Where the domain is in verification. `pending` while Knock checks its DNS
	// records.
	//
	// Any of "not_started", "pending", "verified", "failed".
	Status DomainStatus `json:"status" api:"required"`
	// Why the last verification failed, if it did.
	StatusReason string `json:"status_reason" api:"required"`
	// What the domain is used for. `preference_center` serves the Knock-hosted
	// preference center; `tracking_link` serves tracked links and open pixels in
	// messages.
	//
	// Any of "preference_center", "tracking_link".
	Type DomainType `json:"type" api:"required"`
	// The timestamp of when the domain was last updated.
	UpdatedAt time.Time `json:"updated_at" api:"required" format:"date-time"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		CreatedAt    respjson.Field
		DNSRecords   respjson.Field
		Domain       respjson.Field
		Environments respjson.Field
		LinkTypes    respjson.Field
		Status       respjson.Field
		StatusReason respjson.Field
		Type         respjson.Field
		UpdatedAt    respjson.Field
		ExtraFields  map[string]respjson.Field
		raw          string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r Domain) RawJSON() string { return r.JSON.raw }
func (r *Domain) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// A DNS record to publish for a custom domain.
type DomainDNSRecord struct {
	// The fully qualified record name.
	Name string `json:"name" api:"required"`
	// The record type, such as `CNAME`.
	Type string `json:"type" api:"required"`
	// The record's value.
	Value string `json:"value" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Name        respjson.Field
		Type        respjson.Field
		Value       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r DomainDNSRecord) RawJSON() string { return r.JSON.raw }
func (r *DomainDNSRecord) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Where the domain is in verification. `pending` while Knock checks its DNS
// records.
type DomainStatus string

const (
	DomainStatusNotStarted DomainStatus = "not_started"
	DomainStatusPending    DomainStatus = "pending"
	DomainStatusVerified   DomainStatus = "verified"
	DomainStatusFailed     DomainStatus = "failed"
)

// What the domain is used for. `preference_center` serves the Knock-hosted
// preference center; `tracking_link` serves tracked links and open pixels in
// messages.
type DomainType string

const (
	DomainTypePreferenceCenter DomainType = "preference_center"
	DomainTypeTrackingLink     DomainType = "tracking_link"
)

// Wraps the Domain response under the `domain` key.
type DomainUpdateResponse struct {
	// A custom domain on the account. Every type has the same fields; a field the type
	// doesn't use is null.
	Domain Domain `json:"domain" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Domain      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r DomainUpdateResponse) RawJSON() string { return r.JSON.raw }
func (r *DomainUpdateResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Wraps the Domain response under the `domain` key.
type DomainVerifyResponse struct {
	// A custom domain on the account. Every type has the same fields; a field the type
	// doesn't use is null.
	Domain Domain `json:"domain" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Domain      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r DomainVerifyResponse) RawJSON() string { return r.JSON.raw }
func (r *DomainVerifyResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type DomainUpdateParams struct {
	// A request to create or update a domain. The fields it takes depend on `type`,
	// which is optional on updates, so an update can match more than one schema.
	Domain DomainUpdateParamsDomainUnion `json:"domain,omitzero" api:"required"`
	paramObj
}

func (r DomainUpdateParams) MarshalJSON() (data []byte, err error) {
	type shadow DomainUpdateParams
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *DomainUpdateParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Only one field can be non-zero.
//
// Use [param.IsOmitted] to confirm if a field is set.
type DomainUpdateParamsDomainUnion struct {
	OfPreferenceCenterDomainRequest *DomainUpdateParamsDomainPreferenceCenterDomainRequest `json:",omitzero,inline"`
	OfTrackingLinkDomainRequest     *DomainUpdateParamsDomainTrackingLinkDomainRequest     `json:",omitzero,inline"`
	paramUnion
}

func (u DomainUpdateParamsDomainUnion) MarshalJSON() ([]byte, error) {
	return param.MarshalUnion(u, u.OfPreferenceCenterDomainRequest, u.OfTrackingLinkDomainRequest)
}
func (u *DomainUpdateParamsDomainUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, u)
}

func (u *DomainUpdateParamsDomainUnion) asAny() any {
	if !param.IsOmitted(u.OfPreferenceCenterDomainRequest) {
		return u.OfPreferenceCenterDomainRequest
	} else if !param.IsOmitted(u.OfTrackingLinkDomainRequest) {
		return u.OfTrackingLinkDomainRequest
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u DomainUpdateParamsDomainUnion) GetLinkTypes() []string {
	if vt := u.OfTrackingLinkDomainRequest; vt != nil {
		return vt.LinkTypes
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u DomainUpdateParamsDomainUnion) GetType() *string {
	if vt := u.OfPreferenceCenterDomainRequest; vt != nil {
		return (*string)(&vt.Type)
	} else if vt := u.OfTrackingLinkDomainRequest; vt != nil {
		return (*string)(&vt.Type)
	}
	return nil
}

// Returns a pointer to the underlying variant's Environments property, if present.
func (u DomainUpdateParamsDomainUnion) GetEnvironments() []string {
	if vt := u.OfPreferenceCenterDomainRequest; vt != nil {
		return vt.Environments
	} else if vt := u.OfTrackingLinkDomainRequest; vt != nil {
		return vt.Environments
	}
	return nil
}

// A request to create or update a preference center domain.
type DomainUpdateParamsDomainPreferenceCenterDomainRequest struct {
	// The slugs of the environments in this project to activate the domain in,
	// replacing the current ones. Omit to leave them unchanged. Only a verified domain
	// can change environments. Activating a domain in an environment moves it from the
	// domain that had it.
	Environments []string `json:"environments,omitzero"`
	// Required when creating the domain. Can't be changed afterwards.
	//
	// Any of "preference_center".
	Type string `json:"type,omitzero"`
	paramObj
}

func (r DomainUpdateParamsDomainPreferenceCenterDomainRequest) MarshalJSON() (data []byte, err error) {
	type shadow DomainUpdateParamsDomainPreferenceCenterDomainRequest
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *DomainUpdateParamsDomainPreferenceCenterDomainRequest) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func init() {
	apijson.RegisterFieldValidator[DomainUpdateParamsDomainPreferenceCenterDomainRequest](
		"type", "preference_center",
	)
}

// A request to create or update a tracking link domain.
type DomainUpdateParamsDomainTrackingLinkDomainRequest struct {
	// The slugs of the environments in this project to use the domain in, replacing
	// the current ones. Omit to leave them unchanged. Only a verified domain can
	// change environments. Only one is used when verified domains overlap, so avoid
	// assigning the same link type and environment to more than one.
	Environments []string `json:"environments,omitzero"`
	// The kinds of tracking the domain serves, replacing the current ones. Omit to
	// leave them unchanged. Can be set on create, then changed only once the domain is
	// verified. Only one is used when verified domains overlap, so avoid assigning the
	// same link type and environment to more than one.
	//
	// Any of "longlink", "shortlink", "tracking_pixel".
	LinkTypes []string `json:"link_types,omitzero"`
	// Required when creating the domain. Can't be changed afterwards.
	//
	// Any of "tracking_link".
	Type string `json:"type,omitzero"`
	paramObj
}

func (r DomainUpdateParamsDomainTrackingLinkDomainRequest) MarshalJSON() (data []byte, err error) {
	type shadow DomainUpdateParamsDomainTrackingLinkDomainRequest
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *DomainUpdateParamsDomainTrackingLinkDomainRequest) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func init() {
	apijson.RegisterFieldValidator[DomainUpdateParamsDomainTrackingLinkDomainRequest](
		"type", "tracking_link",
	)
}

type DomainListParams struct {
	// The cursor to fetch entries after.
	After param.Opt[string] `query:"after,omitzero" json:"-"`
	// The cursor to fetch entries before.
	Before param.Opt[string] `query:"before,omitzero" json:"-"`
	// The number of entries to fetch per-page.
	Limit param.Opt[int64] `query:"limit,omitzero" json:"-"`
	// Only return domains of this type.
	//
	// Any of "preference_center", "tracking_link".
	Type DomainListParamsType `query:"type,omitzero" json:"-"`
	paramObj
}

// URLQuery serializes [DomainListParams]'s query parameters as `url.Values`.
func (r DomainListParams) URLQuery() (v url.Values, err error) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatBrackets,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}

// Only return domains of this type.
type DomainListParamsType string

const (
	DomainListParamsTypePreferenceCenter DomainListParamsType = "preference_center"
	DomainListParamsTypeTrackingLink     DomainListParamsType = "tracking_link"
)
