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
	"github.com/knocklabs/knock-mgmt-go/shared"
)

func TestPartialGetWithOptionalParams(t *testing.T) {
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
	_, err := client.Partials.Get(
		context.TODO(),
		"partial_key",
		knockmapi.PartialGetParams{
			Annotate:               knockmapi.Bool(true),
			Branch:                 knockmapi.String("feature-branch"),
			Environment:            knockmapi.String("development"),
			HideUncommittedChanges: knockmapi.Bool(true),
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

func TestPartialListWithOptionalParams(t *testing.T) {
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
	_, err := client.Partials.List(context.TODO(), knockmapi.PartialListParams{
		After:                  knockmapi.String("after"),
		Annotate:               knockmapi.Bool(true),
		Before:                 knockmapi.String("before"),
		Branch:                 knockmapi.String("feature-branch"),
		Environment:            knockmapi.String("development"),
		HideUncommittedChanges: knockmapi.Bool(true),
		Limit:                  knockmapi.Int(0),
	})
	if err != nil {
		var apierr *knockmapi.Error
		if errors.As(err, &apierr) {
			t.Log(string(apierr.DumpRequest(true)))
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
}

func TestPartialDeleteWithOptionalParams(t *testing.T) {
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
	_, err := client.Partials.Delete(
		context.TODO(),
		"partial_key",
		knockmapi.PartialDeleteParams{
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

func TestPartialDiscardWithOptionalParams(t *testing.T) {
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
	_, err := client.Partials.Discard(
		context.TODO(),
		"partial_key",
		knockmapi.PartialDiscardParams{
			Branch:      knockmapi.String("feature-branch"),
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

func TestPartialPreviewWithOptionalParams(t *testing.T) {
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
	_, err := client.Partials.Preview(context.TODO(), knockmapi.PartialPreviewParams{
		Partial: knockmapi.PartialRequestParam{
			Content:     "<p>Hello, {{ name }}!</p>",
			Name:        "My Partial",
			Type:        knockmapi.PartialRequestTypeHTML,
			Description: knockmapi.String("This is a test partial"),
			IconName:    knockmapi.String("icon_name"),
			InputSchema: []knockmapi.PartialRequestInputSchemaUnionParam{{
				OfMessageTypeTextField: &shared.MessageTypeTextFieldParam{
					Key:   "text_field",
					Label: knockmapi.String("My text field"),
					Type:  shared.MessageTypeTextFieldTypeText,
					Settings: shared.MessageTypeTextFieldSettingsParam{
						Default:     knockmapi.String("A placeholder"),
						Description: knockmapi.String("A description of the text field"),
						MaxLength:   knockmapi.Int(100),
						MinLength:   knockmapi.Int(10),
						Placeholder: knockmapi.String("A placeholder for the field."),
						Required:    knockmapi.Bool(true),
					},
				},
			}},
			Tags:               []string{"string"},
			VisualBlockEnabled: knockmapi.Bool(true),
		},
		Branch:      knockmapi.String("feature-branch"),
		Environment: knockmapi.String("development"),
		Data: map[string]any{
			"name": "bar",
		},
		Layout: knockmapi.PartialPreviewParamsLayout{
			Key: knockmapi.String("key"),
		},
	})
	if err != nil {
		var apierr *knockmapi.Error
		if errors.As(err, &apierr) {
			t.Log(string(apierr.DumpRequest(true)))
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
}

func TestPartialUnarchiveWithOptionalParams(t *testing.T) {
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
	_, err := client.Partials.Unarchive(
		context.TODO(),
		"partial_key",
		knockmapi.PartialUnarchiveParams{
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

func TestPartialUpsertWithOptionalParams(t *testing.T) {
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
	_, err := client.Partials.Upsert(
		context.TODO(),
		"partial_key",
		knockmapi.PartialUpsertParams{
			Partial: knockmapi.PartialRequestParam{
				Content:     "<p>Hello, world!</p>",
				Name:        "My Partial",
				Type:        knockmapi.PartialRequestTypeHTML,
				Description: knockmapi.String("This is a test partial"),
				IconName:    knockmapi.String("icon_name"),
				InputSchema: []knockmapi.PartialRequestInputSchemaUnionParam{{
					OfMessageTypeTextField: &shared.MessageTypeTextFieldParam{
						Key:   "text_field",
						Label: knockmapi.String("My text field"),
						Type:  shared.MessageTypeTextFieldTypeText,
						Settings: shared.MessageTypeTextFieldSettingsParam{
							Default:     knockmapi.String("A placeholder"),
							Description: knockmapi.String("A description of the text field"),
							MaxLength:   knockmapi.Int(100),
							MinLength:   knockmapi.Int(10),
							Placeholder: knockmapi.String("A placeholder for the field."),
							Required:    knockmapi.Bool(true),
						},
					},
				}},
				Tags:               []string{"string"},
				VisualBlockEnabled: knockmapi.Bool(true),
			},
			AllowEmpty:    knockmapi.Bool(true),
			Annotate:      knockmapi.Bool(true),
			Branch:        knockmapi.String("feature-branch"),
			Commit:        knockmapi.Bool(true),
			CommitMessage: knockmapi.String("commit_message"),
			Environment:   knockmapi.String("development"),
			Force:         knockmapi.Bool(true),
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

func TestPartialValidateWithOptionalParams(t *testing.T) {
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
	_, err := client.Partials.Validate(
		context.TODO(),
		"partial_key",
		knockmapi.PartialValidateParams{
			Partial: knockmapi.PartialRequestParam{
				Content:     "<p>Hello, world!</p>",
				Name:        "My Partial",
				Type:        knockmapi.PartialRequestTypeHTML,
				Description: knockmapi.String("This is a test partial"),
				IconName:    knockmapi.String("icon_name"),
				InputSchema: []knockmapi.PartialRequestInputSchemaUnionParam{{
					OfMessageTypeTextField: &shared.MessageTypeTextFieldParam{
						Key:   "text_field",
						Label: knockmapi.String("My text field"),
						Type:  shared.MessageTypeTextFieldTypeText,
						Settings: shared.MessageTypeTextFieldSettingsParam{
							Default:     knockmapi.String("A placeholder"),
							Description: knockmapi.String("A description of the text field"),
							MaxLength:   knockmapi.Int(100),
							MinLength:   knockmapi.Int(10),
							Placeholder: knockmapi.String("A placeholder for the field."),
							Required:    knockmapi.Bool(true),
						},
					},
				}},
				Tags:               []string{"string"},
				VisualBlockEnabled: knockmapi.Bool(true),
			},
			Branch:      knockmapi.String("feature-branch"),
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
