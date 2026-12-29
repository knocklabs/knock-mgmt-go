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

func TestAnalyticsMessagesWithOptionalParams(t *testing.T) {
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
	_, err := client.Analytics.Messages(context.TODO(), knockmapi.AnalyticsMessagesParams{
		Branch: knockmapi.String("feature-branch"),
		Broadcast: knockmapi.AnalyticsMessagesParamsBroadcastUnion{
			OfString: knockmapi.String("string"),
		},
		Channel: knockmapi.AnalyticsMessagesParamsChannelUnion{
			OfString: knockmapi.String("string"),
		},
		ChannelType: knockmapi.AnalyticsMessagesParamsChannelTypeUnion{
			OfAnalyticsMessagessChannelTypeString: knockmapi.String("email"),
		},
		DeliveryStatus: knockmapi.AnalyticsMessagesParamsDeliveryStatusUnion{
			OfAnalyticsMessagessDeliveryStatusString: knockmapi.String("sent"),
		},
		EndingAt:    knockmapi.Time(time.Now()),
		Environment: knockmapi.String("development"),
		Guide: knockmapi.AnalyticsMessagesParamsGuideUnion{
			OfString: knockmapi.String("string"),
		},
		StartingAt: knockmapi.Time(time.Now()),
		Tenant: knockmapi.AnalyticsMessagesParamsTenantUnion{
			OfString: knockmapi.String("string"),
		},
		Timezone: knockmapi.String("America/New_York"),
		Workflow: knockmapi.AnalyticsMessagesParamsWorkflowUnion{
			OfString: knockmapi.String("string"),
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
