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

func TestGuideGetWithOptionalParams(t *testing.T) {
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
	_, err := client.Guides.Get(
		context.TODO(),
		"guide_key",
		knockmapi.GuideGetParams{
			Annotate:               knockmapi.Bool(true),
			Branch:                 knockmapi.String("feature-branch"),
			Environment:            knockmapi.String("development"),
			HideUncommittedChanges: knockmapi.Bool(true),
			IncludeJsonSchema:      knockmapi.Bool(true),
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

func TestGuideListWithOptionalParams(t *testing.T) {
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
	_, err := client.Guides.List(context.TODO(), knockmapi.GuideListParams{
		After:                  knockmapi.String("after"),
		Annotate:               knockmapi.Bool(true),
		Before:                 knockmapi.String("before"),
		Branch:                 knockmapi.String("feature-branch"),
		Environment:            knockmapi.String("development"),
		HideUncommittedChanges: knockmapi.Bool(true),
		IncludeJsonSchema:      knockmapi.Bool(true),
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

func TestGuideActivateWithOptionalParams(t *testing.T) {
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
	_, err := client.Guides.Activate(
		context.TODO(),
		"guide_key",
		knockmapi.GuideActivateParams{
			Branch:      knockmapi.String("feature-branch"),
			Environment: knockmapi.String("development"),
			OfGuideScheduledActivations: &knockmapi.GuideActivateParamsBodyGuideScheduledActivationParams{
				From:  knockmapi.Time(time.Now()),
				Until: knockmapi.Time(time.Now()),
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

func TestGuideAnalyticsWithOptionalParams(t *testing.T) {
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
	_, err := client.Guides.Analytics(
		context.TODO(),
		"guide_key",
		knockmapi.GuideAnalyticsParams{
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

func TestGuideArchiveWithOptionalParams(t *testing.T) {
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
	_, err := client.Guides.Archive(
		context.TODO(),
		"guide_key",
		knockmapi.GuideArchiveParams{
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

func TestGuideDiscardWithOptionalParams(t *testing.T) {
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
	_, err := client.Guides.Discard(
		context.TODO(),
		"guide_key",
		knockmapi.GuideDiscardParams{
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

func TestGuideUnarchiveWithOptionalParams(t *testing.T) {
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
	_, err := client.Guides.Unarchive(
		context.TODO(),
		"guide_key",
		knockmapi.GuideUnarchiveParams{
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

func TestGuideUpsertWithOptionalParams(t *testing.T) {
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
	_, err := client.Guides.Upsert(
		context.TODO(),
		"guide_key",
		knockmapi.GuideUpsertParams{
			Guide: knockmapi.GuideRequestParam{
				ChannelKey: "in-app-guide",
				Name:       "Getting Started Guide",
				Steps: []knockmapi.GuideStepParam{{
					Ref:              "welcome-step",
					SchemaKey:        "tooltip",
					SchemaSemver:     "1.0.0",
					SchemaVariantKey: "default",
					JsonSchema: map[string]any{
						"additionalProperties": "bar",
						"properties":           "bar",
						"required":             "bar",
						"title":                "bar",
						"type":                 "bar",
					},
					Name: knockmapi.String("Welcome to the App"),
					Values: map[string]any{
						"text_field": "bar",
					},
				}},
				ActivationURLPatterns: []knockmapi.GuideActivationURLPatternParam{{
					Directive: knockmapi.GuideActivationURLPatternDirectiveAllow,
					Pathname:  knockmapi.String("/dashboard/*"),
					Search:    knockmapi.String("tab=settings"),
				}},
				ActivationURLRules: []knockmapi.GuideActivationURLRuleParam{{
					Argument:  "/dashboard",
					Directive: knockmapi.GuideActivationURLRuleDirectiveAllow,
					Operator:  knockmapi.GuideActivationURLRuleOperatorContains,
					Variable:  knockmapi.GuideActivationURLRuleVariablePathname,
				}},
				Description: knockmapi.String("A guide to help users get started with the application"),
				GuideAudienceConditions: knockmapi.ConditionGroupUnionParam{
					OfConditionGroupAllMatch: &knockmapi.ConditionGroupAllMatchParam{
						All: []knockmapi.ConditionParam{{
							Operator: knockmapi.ConditionOperatorEqualTo,
							Variable: "recipient.property",
							Argument: knockmapi.String("some_property"),
						}},
					},
				},
				ScopedPerTenant:             knockmapi.Bool(true),
				Tags:                        []string{"string"},
				TargetAudienceKey:           knockmapi.String("target_audience_key"),
				TargetAudienceStrictTenancy: knockmapi.Bool(true),
				TargetPropertyConditions: knockmapi.ConditionGroupUnionParam{
					OfConditionGroupAllMatch: &knockmapi.ConditionGroupAllMatchParam{
						All: []knockmapi.ConditionParam{{
							Operator: knockmapi.ConditionOperatorEqualTo,
							Variable: "recipient.property",
							Argument: knockmapi.String("some_property"),
						}},
					},
				},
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

func TestGuideValidateWithOptionalParams(t *testing.T) {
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
	_, err := client.Guides.Validate(
		context.TODO(),
		"guide_key",
		knockmapi.GuideValidateParams{
			Guide: knockmapi.GuideRequestParam{
				ChannelKey: "in-app-guide",
				Name:       "Getting Started Guide",
				Steps: []knockmapi.GuideStepParam{{
					Ref:              "welcome-step",
					SchemaKey:        "tooltip",
					SchemaSemver:     "1.0.0",
					SchemaVariantKey: "default",
					JsonSchema: map[string]any{
						"additionalProperties": "bar",
						"properties":           "bar",
						"required":             "bar",
						"title":                "bar",
						"type":                 "bar",
					},
					Name: knockmapi.String("Welcome to the App"),
					Values: map[string]any{
						"text_field": "bar",
					},
				}},
				ActivationURLPatterns: []knockmapi.GuideActivationURLPatternParam{{
					Directive: knockmapi.GuideActivationURLPatternDirectiveAllow,
					Pathname:  knockmapi.String("/dashboard/*"),
					Search:    knockmapi.String("tab=settings"),
				}},
				ActivationURLRules: []knockmapi.GuideActivationURLRuleParam{{
					Argument:  "/dashboard",
					Directive: knockmapi.GuideActivationURLRuleDirectiveAllow,
					Operator:  knockmapi.GuideActivationURLRuleOperatorContains,
					Variable:  knockmapi.GuideActivationURLRuleVariablePathname,
				}},
				Description: knockmapi.String("A guide to help users get started with the application"),
				GuideAudienceConditions: knockmapi.ConditionGroupUnionParam{
					OfConditionGroupAllMatch: &knockmapi.ConditionGroupAllMatchParam{
						All: []knockmapi.ConditionParam{{
							Operator: knockmapi.ConditionOperatorEqualTo,
							Variable: "recipient.property",
							Argument: knockmapi.String("some_property"),
						}},
					},
				},
				ScopedPerTenant:             knockmapi.Bool(true),
				Tags:                        []string{"string"},
				TargetAudienceKey:           knockmapi.String("target_audience_key"),
				TargetAudienceStrictTenancy: knockmapi.Bool(true),
				TargetPropertyConditions: knockmapi.ConditionGroupUnionParam{
					OfConditionGroupAllMatch: &knockmapi.ConditionGroupAllMatchParam{
						All: []knockmapi.ConditionParam{{
							Operator: knockmapi.ConditionOperatorEqualTo,
							Variable: "recipient.property",
							Argument: knockmapi.String("some_property"),
						}},
					},
				},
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
