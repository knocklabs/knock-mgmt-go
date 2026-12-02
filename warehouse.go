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

// Warehouses are the databases in your data warehouse that Knock reads from.
//
// WarehouseService contains methods and other services that help with interacting
// with the knock mgmt API.
//
// Note, unlike clients, this service does not read variables from the environment
// automatically. You should not instantiate this service directly, and instead use
// the [NewWarehouseService] method instead.
type WarehouseService struct {
	Options []option.RequestOption
}

// NewWarehouseService generates a new service that applies the given options to
// each request. These options are applied after the parent client's options (if
// there is one), and before any request-specific options.
func NewWarehouseService(opts ...option.RequestOption) (r WarehouseService) {
	r = WarehouseService{}
	r.Options = opts
	return
}

// Retrieve a warehouse by its key.
func (r *WarehouseService) Get(ctx context.Context, warehouseKey string, query WarehouseGetParams, opts ...option.RequestOption) (res *Warehouse, err error) {
	opts = slices.Concat(r.Options, opts)
	if warehouseKey == "" {
		err = errors.New("missing required warehouse_key parameter")
		return nil, err
	}
	path := fmt.Sprintf("v1/warehouses/%s", warehouseKey)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, query, &res, opts...)
	return res, err
}

// Creates a warehouse, or updates its name or connection if it exists. A warehouse
// belongs to the project and is shared by every environment. Its `type` can't
// change after it's created. Connection fields left out keep their current values.
//
// A Postgres `password` or a Databricks `client_secret` is write-only: Knock
// passes it to the warehouse service and never stores or returns it. Send it again
// with any change to the connection. A save with a secret tests the connection
// before returning. Otherwise, the connection is tested in the background. Either
// way, check `connection_status` for the result, since a failed connection still
// saves.
//
// Requires permission to manage extensions. On an account that restricts
// production changes, a warehouse a production sync reads from can't be changed
// through the API.
func (r *WarehouseService) Update(ctx context.Context, warehouseKey string, params WarehouseUpdateParams, opts ...option.RequestOption) (res *WarehouseUpdateResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	if warehouseKey == "" {
		err = errors.New("missing required warehouse_key parameter")
		return nil, err
	}
	path := fmt.Sprintf("v1/warehouses/%s", warehouseKey)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPut, path, params, &res, opts...)
	return res, err
}

// Returns a paginated list of the project's warehouses. Warehouses are shared by
// every environment.
func (r *WarehouseService) List(ctx context.Context, query WarehouseListParams, opts ...option.RequestOption) (res *pagination.EntriesCursor[Warehouse], err error) {
	var raw *http.Response
	opts = slices.Concat(r.Options, opts)
	opts = append([]option.RequestOption{option.WithResponseInto(&raw)}, opts...)
	path := "v1/warehouses"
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

// Returns a paginated list of the project's warehouses. Warehouses are shared by
// every environment.
func (r *WarehouseService) ListAutoPaging(ctx context.Context, query WarehouseListParams, opts ...option.RequestOption) *pagination.EntriesCursorAutoPager[Warehouse] {
	return pagination.NewEntriesCursorAutoPager(r.List(ctx, query, opts...))
}

// Archives a warehouse and removes its connection, so its key can be used again.
// Refused while a sync in any environment uses the warehouse, so archive those
// syncs first. Archiving can't be undone.
//
// Requires permission to manage extensions.
func (r *WarehouseService) Delete(ctx context.Context, warehouseKey string, body WarehouseDeleteParams, opts ...option.RequestOption) (res *WarehouseDeleteResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	if warehouseKey == "" {
		err = errors.New("missing required warehouse_key parameter")
		return nil, err
	}
	path := fmt.Sprintf("v1/warehouses/%s", warehouseKey)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodDelete, path, body, &res, opts...)
	return res, err
}

// Tests the warehouse's connection now, such as after installing its public key in
// the warehouse. Returns the warehouse with the result in `connection_status`,
// `connection_error`, and `last_tested_at`. A Postgres or Databricks connection
// whose last save failed needs its secret again, so upsert it instead.
func (r *WarehouseService) Test(ctx context.Context, warehouseKey string, body WarehouseTestParams, opts ...option.RequestOption) (res *WarehouseTestResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	if warehouseKey == "" {
		err = errors.New("missing required warehouse_key parameter")
		return nil, err
	}
	path := fmt.Sprintf("v1/warehouses/%s/test", warehouseKey)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPut, path, body, &res, opts...)
	return res, err
}

