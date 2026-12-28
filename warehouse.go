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
// A Postgres `password`, Databricks `client_secret`, or BigQuery
// `service_account_key` is write-only. Knock passes it to the warehouse service.
// Send it again when changing the connection. A save with a secret tests the
// connection before returning. Otherwise, the connection is tested in the
// background. Either way, check `connection_status` for the result, since a failed
// connection still saves.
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
// `connection_error`, and `last_tested_at`. A connection whose last credential
// save failed needs its secret again, so upsert it instead.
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
	// The saved connection settings for the warehouse type. Secrets are never
	// returned.
	ConnectionSettings WarehouseConnectionSettingsUnion `json:"connection_settings" api:"nullable"`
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

// WarehouseConnectionSettingsUnion contains all possible properties and values
// from [WarehouseConnectionSettingsRedshiftConnectionSettings],
// [WarehouseConnectionSettingsSnowflakeConnectionSettings],
// [WarehouseConnectionSettingsPostgresConnectionSettings],
// [WarehouseConnectionSettingsBigQueryConnectionSettings],
// [WarehouseConnectionSettingsDatabricksConnectionSettings].
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
type WarehouseConnectionSettingsUnion struct {
	// This field is from variant
	// [WarehouseConnectionSettingsRedshiftConnectionSettings].
	ClusterIdentifier string `json:"cluster_identifier"`
	Database          string `json:"database"`
	Host              string `json:"host"`
	// This field is from variant
	// [WarehouseConnectionSettingsRedshiftConnectionSettings].
	IamRoleArn        string `json:"iam_role_arn"`
	Port              int64  `json:"port"`
	Region            string `json:"region"`
	Username          string `json:"username"`
	SSHPublicKey      string `json:"ssh_public_key"`
	SSHTunnelHost     string `json:"ssh_tunnel_host"`
	SSHTunnelPort     int64  `json:"ssh_tunnel_port"`
	SSHTunnelUsername string `json:"ssh_tunnel_username"`
	// This field is from variant
	// [WarehouseConnectionSettingsSnowflakeConnectionSettings].
	PublicKey string `json:"public_key"`
	// This field is from variant
	// [WarehouseConnectionSettingsPostgresConnectionSettings].
	PasswordSet bool `json:"password_set"`
	// This field is from variant
	// [WarehouseConnectionSettingsBigQueryConnectionSettings].
	ProjectID string `json:"project_id"`
	// This field is from variant
	// [WarehouseConnectionSettingsBigQueryConnectionSettings].
	ServiceAccountEmail string `json:"service_account_email"`
	// This field is from variant
	// [WarehouseConnectionSettingsBigQueryConnectionSettings].
	ServiceAccountKeySet bool `json:"service_account_key_set"`
	// This field is from variant
	// [WarehouseConnectionSettingsDatabricksConnectionSettings].
	Catalog string `json:"catalog"`
	// This field is from variant
	// [WarehouseConnectionSettingsDatabricksConnectionSettings].
	ClientID string `json:"client_id"`
	// This field is from variant
	// [WarehouseConnectionSettingsDatabricksConnectionSettings].
	ClientSecretSet bool `json:"client_secret_set"`
	// This field is from variant
	// [WarehouseConnectionSettingsDatabricksConnectionSettings].
	HTTPPath string `json:"http_path"`
	JSON     struct {
		ClusterIdentifier    respjson.Field
		Database             respjson.Field
		Host                 respjson.Field
		IamRoleArn           respjson.Field
		Port                 respjson.Field
		Region               respjson.Field
		Username             respjson.Field
		SSHPublicKey         respjson.Field
		SSHTunnelHost        respjson.Field
		SSHTunnelPort        respjson.Field
		SSHTunnelUsername    respjson.Field
		PublicKey            respjson.Field
		PasswordSet          respjson.Field
		ProjectID            respjson.Field
		ServiceAccountEmail  respjson.Field
		ServiceAccountKeySet respjson.Field
		Catalog              respjson.Field
		ClientID             respjson.Field
		ClientSecretSet      respjson.Field
		HTTPPath             respjson.Field
		raw                  string
	} `json:"-"`
}

