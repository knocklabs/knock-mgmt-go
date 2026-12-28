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
	"github.com/knocklabs/knock-mgmt-go/packages/pagination"
	"github.com/knocklabs/knock-mgmt-go/packages/param"
	"github.com/knocklabs/knock-mgmt-go/packages/respjson"
)

// Signing keys are used to sign user tokens for an environment when enhanced
// security mode is enabled.
//
// SigningKeyService contains methods and other services that help with interacting
// with the knock mgmt API.
//
// Note, unlike clients, this service does not read variables from the environment
// automatically. You should not instantiate this service directly, and instead use
// the [NewSigningKeyService] method instead.
type SigningKeyService struct {
	Options []option.RequestOption
}

// NewSigningKeyService generates a new service that applies the given options to
// each request. These options are applied after the parent client's options (if
// there is one), and before any request-specific options.
func NewSigningKeyService(opts ...option.RequestOption) (r SigningKeyService) {
	r = SigningKeyService{}
	r.Options = opts
	return
}

// Creates a signing key for a given environment. By default, Knock generates it,
// and the response includes the `private_key`, which is only returned once. To
// keep the private key out of Knock, generate the key pair yourself and send its
// `public_key`. The response then has no `private_key`. Creating a signing key
// replaces the environment's existing one. User tokens signed with the previous
// private key may stop being accepted, or may keep working for a while. If a
// private key has leaked, contact support to fully revoke it. The new key takes
// effect asynchronously, so tokens signed with it may be rejected for a short time
// after this request returns. The `environment` is required, and signing keys
// can't be created on a branch.
func (r *SigningKeyService) New(ctx context.Context, params SigningKeyNewParams, opts ...option.RequestOption) (res *SigningKey, err error) {
	opts = slices.Concat(r.Options, opts)
	path := "v1/signing_keys"
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, params, &res, opts...)
	return res, err
}

// Returns a paginated list of signing keys for a given environment. An environment
// has at most one signing key. The private key is never included.
func (r *SigningKeyService) List(ctx context.Context, query SigningKeyListParams, opts ...option.RequestOption) (res *pagination.EntriesCursor[SigningKey], err error) {
	var raw *http.Response
	opts = slices.Concat(r.Options, opts)
	opts = append([]option.RequestOption{option.WithResponseInto(&raw)}, opts...)
	path := "v1/signing_keys"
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

// Returns a paginated list of signing keys for a given environment. An environment
// has at most one signing key. The private key is never included.
func (r *SigningKeyService) ListAutoPaging(ctx context.Context, query SigningKeyListParams, opts ...option.RequestOption) *pagination.EntriesCursorAutoPager[SigningKey] {
	return pagination.NewEntriesCursorAutoPager(r.List(ctx, query, opts...))
}

// A signing key for an environment, used to sign user tokens when enhanced
// security mode is enabled.
type SigningKey struct {
	// The unique identifier of the signing key.
	ID string `json:"id" api:"required" format:"uuid"`
	// The timestamp of when the signing key was created.
	CreatedAt time.Time `json:"created_at" api:"required" format:"date-time"`
	// The RSA private key used to sign user tokens, PEM-encoded in PKCS#8 format. Only
	// returned when Knock generates the key, in the response that creates it. Knock
	// does not store it, so it can't be retrieved later.
	PrivateKey string `json:"private_key"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		CreatedAt   respjson.Field
		PrivateKey  respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r SigningKey) RawJSON() string { return r.JSON.raw }
func (r *SigningKey) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type SigningKeyNewParams struct {
	// The slug of the environment to create the signing key in.
	Environment string `query:"environment" api:"required" json:"-"`
	// The public key of a key pair you generated, PEM-encoded with a
	// `BEGIN PUBLIC KEY` header. It must be an RSA key of 2048 to 4096 bits with the
	// public exponent 65537, and it can't already be in use by an environment in your
	// account. Use a separate key pair for each environment, and never reuse one you
	// have replaced, because user tokens signed with it may still be accepted in its
	// previous environment. When omitted, Knock generates the key pair.
	PublicKey param.Opt[string] `json:"public_key,omitzero"`
	paramObj
}

func (r SigningKeyNewParams) MarshalJSON() (data []byte, err error) {
	type shadow SigningKeyNewParams
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *SigningKeyNewParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// URLQuery serializes [SigningKeyNewParams]'s query parameters as `url.Values`.
func (r SigningKeyNewParams) URLQuery() (v url.Values, err error) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatBrackets,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}

type SigningKeyListParams struct {
	// The cursor to fetch entries after.
	After param.Opt[string] `query:"after,omitzero" json:"-"`
	// The cursor to fetch entries before.
	Before param.Opt[string] `query:"before,omitzero" json:"-"`
	// The environment slug. When omitted, the account's default environment is used.
	Environment param.Opt[string] `query:"environment,omitzero" json:"-"`
	// The number of entries to fetch per-page.
	Limit param.Opt[int64] `query:"limit,omitzero" json:"-"`
	paramObj
}

// URLQuery serializes [SigningKeyListParams]'s query parameters as `url.Values`.
func (r SigningKeyListParams) URLQuery() (v url.Values, err error) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatBrackets,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}