// A warehouse is one database in your data warehouse that Knock reads from.
// Warehouses belong to the project and are shared by every environment.
type Warehouse struct {
	// The status of the warehouse's connection.
	//
	// Any of "not_configured", "key_not_installed", "failed", "connecting",
	// "untested", "connected".
	ConnectionStatus WarehouseConnectionStatus `json:"connection_status" api:"required"`
	// When the warehouse was created.
	CreatedAt time.Time `json:"created_at" api:"required" format:"date-time"`
	// The unique key of the warehouse.
	Key string `json:"key" api:"required"`
	// The name of the warehouse.
	Name string `json:"name" api:"required"`
	// The type of data warehouse.
	//
	// Any of "redshift", "snowflake", "postgres", "bigquery", "databricks".
	Type WarehouseType `json:"type" api:"required"`
	// When the warehouse was last updated.
	UpdatedAt time.Time `json:"updated_at" api:"required" format:"date-time"`
	// The error from the last connection test, with a `code` and a `message`. Null
	// when the last test passed.
	ConnectionError map[string]any `json:"connection_error" api:"nullable"`
	// How Knock connects to the warehouse. The fields depend on the warehouse type,
	// such as `host`, `port`, `database`, and `username`, or `project_id`, `region`,
	// and `service_account_email` for BigQuery. Secrets are never returned: a Postgres
	// warehouse has `password_set` and a Databricks warehouse has `client_secret_set`
	// instead, true once Knock has the secret for the saved connection.
	ConnectionSettings map[string]any `json:"connection_settings" api:"nullable"`
	// When the connection was last tested.
	LastTestedAt time.Time `json:"last_tested_at" api:"nullable" format:"date-time"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ConnectionStatus   respjson.Field
		CreatedAt          respjson.Field
		Key                respjson.Field
		Name               respjson.Field
		Type               respjson.Field
		UpdatedAt          respjson.Field
		ConnectionError    respjson.Field
		ConnectionSettings respjson.Field
		LastTestedAt       respjson.Field
		ExtraFields        map[string]respjson.Field
		raw                string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r Warehouse) RawJSON() string { return r.JSON.raw }
func (r *Warehouse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The status of the warehouse's connection.
type WarehouseConnectionStatus string

const (
	WarehouseConnectionStatusNotConfigured   WarehouseConnectionStatus = "not_configured"
	WarehouseConnectionStatusKeyNotInstalled WarehouseConnectionStatus = "key_not_installed"
	WarehouseConnectionStatusFailed          WarehouseConnectionStatus = "failed"
	WarehouseConnectionStatusConnecting      WarehouseConnectionStatus = "connecting"
	WarehouseConnectionStatusUntested        WarehouseConnectionStatus = "untested"
	WarehouseConnectionStatusConnected       WarehouseConnectionStatus = "connected"
)

// The type of data warehouse.
type WarehouseType string

const (
	WarehouseTypeRedshift   WarehouseType = "redshift"
	WarehouseTypeSnowflake  WarehouseType = "snowflake"
	WarehouseTypePostgres   WarehouseType = "postgres"
	WarehouseTypeBigquery   WarehouseType = "bigquery"
	WarehouseTypeDatabricks WarehouseType = "databricks"
)

// Wraps the Warehouse response under the `warehouse` key.
type WarehouseUpdateResponse struct {
	// A warehouse is one database in your data warehouse that Knock reads from.
	// Warehouses belong to the project and are shared by every environment.
	Warehouse Warehouse `json:"warehouse" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Warehouse   respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WarehouseUpdateResponse) RawJSON() string { return r.JSON.raw }
