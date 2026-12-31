package flexeraapi

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"

	flexera "github.com/flexera-public/unified-go-client"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestAnomaliesIndexAndDetails(t *testing.T) {
	indexBody := flexera.BillAnalysisIndexRequestBody{
		StartAt: "2026-01-01",
		EndAt:   "2026-04-01",
		Metric:  flexera.BillAnalysisIndexRequestBodyMetricEffectiveCost,
	}

	t.Run("index retries 429 and returns anomalies", func(t *testing.T) {
		var hits atomic.Int32
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if hits.Add(1) == 1 {
				w.Header().Set("Retry-After", "0")
				w.WriteHeader(http.StatusTooManyRequests)
				_, _ = io.WriteString(w, "refresh_token="+sampleRefresh)
				return
			}
			assert.Equal(t, http.MethodPost, r.Method)
			assert.Contains(t, r.URL.Path, "/bill-analysis/orgs/12345/v2/anomalies")
			assert.NotContains(t, r.URL.Path, "/anomalies/report")
			w.Header().Set("Content-Type", "application/json")
			payload := flexera.BillAnalysisAnomalyIndexResult{
				Anomalies: []flexera.BillAnalysisAnomaly{{
					Id:     "a-1",
					Name:   "Spike",
					Metric: "EffectiveCost",
					Type:   "cost spike",
				}},
				Pagination: flexera.BillAnalysisPagination{Total: 1},
			}
			require.NoError(t, json.NewEncoder(w).Encode(payload))
		}))
		t.Cleanup(server.Close)

		got, err := staticClient(t, server.URL).AnomaliesIndex(context.Background(), indexBody)
		require.NoError(t, err)
		require.NotNil(t, got)
		require.Len(t, got.Anomalies, 1)
		assert.Equal(t, "a-1", got.Anomalies[0].Id)
		assert.Equal(t, int32(2), hits.Load())
	})

	t.Run("detail 400 is not retried and redacts", func(t *testing.T) {
		var hits atomic.Int32
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			hits.Add(1)
			assert.Equal(t, http.MethodGet, r.Method)
			assert.Contains(t, r.URL.Path, "/v2/anomalies/a-1")
			w.WriteHeader(http.StatusBadRequest)
			_, _ = io.WriteString(w, "client_secret="+sampleSecret)
		}))
		t.Cleanup(server.Close)

		got, err := staticClient(t, server.URL).AnomalyDetails(context.Background(), "a-1")
		require.Error(t, err)
		assert.Nil(t, got)
		assert.Equal(t, int32(1), hits.Load())
		assert.NotContains(t, err.Error(), sampleSecret)
	})

	t.Run("detail returns the time series", func(t *testing.T) {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			payload := flexera.BillAnalysisAnomalyDetails{
				Summary: flexera.BillAnalysisAnomaly{Id: "a-1", Name: "Spike"},
				TimeSeries: []flexera.BillAnalysisAnomalyTimeseriesPoint{{
					ActualCost:   4,
					ExpectedCost: 1,
				}},
			}
			require.NoError(t, json.NewEncoder(w).Encode(payload))
		}))
		t.Cleanup(server.Close)

		got, err := staticClient(t, server.URL).AnomalyDetails(context.Background(), "a-1")
		require.NoError(t, err)
		require.Len(t, got.TimeSeries, 1)
		assert.Equal(t, 4.0, got.TimeSeries[0].ActualCost)
	})

	t.Run("empty id is rejected", func(t *testing.T) {
		_, err := staticClient(t, "http://127.0.0.1:1").AnomalyDetails(context.Background(), " ")
		require.Error(t, err)
	})
}