func (u WarehouseConnectionSettingsUnion) AsRedshiftConnectionSettings() (v WarehouseConnectionSettingsRedshiftConnectionSettings) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u WarehouseConnectionSettingsUnion) AsSnowflakeConnectionSettings() (v WarehouseConnectionSettingsSnowflakeConnectionSettings) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u WarehouseConnectionSettingsUnion) AsPostgresConnectionSettings() (v WarehouseConnectionSettingsPostgresConnectionSettings) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u WarehouseConnectionSettingsUnion) AsBigQueryConnectionSettings() (v WarehouseConnectionSettingsBigQueryConnectionSettings) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u WarehouseConnectionSettingsUnion) AsDatabricksConnectionSettings() (v WarehouseConnectionSettingsDatabricksConnectionSettings) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u WarehouseConnectionSettingsUnion) RawJSON() string { return u.JSON.raw }

func (r *WarehouseConnectionSettingsUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Saved Redshift connection settings.
type WarehouseConnectionSettingsRedshiftConnectionSettings struct {
	// The Redshift cluster identifier.
	ClusterIdentifier string `json:"cluster_identifier" api:"required"`
	// The database to read from.
	Database string `json:"database" api:"required"`
	// The warehouse hostname.
	Host string `json:"host" api:"required"`
	// The AWS IAM role to assume.
	IamRoleArn string `json:"iam_role_arn" api:"required"`
	// The connection port.
	Port int64 `json:"port" api:"required"`
	// The AWS region of the cluster.
	Region string `json:"region" api:"required"`
	// The database user.
	Username string `json:"username" api:"required"`
	// The public key to install on the SSH host. Knock generates one if omitted.
	SSHPublicKey string `json:"ssh_public_key"`
	// The SSH tunnel hostname.
	SSHTunnelHost string `json:"ssh_tunnel_host"`
	// The SSH tunnel port.
	SSHTunnelPort int64 `json:"ssh_tunnel_port"`
	// The SSH tunnel user.
	SSHTunnelUsername string `json:"ssh_tunnel_username"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ClusterIdentifier respjson.Field
		Database          respjson.Field
		Host              respjson.Field
		IamRoleArn        respjson.Field
		Port              respjson.Field
		Region            respjson.Field
		Username          respjson.Field
		SSHPublicKey      respjson.Field
		SSHTunnelHost     respjson.Field
		SSHTunnelPort     respjson.Field
		SSHTunnelUsername respjson.Field
		ExtraFields       map[string]respjson.Field
		raw               string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WarehouseConnectionSettingsRedshiftConnectionSettings) RawJSON() string { return r.JSON.raw }
func (r *WarehouseConnectionSettingsRedshiftConnectionSettings) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Saved Snowflake connection settings.
type WarehouseConnectionSettingsSnowflakeConnectionSettings struct {
	// The database to read from.
	Database string `json:"database" api:"required"`
	// The warehouse hostname.
	Host string `json:"host" api:"required"`
	// The connection port.
	Port int64 `json:"port" api:"required"`
	// The database user.
	Username string `json:"username" api:"required"`
	// The public key to install in Snowflake. Knock generates one if omitted.
	PublicKey string `json:"public_key"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Database    respjson.Field
		Host        respjson.Field
		Port        respjson.Field
		Username    respjson.Field
		PublicKey   respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WarehouseConnectionSettingsSnowflakeConnectionSettings) RawJSON() string { return r.JSON.raw }
func (r *WarehouseConnectionSettingsSnowflakeConnectionSettings) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Saved Postgres connection settings.
type WarehouseConnectionSettingsPostgresConnectionSettings struct {
	// The database to read from.
	Database string `json:"database" api:"required"`
	// The warehouse hostname.
	Host string `json:"host" api:"required"`
	// Whether the Postgres password is set.
	PasswordSet bool `json:"password_set" api:"required"`
	// The connection port.
	Port int64 `json:"port" api:"required"`
	// The database user.
	Username string `json:"username" api:"required"`
	// The public key to install on the SSH host. Knock generates one if omitted.
	SSHPublicKey string `json:"ssh_public_key"`
	// The SSH tunnel hostname.
	SSHTunnelHost string `json:"ssh_tunnel_host"`
	// The SSH tunnel port.
	SSHTunnelPort int64 `json:"ssh_tunnel_port"`
	// The SSH tunnel user.
	SSHTunnelUsername string `json:"ssh_tunnel_username"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Database          respjson.Field
		Host              respjson.Field
		PasswordSet       respjson.Field
		Port              respjson.Field
		Username          respjson.Field
		SSHPublicKey      respjson.Field
		SSHTunnelHost     respjson.Field
		SSHTunnelPort     respjson.Field
		SSHTunnelUsername respjson.Field
		ExtraFields       map[string]respjson.Field
		raw               string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WarehouseConnectionSettingsPostgresConnectionSettings) RawJSON() string { return r.JSON.raw }
func (r *WarehouseConnectionSettingsPostgresConnectionSettings) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Saved BigQuery connection settings.
type WarehouseConnectionSettingsBigQueryConnectionSettings struct {
	// The Google Cloud project ID.
	ProjectID string `json:"project_id" api:"required"`
	// The BigQuery dataset location.
	Region string `json:"region" api:"required"`
	// The Google service account email.
	ServiceAccountEmail string `json:"service_account_email" api:"required"`
	// Whether a service account JSON key has been set.
	ServiceAccountKeySet bool `json:"service_account_key_set" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ProjectID            respjson.Field
		Region               respjson.Field
		ServiceAccountEmail  respjson.Field
		ServiceAccountKeySet respjson.Field
		ExtraFields          map[string]respjson.Field
		raw                  string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WarehouseConnectionSettingsBigQueryConnectionSettings) RawJSON() string { return r.JSON.raw }
func (r *WarehouseConnectionSettingsBigQueryConnectionSettings) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Saved Databricks connection settings.
type WarehouseConnectionSettingsDatabricksConnectionSettings struct {
	// The catalog to read from.
	Catalog string `json:"catalog" api:"required"`
	// The service principal client ID.
	ClientID string `json:"client_id" api:"required"`
	// Whether the Databricks client secret is set.
	ClientSecretSet bool `json:"client_secret_set" api:"required"`
	// The warehouse hostname.
	Host string `json:"host" api:"required"`
	// The SQL warehouse HTTP path.
	HTTPPath string `json:"http_path" api:"required"`
	// The connection port.
	Port int64 `json:"port" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Catalog         respjson.Field
		ClientID        respjson.Field
		ClientSecretSet respjson.Field
		Host            respjson.Field
		HTTPPath        respjson.Field
		Port            respjson.Field
		ExtraFields     map[string]respjson.Field
		raw             string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WarehouseConnectionSettingsDatabricksConnectionSettings) RawJSON() string { return r.JSON.raw }
func (r *WarehouseConnectionSettingsDatabricksConnectionSettings) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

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
	// Connection settings for the warehouse type. Omitted fields keep their current
	// values.
	ConnectionSettings WarehouseUpdateParamsWarehouseConnectionSettingsUnion `json:"connection_settings,omitzero"`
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

// Only one field can be non-zero.
//
// Use [param.IsOmitted] to confirm if a field is set.
type WarehouseUpdateParamsWarehouseConnectionSettingsUnion struct {
	OfRedshiftConnectionSettingsRequest   *WarehouseUpdateParamsWarehouseConnectionSettingsRedshiftConnectionSettingsRequest   `json:",omitzero,inline"`
	OfSnowflakeConnectionSettingsRequest  *WarehouseUpdateParamsWarehouseConnectionSettingsSnowflakeConnectionSettingsRequest  `json:",omitzero,inline"`
	OfPostgresConnectionSettingsRequest   *WarehouseUpdateParamsWarehouseConnectionSettingsPostgresConnectionSettingsRequest   `json:",omitzero,inline"`
	OfBigQueryConnectionSettingsRequest   *WarehouseUpdateParamsWarehouseConnectionSettingsBigQueryConnectionSettingsRequest   `json:",omitzero,inline"`
	OfDatabricksConnectionSettingsRequest *WarehouseUpdateParamsWarehouseConnectionSettingsDatabricksConnectionSettingsRequest `json:",omitzero,inline"`
	paramUnion
}

func (u WarehouseUpdateParamsWarehouseConnectionSettingsUnion) MarshalJSON() ([]byte, error) {
	return param.MarshalUnion(u, u.OfRedshiftConnectionSettingsRequest,
		u.OfSnowflakeConnectionSettingsRequest,
		u.OfPostgresConnectionSettingsRequest,
		u.OfBigQueryConnectionSettingsRequest,
		u.OfDatabricksConnectionSettingsRequest)
}
func (u *WarehouseUpdateParamsWarehouseConnectionSettingsUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, u)
}

func (u *WarehouseUpdateParamsWarehouseConnectionSettingsUnion) asAny() any {
	if !param.IsOmitted(u.OfRedshiftConnectionSettingsRequest) {
		return u.OfRedshiftConnectionSettingsRequest
	} else if !param.IsOmitted(u.OfSnowflakeConnectionSettingsRequest) {
		return u.OfSnowflakeConnectionSettingsRequest
	} else if !param.IsOmitted(u.OfPostgresConnectionSettingsRequest) {
		return u.OfPostgresConnectionSettingsRequest
	} else if !param.IsOmitted(u.OfBigQueryConnectionSettingsRequest) {
		return u.OfBigQueryConnectionSettingsRequest
	} else if !param.IsOmitted(u.OfDatabricksConnectionSettingsRequest) {
		return u.OfDatabricksConnectionSettingsRequest
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u WarehouseUpdateParamsWarehouseConnectionSettingsUnion) GetClusterIdentifier() *string {
	if vt := u.OfRedshiftConnectionSettingsRequest; vt != nil && vt.ClusterIdentifier.Valid() {
		return &vt.ClusterIdentifier.Value
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u WarehouseUpdateParamsWarehouseConnectionSettingsUnion) GetIamRoleArn() *string {
	if vt := u.OfRedshiftConnectionSettingsRequest; vt != nil && vt.IamRoleArn.Valid() {
		return &vt.IamRoleArn.Value
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u WarehouseUpdateParamsWarehouseConnectionSettingsUnion) GetPublicKey() *string {
	if vt := u.OfSnowflakeConnectionSettingsRequest; vt != nil && vt.PublicKey.Valid() {
		return &vt.PublicKey.Value
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u WarehouseUpdateParamsWarehouseConnectionSettingsUnion) GetPassword() *string {
	if vt := u.OfPostgresConnectionSettingsRequest; vt != nil && vt.Password.Valid() {
		return &vt.Password.Value
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u WarehouseUpdateParamsWarehouseConnectionSettingsUnion) GetProjectID() *string {
	if vt := u.OfBigQueryConnectionSettingsRequest; vt != nil && vt.ProjectID.Valid() {
		return &vt.ProjectID.Value
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u WarehouseUpdateParamsWarehouseConnectionSettingsUnion) GetServiceAccountEmail() *string {
	if vt := u.OfBigQueryConnectionSettingsRequest; vt != nil && vt.ServiceAccountEmail.Valid() {
		return &vt.ServiceAccountEmail.Value
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u WarehouseUpdateParamsWarehouseConnectionSettingsUnion) GetServiceAccountKey() *string {
	if vt := u.OfBigQueryConnectionSettingsRequest; vt != nil && vt.ServiceAccountKey.Valid() {
		return &vt.ServiceAccountKey.Value
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u WarehouseUpdateParamsWarehouseConnectionSettingsUnion) GetCatalog() *string {
	if vt := u.OfDatabricksConnectionSettingsRequest; vt != nil && vt.Catalog.Valid() {
		return &vt.Catalog.Value
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u WarehouseUpdateParamsWarehouseConnectionSettingsUnion) GetClientID() *string {
	if vt := u.OfDatabricksConnectionSettingsRequest; vt != nil && vt.ClientID.Valid() {
		return &vt.ClientID.Value
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u WarehouseUpdateParamsWarehouseConnectionSettingsUnion) GetClientSecret() *string {
	if vt := u.OfDatabricksConnectionSettingsRequest; vt != nil && vt.ClientSecret.Valid() {
		return &vt.ClientSecret.Value
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u WarehouseUpdateParamsWarehouseConnectionSettingsUnion) GetHTTPPath() *string {
	if vt := u.OfDatabricksConnectionSettingsRequest; vt != nil && vt.HTTPPath.Valid() {
		return &vt.HTTPPath.Value
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u WarehouseUpdateParamsWarehouseConnectionSettingsUnion) GetDatabase() *string {
	if vt := u.OfRedshiftConnectionSettingsRequest; vt != nil && vt.Database.Valid() {
		return &vt.Database.Value
	} else if vt := u.OfSnowflakeConnectionSettingsRequest; vt != nil && vt.Database.Valid() {
		return &vt.Database.Value
	} else if vt := u.OfPostgresConnectionSettingsRequest; vt != nil && vt.Database.Valid() {
		return &vt.Database.Value
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u WarehouseUpdateParamsWarehouseConnectionSettingsUnion) GetHost() *string {
	if vt := u.OfRedshiftConnectionSettingsRequest; vt != nil && vt.Host.Valid() {
		return &vt.Host.Value
	} else if vt := u.OfSnowflakeConnectionSettingsRequest; vt != nil && vt.Host.Valid() {
		return &vt.Host.Value
	} else if vt := u.OfPostgresConnectionSettingsRequest; vt != nil && vt.Host.Valid() {
		return &vt.Host.Value
	} else if vt := u.OfDatabricksConnectionSettingsRequest; vt != nil && vt.Host.Valid() {
		return &vt.Host.Value
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u WarehouseUpdateParamsWarehouseConnectionSettingsUnion) GetPort() *int64 {
	if vt := u.OfRedshiftConnectionSettingsRequest; vt != nil && vt.Port.Valid() {
		return &vt.Port.Value
	} else if vt := u.OfSnowflakeConnectionSettingsRequest; vt != nil && vt.Port.Valid() {
		return &vt.Port.Value
	} else if vt := u.OfPostgresConnectionSettingsRequest; vt != nil && vt.Port.Valid() {
		return &vt.Port.Value
	} else if vt := u.OfDatabricksConnectionSettingsRequest; vt != nil && vt.Port.Valid() {
		return &vt.Port.Value
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u WarehouseUpdateParamsWarehouseConnectionSettingsUnion) GetRegion() *string {
	if vt := u.OfRedshiftConnectionSettingsRequest; vt != nil && vt.Region.Valid() {
		return &vt.Region.Value
	} else if vt := u.OfBigQueryConnectionSettingsRequest; vt != nil && vt.Region.Valid() {
		return &vt.Region.Value
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u WarehouseUpdateParamsWarehouseConnectionSettingsUnion) GetSSHPublicKey() *string {
	if vt := u.OfRedshiftConnectionSettingsRequest; vt != nil && vt.SSHPublicKey.Valid() {
		return &vt.SSHPublicKey.Value
	} else if vt := u.OfPostgresConnectionSettingsRequest; vt != nil && vt.SSHPublicKey.Valid() {
		return &vt.SSHPublicKey.Value
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u WarehouseUpdateParamsWarehouseConnectionSettingsUnion) GetSSHTunnelHost() *string {
	if vt := u.OfRedshiftConnectionSettingsRequest; vt != nil && vt.SSHTunnelHost.Valid() {
		return &vt.SSHTunnelHost.Value
	} else if vt := u.OfPostgresConnectionSettingsRequest; vt != nil && vt.SSHTunnelHost.Valid() {
		return &vt.SSHTunnelHost.Value
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u WarehouseUpdateParamsWarehouseConnectionSettingsUnion) GetSSHTunnelPort() *int64 {
	if vt := u.OfRedshiftConnectionSettingsRequest; vt != nil && vt.SSHTunnelPort.Valid() {
		return &vt.SSHTunnelPort.Value
	} else if vt := u.OfPostgresConnectionSettingsRequest; vt != nil && vt.SSHTunnelPort.Valid() {
		return &vt.SSHTunnelPort.Value
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u WarehouseUpdateParamsWarehouseConnectionSettingsUnion) GetSSHTunnelUsername() *string {
	if vt := u.OfRedshiftConnectionSettingsRequest; vt != nil && vt.SSHTunnelUsername.Valid() {
		return &vt.SSHTunnelUsername.Value
	} else if vt := u.OfPostgresConnectionSettingsRequest; vt != nil && vt.SSHTunnelUsername.Valid() {
		return &vt.SSHTunnelUsername.Value
	}
	return nil
}

// Returns a pointer to the underlying variant's property, if present.
func (u WarehouseUpdateParamsWarehouseConnectionSettingsUnion) GetUsername() *string {
	if vt := u.OfRedshiftConnectionSettingsRequest; vt != nil && vt.Username.Valid() {
		return &vt.Username.Value
	} else if vt := u.OfSnowflakeConnectionSettingsRequest; vt != nil && vt.Username.Valid() {
		return &vt.Username.Value
	} else if vt := u.OfPostgresConnectionSettingsRequest; vt != nil && vt.Username.Valid() {
		return &vt.Username.Value
	}
	return nil
}

// Settings for connecting to Redshift.
type WarehouseUpdateParamsWarehouseConnectionSettingsRedshiftConnectionSettingsRequest struct {
	// The public key to install on the SSH host. Knock generates one if omitted.
	SSHPublicKey param.Opt[string] `json:"ssh_public_key,omitzero"`
	// The SSH tunnel hostname.
	SSHTunnelHost param.Opt[string] `json:"ssh_tunnel_host,omitzero"`
	// The SSH tunnel port.
	SSHTunnelPort param.Opt[int64] `json:"ssh_tunnel_port,omitzero"`
	// The SSH tunnel user.
	SSHTunnelUsername param.Opt[string] `json:"ssh_tunnel_username,omitzero"`
	// The Redshift cluster identifier.
	ClusterIdentifier param.Opt[string] `json:"cluster_identifier,omitzero"`
	// The database to read from.
	Database param.Opt[string] `json:"database,omitzero"`
	// The warehouse hostname.
	Host param.Opt[string] `json:"host,omitzero"`
	// The AWS IAM role to assume.
	IamRoleArn param.Opt[string] `json:"iam_role_arn,omitzero"`
	// The connection port.
	Port param.Opt[int64] `json:"port,omitzero"`
	// The AWS region of the cluster.
	Region param.Opt[string] `json:"region,omitzero"`
	// The database user.
	Username param.Opt[string] `json:"username,omitzero"`
	paramObj
}

func (r WarehouseUpdateParamsWarehouseConnectionSettingsRedshiftConnectionSettingsRequest) MarshalJSON() (data []byte, err error) {
	type shadow WarehouseUpdateParamsWarehouseConnectionSettingsRedshiftConnectionSettingsRequest
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *WarehouseUpdateParamsWarehouseConnectionSettingsRedshiftConnectionSettingsRequest) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Settings for connecting to Snowflake.
type WarehouseUpdateParamsWarehouseConnectionSettingsSnowflakeConnectionSettingsRequest struct {
	// The public key to install in Snowflake. Knock generates one if omitted.
	PublicKey param.Opt[string] `json:"public_key,omitzero"`
	// The database to read from.
	Database param.Opt[string] `json:"database,omitzero"`
	// The warehouse hostname.
	Host param.Opt[string] `json:"host,omitzero"`
	// The connection port.
	Port param.Opt[int64] `json:"port,omitzero"`
	// The database user.
	Username param.Opt[string] `json:"username,omitzero"`
	paramObj
}

func (r WarehouseUpdateParamsWarehouseConnectionSettingsSnowflakeConnectionSettingsRequest) MarshalJSON() (data []byte, err error) {
	type shadow WarehouseUpdateParamsWarehouseConnectionSettingsSnowflakeConnectionSettingsRequest
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *WarehouseUpdateParamsWarehouseConnectionSettingsSnowflakeConnectionSettingsRequest) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Settings for connecting to Postgres.
type WarehouseUpdateParamsWarehouseConnectionSettingsPostgresConnectionSettingsRequest struct {
	// The public key to install on the SSH host. Knock generates one if omitted.
	SSHPublicKey param.Opt[string] `json:"ssh_public_key,omitzero"`
	// The SSH tunnel hostname.
	SSHTunnelHost param.Opt[string] `json:"ssh_tunnel_host,omitzero"`
	// The SSH tunnel port.
	SSHTunnelPort param.Opt[int64] `json:"ssh_tunnel_port,omitzero"`
	// The SSH tunnel user.
	SSHTunnelUsername param.Opt[string] `json:"ssh_tunnel_username,omitzero"`
	// The database to read from.
	Database param.Opt[string] `json:"database,omitzero"`
	// The warehouse hostname.
	Host param.Opt[string] `json:"host,omitzero"`
	// The Postgres password. Send it again to change the connection.
	Password param.Opt[string] `json:"password,omitzero"`
	// The connection port.
	Port param.Opt[int64] `json:"port,omitzero"`
	// The database user.
	Username param.Opt[string] `json:"username,omitzero"`
	paramObj
}

func (r WarehouseUpdateParamsWarehouseConnectionSettingsPostgresConnectionSettingsRequest) MarshalJSON() (data []byte, err error) {
	type shadow WarehouseUpdateParamsWarehouseConnectionSettingsPostgresConnectionSettingsRequest
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *WarehouseUpdateParamsWarehouseConnectionSettingsPostgresConnectionSettingsRequest) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Settings for connecting to BigQuery.
type WarehouseUpdateParamsWarehouseConnectionSettingsBigQueryConnectionSettingsRequest struct {
	// The Google Cloud project ID.
	ProjectID param.Opt[string] `json:"project_id,omitzero"`
	// The BigQuery dataset location.
	Region param.Opt[string] `json:"region,omitzero"`
	// The Google service account email.
	ServiceAccountEmail param.Opt[string] `json:"service_account_email,omitzero"`
	// The entire Google service account JSON file as a string. Required for new
	// connections, changes to key-based connections, and switching service accounts.
	// Omit it to keep an existing role connection.
	ServiceAccountKey param.Opt[string] `json:"service_account_key,omitzero"`
	paramObj
}

func (r WarehouseUpdateParamsWarehouseConnectionSettingsBigQueryConnectionSettingsRequest) MarshalJSON() (data []byte, err error) {
	type shadow WarehouseUpdateParamsWarehouseConnectionSettingsBigQueryConnectionSettingsRequest
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *WarehouseUpdateParamsWarehouseConnectionSettingsBigQueryConnectionSettingsRequest) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Settings for connecting to Databricks.
type WarehouseUpdateParamsWarehouseConnectionSettingsDatabricksConnectionSettingsRequest struct {
	// The catalog to read from.
	Catalog param.Opt[string] `json:"catalog,omitzero"`
	// The service principal client ID.
	ClientID param.Opt[string] `json:"client_id,omitzero"`
	// The Databricks client secret. Send it again to change the connection.
	ClientSecret param.Opt[string] `json:"client_secret,omitzero"`
	// The warehouse hostname.
	Host param.Opt[string] `json:"host,omitzero"`
	// The SQL warehouse HTTP path.
	HTTPPath param.Opt[string] `json:"http_path,omitzero"`
	// The connection port.
	Port param.Opt[int64] `json:"port,omitzero"`
	paramObj
}

func (r WarehouseUpdateParamsWarehouseConnectionSettingsDatabricksConnectionSettingsRequest) MarshalJSON() (data []byte, err error) {
	type shadow WarehouseUpdateParamsWarehouseConnectionSettingsDatabricksConnectionSettingsRequest
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *WarehouseUpdateParamsWarehouseConnectionSettingsDatabricksConnectionSettingsRequest) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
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
