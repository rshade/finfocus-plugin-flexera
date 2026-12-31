package flexeraapi

import (
	"context"
	"io"
	"net/http"
	"strings"
	"testing"

	flexera "github.com/flexera-public/unified-go-client"
)

type recordingTransport struct{ requests []*http.Request }

func (rt *recordingTransport) RoundTrip(r *http.Request) (*http.Response, error) {
	body := `{}`
	if strings.HasSuffix(r.URL.Path, "/oidc/token") {
		body = `{"access_token":"test","token_type":"Bearer","expires_in":3600}`
	} else {
		rt.requests = append(rt.requests, r)
	}
	return &http.Response{
		StatusCode: http.StatusOK,
		Header:     http.Header{"Content-Type": {"application/json"}},
		Body:       io.NopCloser(strings.NewReader(body)),
		Request:    r,
	}, nil
}

func TestNewRoutesOptimaRequestsToTheZoneHost(t *testing.T) {
	hosts := map[Zone]string{
		ZoneUS:   "api.optima.flexeraeng.com",
		ZoneEU:   "api.optima-eu.flexeraeng.com",
		ZoneAPAC: "api.optima-apac.flexeraeng.com",
	}
	// Only the request URL matters, so response decoding errors are ignored.
	calls := map[string]func(context.Context, Client){
		"costs/select": func(ctx context.Context, c Client) {
			_, _ = c.CostsSelect(ctx, CostsSelectRequest{
				BillingCenterIDs: []string{"bc"}, Metrics: []string{"m"}, Dimensions: []string{"d"}, Limit: 1,
			})
		},
		"currency": func(ctx context.Context, c Client) { _, _ = c.CurrencyCode(ctx) },
		"forecast": func(ctx context.Context, c Client) {
			_, _ = c.ForecastReport(ctx, ForecastRequest{
				BillingCenterIDs: []string{"bc"}, Dimensions: []string{"d"}, LookbackPeriod: 1,
			})
		},
		"recommendations": func(ctx context.Context, c Client) {
			_, _ = c.RecommendationsIndex(ctx, &flexera.OptimaRecommendationsRecommendationsIndexParams{})
		},
		"recommendation status": func(ctx context.Context, c Client) {
			_ = c.UpdateRecommendationStatus(ctx, flexera.OptimaRecommendationsRecommendationsUpdateStatusRequestBody{})
		},
		"anomalies": func(ctx context.Context, c Client) {
			_, _ = c.AnomaliesIndex(ctx, flexera.BillAnalysisIndexRequestBody{})
		},
		"anomaly details": func(ctx context.Context, c Client) {
			_, _ = c.AnomalyDetails(ctx, "anomaly-1")
		},
	}
	for zone, host := range hosts {
		for name, call := range calls {
			t.Run(string(zone)+" "+name, func(t *testing.T) {
				transport := &recordingTransport{}
				client, err := New(context.Background(), zone, 1,
					flexera.OAuthConfig{RefreshToken: "test"}, &http.Client{Transport: transport})
				if err != nil {
					t.Fatalf("New: %v", err)
				}
				call(context.Background(), client)
				if len(transport.requests) == 0 {
					t.Fatal("no request sent")
				}
				for _, r := range transport.requests {
					if r.URL.Host != host {
						t.Errorf("host = %q, want %q (%s)", r.URL.Host, host, r.URL.Path)
					}
					if got := r.Header.Get("Api-Version"); got != "1.0" {
						t.Errorf("Api-Version = %q, want 1.0", got)
					}
				}
			})
		}
	}
}

// The Optima routing option must leave budget requests on the gateway.
func TestNewKeepsBudgetRequestsOnTheGateway(t *testing.T) {
	hosts := map[Zone]string{
		ZoneUS:   "api.flexera.com",
		ZoneEU:   "api.flexera.eu",
		ZoneAPAC: "api.flexera.au",
	}
	calls := map[string]func(context.Context, Client){
		"budget index": func(ctx context.Context, c Client) { _, _ = c.BudgetIndex(ctx) },
		"budget show":  func(ctx context.Context, c Client) { _, _ = c.BudgetShow(ctx, "budget") },
	}
	for zone, host := range hosts {
		for name, call := range calls {
			t.Run(string(zone)+" "+name, func(t *testing.T) {
				transport := &recordingTransport{}
				client, err := New(context.Background(), zone, 1,
					flexera.OAuthConfig{RefreshToken: "test"}, &http.Client{Transport: transport})
				if err != nil {
					t.Fatalf("New: %v", err)
				}
				call(context.Background(), client)
				if len(transport.requests) == 0 {
					t.Fatal("no request sent")
				}
				for _, r := range transport.requests {
					if r.URL.Host != host {
						t.Errorf("host = %q, want %q (%s)", r.URL.Host, host, r.URL.Path)
					}
				}
			})
		}
	}
}
