// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package knockmapi_test

import (
	"context"
	"errors"
	"os"
	"testing"
	"time"

	"github.com/knocklabs/knock-mgmt-go"
	"github.com/knocklabs/knock-mgmt-go/internal/testutil"
	"github.com/knocklabs/knock-mgmt-go/option"
)

func TestChannelGet(t *testing.T) {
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
	_, err := client.Channels.Get(context.TODO(), "channel_key")
	if err != nil {
		var apierr *knockmapi.Error
		if errors.As(err, &apierr) {
			t.Log(string(apierr.DumpRequest(true)))
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
}

func TestChannelUpdateWithOptionalParams(t *testing.T) {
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
	_, err := client.Channels.Update(
		context.TODO(),
		"channel_key",
		knockmapi.ChannelUpdateParams{
			Channel: knockmapi.ChannelRequestParam{
				Description: knockmapi.String("Receipts and password resets"),
				EnvironmentSettings: map[string]knockmapi.ChannelRequestEnvironmentSettingParam{
					"development": {
						ChannelSettings: map[string]any{
							"from_address": "bar",
							"from_name":    "bar",
						},
						Conditions: knockmapi.ConditionGroupUnionParam{
							OfConditionGroupAllMatch: &knockmapi.ConditionGroupAllMatchParam{
								All: []knockmapi.ConditionParam{{
									Operator: knockmapi.ConditionOperatorEqualTo,
									Variable: "recipient.email_opt_in",
									Argument: knockmapi.String("true"),
								}},
							},
						},
						IsSandbox: knockmapi.Bool(true),
						ProviderSettings: map[string]any{
							"foo": "bar",
						},
					},
				},
				Name:      knockmapi.String("Transactional email"),
				Provider:  knockmapi.String("email_sendgrid"),
				VisibleIn: []string{"workflow", "broadcast"},
			},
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

func TestChannelListWithOptionalParams(t *testing.T) {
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
	_, err := client.Channels.List(context.TODO(), knockmapi.ChannelListParams{
		ID:      knockmapi.String("182bd5e5-6e1a-4fe4-a799-aa6d9a6ab26e"),
		After:   knockmapi.String("after"),
		Before:  knockmapi.String("before"),
		Include: []string{"environment_settings"},
		Limit:   knockmapi.Int(0),
	})
	if err != nil {
		var apierr *knockmapi.Error
		if errors.As(err, &apierr) {
			t.Log(string(apierr.DumpRequest(true)))
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
}

func TestChannelDelete(t *testing.T) {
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
	err := client.Channels.Delete(context.TODO(), "channel_key")
	if err != nil {
		var apierr *knockmapi.Error
		if errors.As(err, &apierr) {
			t.Log(string(apierr.DumpRequest(true)))
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
}

func TestChannelAnalyticsWithOptionalParams(t *testing.T) {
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
	_, err := client.Channels.Analytics(
		context.TODO(),
		"channel_key",
		knockmapi.ChannelAnalyticsParams{
			Branch:      knockmapi.String("feature-branch"),
			EndingAt:    knockmapi.Time(time.Now()),
			Environment: knockmapi.String("development"),
			StartingAt:  knockmapi.Time(time.Now()),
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

func TestChannelValidateWithOptionalParams(t *testing.T) {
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
	_, err := client.Channels.Validate(
		context.TODO(),
		"channel_key",
		knockmapi.ChannelValidateParams{
			Channel: knockmapi.ChannelRequestParam{
				Description: knockmapi.String("Receipts and password resets"),
				EnvironmentSettings: map[string]knockmapi.ChannelRequestEnvironmentSettingParam{
					"development": {
						ChannelSettings: map[string]any{
							"from_address": "bar",
							"from_name":    "bar",
						},
						Conditions: knockmapi.ConditionGroupUnionParam{
							OfConditionGroupAllMatch: &knockmapi.ConditionGroupAllMatchParam{
								All: []knockmapi.ConditionParam{{
									Operator: knockmapi.ConditionOperatorEqualTo,
									Variable: "recipient.email_opt_in",
									Argument: knockmapi.String("true"),
								}},
							},
						},
						IsSandbox: knockmapi.Bool(true),
						ProviderSettings: map[string]any{
							"foo": "bar",
						},
					},
				},
				Name:      knockmapi.String("Transactional email"),
				Provider:  knockmapi.String("email_sendgrid"),
				VisibleIn: []string{"workflow", "broadcast"},
			},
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
