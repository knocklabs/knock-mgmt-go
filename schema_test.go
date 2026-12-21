// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package knockmapi_test

import (
	"context"
	"errors"
	"os"
	"testing"

	"github.com/knocklabs/knock-mgmt-go"
	"github.com/knocklabs/knock-mgmt-go/internal/testutil"
	"github.com/knocklabs/knock-mgmt-go/option"
	"github.com/knocklabs/knock-mgmt-go/packages/param"
)

func TestSchemaGetWithOptionalParams(t *testing.T) {
	t.Skip("Mock server tests are disabled")
	baseURL := "http://localhost:4010"
	if envURL, ok := os.LookupEnv("TEST_API_BASE_URL"); ok {
		baseURL = envURL
	}
	if !testutil.CheckTestServer(t, baseURL) {
		return
	}
	client := knockmapi.NewClient(
		option.WithBaseURL(baseURL),
		option.WithServiceToken("My Service Token"),
	)
	_, err := client.Schemas.Get(
		context.TODO(),
		"item_type",
		knockmapi.SchemaGetParams{
			Branch:      knockmapi.String("feature-branch"),
			Collection:  knockmapi.String("collection"),
			Environment: knockmapi.String("development"),
		},
	)
	if err != nil {
		var apierr *knockmapi.Error
		if errors.As(err, &apierr) {
			t.Log(string(apierr.DumpRequest(true)))
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
}

func TestSchemaListWithOptionalParams(t *testing.T) {
	t.Skip("Mock server tests are disabled")
	baseURL := "http://localhost:4010"
	if envURL, ok := os.LookupEnv("TEST_API_BASE_URL"); ok {
		baseURL = envURL
	}
	if !testutil.CheckTestServer(t, baseURL) {
		return
	}
	client := knockmapi.NewClient(
		option.WithBaseURL(baseURL),
		option.WithServiceToken("My Service Token"),
	)
	_, err := client.Schemas.List(context.TODO(), knockmapi.SchemaListParams{
		Branch:      knockmapi.String("feature-branch"),
		Environment: knockmapi.String("development"),
		ItemType:    knockmapi.String("item_type"),
	})
	if err != nil {
		var apierr *knockmapi.Error
		if errors.As(err, &apierr) {
			t.Log(string(apierr.DumpRequest(true)))
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
}

func TestSchemaUpsertWithOptionalParams(t *testing.T) {
	t.Skip("Mock server tests are disabled")
	baseURL := "http://localhost:4010"
	if envURL, ok := os.LookupEnv("TEST_API_BASE_URL"); ok {
		baseURL = envURL
	}
	if !testutil.CheckTestServer(t, baseURL) {
		return
	}
	client := knockmapi.NewClient(
		option.WithBaseURL(baseURL),
		option.WithServiceToken("My Service Token"),
	)
	_, err := client.Schemas.Upsert(
		context.TODO(),
		"item_type",
		knockmapi.SchemaUpsertParams{
			Schema: knockmapi.ItemSchemaRequestParam{
				Properties: []knockmapi.ItemSchemaPropertyParam{{
					Key:         "plan",
					Description: knockmapi.String("The user's current billing plan."),
					ItemType:    param.Null[string](),
					PreviewText: knockmapi.String("Enterprise"),
					Type:        knockmapi.String("string"),
					Visible:     knockmapi.Bool(true),
				}},
			},
			Branch:      knockmapi.String("feature-branch"),
			Collection:  knockmapi.String("collection"),
			Environment: knockmapi.String("development"),
		},
	)
	if err != nil {
		var apierr *knockmapi.Error
		if errors.As(err, &apierr) {
			t.Log(string(apierr.DumpRequest(true)))
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
}

func TestSchemaValidateWithOptionalParams(t *testing.T) {
	t.Skip("Mock server tests are disabled")
	baseURL := "http://localhost:4010"
	if envURL, ok := os.LookupEnv("TEST_API_BASE_URL"); ok {
		baseURL = envURL
	}
	if !testutil.CheckTestServer(t, baseURL) {
		return
	}
	client := knockmapi.NewClient(
		option.WithBaseURL(baseURL),
		option.WithServiceToken("My Service Token"),
	)
	_, err := client.Schemas.Validate(
		context.TODO(),
		"item_type",
		knockmapi.SchemaValidateParams{
			Schema: knockmapi.ItemSchemaRequestParam{
				Properties: []knockmapi.ItemSchemaPropertyParam{{
					Key:         "plan",
					Description: knockmapi.String("The user's current billing plan."),
					ItemType:    param.Null[string](),
					PreviewText: knockmapi.String("Enterprise"),
					Type:        knockmapi.String("string"),
					Visible:     knockmapi.Bool(true),
				}},
			},
			Branch:      knockmapi.String("feature-branch"),
			Collection:  knockmapi.String("collection"),
			Environment: knockmapi.String("development"),
		},
	)
	if err != nil {
		var apierr *knockmapi.Error
		if errors.As(err, &apierr) {
			t.Log(string(apierr.DumpRequest(true)))
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
}
