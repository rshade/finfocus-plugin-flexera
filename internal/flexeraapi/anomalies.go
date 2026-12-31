package flexeraapi

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strings"

	flexera "github.com/flexera-public/unified-go-client"
)

// AnomaliesIndex calls Bill Analysis POST /v2/anomalies.
func (c *clientImpl) AnomaliesIndex(
	ctx context.Context,
	body flexera.BillAnalysisIndexRequestBody,
) (*flexera.BillAnalysisAnomalyIndexResult, error) {
	resp, err := doWithRetry(
		ctx,
		c.retryPolicy(),
		func(ctx context.Context) (*flexera.BillAnalysisAnomaliesIndexResponse, int, http.Header, error) {
			return c.anomaliesIndexOnce(ctx, body)
		},
	)
	if err != nil {
		return nil, RedactError(fmt.Errorf("anomalies index call failed: %w", err))
	}
	if resp == nil || resp.StatusCode() != http.StatusOK || resp.JSON200 == nil {
		return nil, anomalyIndexErr(resp)
	}
	return resp.JSON200, nil
}

func (c *clientImpl) anomaliesIndexOnce(
	ctx context.Context,
	body flexera.BillAnalysisIndexRequestBody,
) (*flexera.BillAnalysisAnomaliesIndexResponse, int, http.Header, error) {
	org, err := optimaOrgID(c.org)
	if err != nil {
		return nil, 0, nil, err
	}
	resp, err := c.client.BillAnalysisAnomaliesIndexWithResponse(ctx, int64(org), body)
	if err != nil || resp == nil {
		return nil, 0, nil, err
	}
	return resp, resp.StatusCode(), headerOf(resp.HTTPResponse), nil
}

// AnomalyDetails calls Bill Analysis GET /v2/anomalies/{id}.
func (c *clientImpl) AnomalyDetails(
	ctx context.Context,
	id string,
) (*flexera.BillAnalysisAnomalyDetails, error) {
	if strings.TrimSpace(id) == "" {
		return nil, errors.New("anomaly id is required")
	}
	resp, err := doWithRetry(
		ctx,
		c.retryPolicy(),
		func(ctx context.Context) (*flexera.BillAnalysisAnomaliesSummaryResponse, int, http.Header, error) {
			return c.anomalyDetailsOnce(ctx, id)
		},
	)
	if err != nil {
		return nil, RedactError(fmt.Errorf("anomaly details call failed: %w", err))
	}
	if resp == nil || resp.StatusCode() != http.StatusOK || resp.JSON200 == nil {
		return nil, anomalyDetailsErr(resp)
	}
	return resp.JSON200, nil
}

func (c *clientImpl) anomalyDetailsOnce(
	ctx context.Context,
	id string,
) (*flexera.BillAnalysisAnomaliesSummaryResponse, int, http.Header, error) {
	org, err := optimaOrgID(c.org)
	if err != nil {
		return nil, 0, nil, err
	}
	resp, err := c.client.BillAnalysisAnomaliesSummaryWithResponse(ctx, int64(org), id)
	if err != nil || resp == nil {
		return nil, 0, nil, err
	}
	return resp, resp.StatusCode(), headerOf(resp.HTTPResponse), nil
}

func anomalyIndexErr(resp *flexera.BillAnalysisAnomaliesIndexResponse) error {
	if resp == nil {
		return errors.New("anomalies/index returned an empty response")
	}
	return statusErr("anomalies/index", resp.StatusCode(), resp.Body)
}

func anomalyDetailsErr(resp *flexera.BillAnalysisAnomaliesSummaryResponse) error {
	if resp == nil {
		return errors.New("anomalies/summary returned an empty response")
	}
	return statusErr("anomalies/summary", resp.StatusCode(), resp.Body)
}