func (r *WarehouseUpdateResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The response from archiving a warehouse.
type WarehouseDeleteResponse struct {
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
func (r WarehouseDeleteResponse) RawJSON() string { return r.JSON.raw }
func (r *WarehouseDeleteResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Wraps the Warehouse response under the `warehouse` key.
type WarehouseTestResponse struct {
	// A warehouse is one database in your data warehouse that Knock reads from.
	// Warehouses belong to the project and are shared by every environment.
	Warehouse Warehouse `json:"warehouse" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Warehouse   respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WarehouseTestResponse) RawJSON() string { return r.JSON.raw }
func (r *WarehouseTestResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type WarehouseGetParams struct {
	// The environment slug. When omitted, the account's default environment is used.
	Environment param.Opt[string] `query:"environment,omitzero" json:"-"`
	paramObj
}

// URLQuery serializes [WarehouseGetParams]'s query parameters as `url.Values`.
func (r WarehouseGetParams) URLQuery() (v url.Values, err error) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatBrackets,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}

type WarehouseUpdateParams struct {
	// A warehouse payload for upsert. Fields left out keep their current values.
	// `name` and `type` are required to create a warehouse, and `type` can't change
	// after. A warehouse can be created without `connection_settings` and connected
	// later.
	Warehouse WarehouseUpdateParamsWarehouse `json:"warehouse,omitzero" api:"required"`
	// The environment slug. When omitted, the account's default environment is used.
	Environment param.Opt[string] `query:"environment,omitzero" json:"-"`
	paramObj
}

func (r WarehouseUpdateParams) MarshalJSON() (data []byte, err error) {
	type shadow WarehouseUpdateParams
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *WarehouseUpdateParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// URLQuery serializes [WarehouseUpdateParams]'s query parameters as `url.Values`.
func (r WarehouseUpdateParams) URLQuery() (v url.Values, err error) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatBrackets,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}

// A warehouse payload for upsert. Fields left out keep their current values.
// `name` and `type` are required to create a warehouse, and `type` can't change
// after. A warehouse can be created without `connection_settings` and connected
// later.
type WarehouseUpdateParamsWarehouse struct {
	// The name of the warehouse.
	Name param.Opt[string] `json:"name,omitzero"`
	// How Knock connects to the warehouse. The fields depend on the type. Redshift:
	// `host`, `port`, `database`, `username`, `cluster_identifier`, `region`, and
	// `iam_role_arn`, with optional `ssh_tunnel_host`, `ssh_tunnel_port`,
	// `ssh_tunnel_username`, and `ssh_public_key`. Snowflake: `host`, `port`,
	// `database`, `username`, and an optional `public_key`. Postgres: `host`, `port`,
	// `database`, `username`, and `password`, with the same optional SSH tunnel fields
	// as Redshift. BigQuery: `project_id`, `region`, and `service_account_email`.
	// Databricks: `host`, `port`, `http_path`, `catalog`, `client_id`, and
	// `client_secret`. Left out, Knock generates the Snowflake `public_key`, or the
	// `ssh_public_key` for an SSH tunnel, and returns it for you to install. The
	// `password` and `client_secret` are write-only, and needed again with any change
	// to the connection. Fields left out keep their current values.
	ConnectionSettings map[string]any `json:"connection_settings,omitzero"`
	// The type of data warehouse.
	//
	// Any of "redshift", "snowflake", "postgres", "bigquery", "databricks".
	Type string `json:"type,omitzero"`
	paramObj
}

func (r WarehouseUpdateParamsWarehouse) MarshalJSON() (data []byte, err error) {
	type shadow WarehouseUpdateParamsWarehouse
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *WarehouseUpdateParamsWarehouse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func init() {
	apijson.RegisterFieldValidator[WarehouseUpdateParamsWarehouse](
		"type", "redshift", "snowflake", "postgres", "bigquery", "databricks",
	)
}

type WarehouseListParams struct {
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

// URLQuery serializes [WarehouseListParams]'s query parameters as `url.Values`.
func (r WarehouseListParams) URLQuery() (v url.Values, err error) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatBrackets,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}

type WarehouseDeleteParams struct {
	// The environment slug. When omitted, the account's default environment is used.
	Environment param.Opt[string] `query:"environment,omitzero" json:"-"`
	paramObj
}

// URLQuery serializes [WarehouseDeleteParams]'s query parameters as `url.Values`.
func (r WarehouseDeleteParams) URLQuery() (v url.Values, err error) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatBrackets,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}

type WarehouseTestParams struct {
	// The environment slug. When omitted, the account's default environment is used.
	Environment param.Opt[string] `query:"environment,omitzero" json:"-"`
	paramObj
}

// URLQuery serializes [WarehouseTestParams]'s query parameters as `url.Values`.
func (r WarehouseTestParams) URLQuery() (v url.Values, err error) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatBrackets,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}
