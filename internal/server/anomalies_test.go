package server

import (
	"context"
	"math"
	"strings"
	"testing"
	"time"

	unified "github.com/flexera-public/unified-go-client"
	openapi_types "github.com/oapi-codegen/runtime/types"
	"github.com/rshade/finfocus-spec/sdk/go/pluginsdk"
	pbc "github.com/rshade/finfocus-spec/sdk/go/proto/finfocus/v1"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func TestGetRecommendationsLeavesAnomaliesOff(t *testing.T) {
	api := &fakeAPI{anomalies: []unified.BillAnalysisAnomaly{sampleAnomaly(t, "a-1", "2026-02-01", "2026-02-03", 10)}}
	srv := newTestServer(t, "nam")
	srv.UseCostAPI(api, nil, "")
	resp, err := srv.GetRecommendations(context.Background(), &pbc.GetRecommendationsRequest{})
	if err != nil {
		t.Fatalf("GetRecommendations: %v", err)
	}
	if api.anomalyCalls != 0 || len(resp.GetRecommendations()) != 0 {
		t.Fatalf("calls=%d rows=%d", api.anomalyCalls, len(resp.GetRecommendations()))
	}
}

func TestGetRecommendationsMapsAnomalies(t *testing.T) {
	item := sampleAnomaly(t, "a-1", "2026-02-01", "2026-02-05", 1.235)
	item.Name = "Spike"
	desc := "cpu"
	item.Description = &desc
	item.Type = "cost spike"
	item.Metric = "EffectiveCost"
	item.Dimensions = map[string]string{"vendor": "aws", "service": "ec2"}
	item.Metrics["deviation"] = -2.5
	item.DetectionDate = mustDay(t, "2026-03-01")
	outside := seriesPoint(t, "2026-01-15", 9, 9)
	inside := seriesPoint(t, "2026-02-02", 5, 2)
	last := seriesPoint(t, "2026-02-05", 1, 1)
	api := &fakeAPI{
		recommendations: []unified.OptimaRecommendationsRecommendationResultResponse{{
			Id: "opt-1", Savings: 3, ResourceID: "i-1",
			Status: string(unified.OptimaRecommendationsRecommendationsIndexParamsStatusesActive),
		}},
		anomalies: []unified.BillAnalysisAnomaly{item},
		anomalyDetails: map[string]*unified.BillAnalysisAnomalyDetails{
			"a-1": {TimeSeries: []unified.BillAnalysisAnomalyTimeseriesPoint{outside, inside, last}},
		},
	}
	srv := anomalyServer(t, api, 10)
	resp, err := srv.GetRecommendations(context.Background(), &pbc.GetRecommendationsRequest{})
	if err != nil {
		t.Fatalf("GetRecommendations: %v", err)
	}
	if len(resp.GetRecommendations()) != 2 {
		t.Fatalf("rows = %d", len(resp.GetRecommendations()))
	}
	got := resp.GetRecommendations()[1]
	if err := pluginsdk.ValidateRecommendation(got); err != nil {
		t.Fatalf("validate: %v", err)
	}
	if got.GetId() != "flexera-anomaly:a-1" || got.GetDescription() != "Spike: cpu" || got.GetSource() != PluginName {
		t.Fatalf("identity = %#v", got)
	}
	if got.GetCategory() != pbc.RecommendationCategory_RECOMMENDATION_CATEGORY_ANOMALY {
		t.Fatalf("category = %s", got.GetCategory())
	}
	if got.GetActionType() != pbc.RecommendationActionType_RECOMMENDATION_ACTION_TYPE_INVESTIGATE {
		t.Fatalf("action = %s", got.GetActionType())
	}
	if got.GetImpact().GetEstimatedSavings() != 1.24 || got.GetImpact().GetCurrency() != "USD" {
		t.Fatalf("impact = %#v", got.GetImpact())
	}
	anomaly := got.GetAnomaly()
	if anomaly.GetWindowStart().AsTime().Format(time.DateOnly) != "2026-02-01" {
		t.Fatalf("window_start = %s", anomaly.GetWindowStart())
	}
	if anomaly.GetWindowEnd().AsTime().Format(time.DateOnly) != "2026-02-05" {
		t.Fatalf("window_end = %s", anomaly.GetWindowEnd())
	}
	if anomaly.GetExpectedCost() != 3 || anomaly.GetObservedCost() != 6 {
		t.Fatalf("costs expected=%v observed=%v", anomaly.GetExpectedCost(), anomaly.GetObservedCost())
	}
	if anomaly.ExpectedCost == nil || anomaly.ObservedCost == nil {
		t.Fatal("cost pointers are unset")
	}
	if anomaly.GetDeviation() != -2.5 || anomaly.GetDeviationUnit() != "" {
		t.Fatalf("deviation = %v %q", anomaly.GetDeviation(), anomaly.GetDeviationUnit())
	}
	if anomaly.GetAnomalyType() != "cost spike" || anomaly.GetMetric() != "EffectiveCost" {
		t.Fatalf("type/metric = %q %q", anomaly.GetAnomalyType(), anomaly.GetMetric())
	}
	if anomaly.GetDimensions()["vendor"] != "aws" || got.GetCreatedAt().AsTime().Format(time.DateOnly) != "2026-03-01" {
		t.Fatalf("dimensions or created_at = %#v", got)
	}
	if len(api.anomalyBodies) != 1 ||
		api.anomalyBodies[0].Metric != unified.BillAnalysisIndexRequestBodyMetricEffectiveCost {
		t.Fatalf("index body = %#v", api.anomalyBodies)
	}
	start, err := time.Parse(time.DateOnly, api.anomalyBodies[0].StartAt)
	if err != nil {
		t.Fatal(err)
	}
	end, err := time.Parse(time.DateOnly, api.anomalyBodies[0].EndAt)
	if err != nil {
		t.Fatal(err)
	}
	if end.Sub(start) != anomalyLookbackDays*hoursPerDay*time.Hour {
		t.Fatalf("window = %s to %s", api.anomalyBodies[0].StartAt, api.anomalyBodies[0].EndAt)
	}
}

func TestGetRecommendationsAnomalyRules(t *testing.T) {
	negative := sampleAnomaly(t, "neg", "2026-02-01", "2026-02-03", -1.235)
	sameDay := sampleAnomaly(t, "same", "2026-02-01", "2026-02-01", 2)
	missingStart := sampleAnomaly(t, "nostart", "2026-02-01", "2026-02-03", 4)
	missingStart.StartDate = nil
	backwards := sampleAnomaly(t, "back", "2026-02-03", "2026-02-01", 4)
	noDims := sampleAnomaly(t, "nodim", "2026-02-01", "2026-02-03", 4)
	noDims.Dimensions = map[string]string{" bad": "x"}
	nonFinite := sampleAnomaly(t, "nan", "2026-02-01", "2026-02-03", math.NaN())
	longType := sampleAnomaly(t, "long", "2026-02-01", "2026-02-03", 1)
	longType.Type = strings.Repeat("t", maxAnomalyTextLen+1)
	negativeSum := sampleAnomaly(t, "negsum", "2026-02-01", "2026-02-03", 8)
	api := &fakeAPI{
		anomalies: []unified.BillAnalysisAnomaly{
			negative, sameDay, missingStart, backwards, noDims, nonFinite, longType, negativeSum,
		},
		anomalyDetails: map[string]*unified.BillAnalysisAnomalyDetails{
			"negsum": {TimeSeries: []unified.BillAnalysisAnomalyTimeseriesPoint{
				seriesPoint(t, "2026-02-02", -5, 1),
			}},
		},
	}
	srv := anomalyServer(t, api, 10)
	resp, err := srv.GetRecommendations(context.Background(), &pbc.GetRecommendationsRequest{})
	if err != nil {
		t.Fatalf("GetRecommendations: %v", err)
	}
	byID := map[string]*pbc.Recommendation{}
	for _, rec := range resp.GetRecommendations() {
		byID[rec.GetId()] = rec
		if err := pluginsdk.ValidateRecommendation(rec); err != nil {
			t.Fatalf("validate %s: %v", rec.GetId(), err)
		}
	}
	for _, id := range []string{"nostart", "back", "nodim", "nan"} {
		if _, ok := byID["flexera-anomaly:"+id]; ok {
			t.Fatalf("%s was returned", id)
		}
	}
	if byID["flexera-anomaly:neg"].GetImpact().GetEstimatedSavings() != -1.24 {
		t.Fatalf("negative savings = %v", byID["flexera-anomaly:neg"].GetImpact().GetEstimatedSavings())
	}
	if byID["flexera-anomaly:same"].GetAnomaly().GetWindowEnd() != nil {
		t.Fatal("same-day window_end was set")
	}
	if byID["flexera-anomaly:same"].GetAnomaly().GetWindowStart() == nil {
		t.Fatal("same-day window_start missing")
	}
	if byID["flexera-anomaly:long"].GetAnomaly().GetAnomalyType() != "" {
		t.Fatal("long type was copied")
	}
	sum := byID["flexera-anomaly:negsum"].GetAnomaly()
	if sum.ExpectedCost != nil || sum.ObservedCost != nil {
		t.Fatalf("negative sum was set: %#v", sum)
	}
}

func TestGetRecommendationsCapsAnomalyDetail(t *testing.T) {
	low := sampleAnomaly(t, "low", "2026-02-01", "2026-02-02", 1)
	high := sampleAnomaly(t, "high", "2026-02-01", "2026-02-02", 50)
	mid := sampleAnomaly(t, "mid", "2026-02-01", "2026-02-02", 10)
	api := &fakeAPI{
		anomalies: []unified.BillAnalysisAnomaly{low, high, mid},
		anomalyDetails: map[string]*unified.BillAnalysisAnomalyDetails{
			"high": {TimeSeries: []unified.BillAnalysisAnomalyTimeseriesPoint{seriesPoint(t, "2026-02-01", 4, 1)}},
			"mid":  {TimeSeries: []unified.BillAnalysisAnomalyTimeseriesPoint{seriesPoint(t, "2026-02-01", 9, 9)}},
			"low":  {TimeSeries: []unified.BillAnalysisAnomalyTimeseriesPoint{seriesPoint(t, "2026-02-01", 9, 9)}},
		},
	}
	srv := anomalyServer(t, api, 1)
	resp, err := srv.GetRecommendations(context.Background(), &pbc.GetRecommendationsRequest{})
	if err != nil {
		t.Fatalf("GetRecommendations: %v", err)
	}
	if len(api.anomalyDetailCalls) != 1 || api.anomalyDetailCalls[0] != "high" {
		t.Fatalf("detail calls = %#v", api.anomalyDetailCalls)
	}
	if len(resp.GetRecommendations()) != 3 {
		t.Fatalf("rows = %d", len(resp.GetRecommendations()))
	}
	if resp.GetRecommendations()[0].GetId() != "flexera-anomaly:high" {
		t.Fatalf("order = %s", resp.GetRecommendations()[0].GetId())
	}
	if resp.GetRecommendations()[0].GetAnomaly().ExpectedCost == nil {
		t.Fatal("top anomaly has no expected cost")
	}
	for _, rec := range resp.GetRecommendations()[1:] {
		if rec.GetAnomaly().ExpectedCost != nil || rec.GetAnomaly().GetWindowStart() == nil {
			t.Fatalf("uncapped row = %#v", rec.GetAnomaly())
		}
	}
}

func TestDismissAnomalyMakesNoFlexeraWrite(t *testing.T) {
	api := &fakeAPI{anomalies: []unified.BillAnalysisAnomaly{
		sampleAnomaly(t, "keep", "2026-02-01", "2026-02-02", 2),
		sampleAnomaly(t, "drop", "2026-02-01", "2026-02-02", 9),
	}}
	srv := anomalyServer(t, api, 1)
	dismissed, err := srv.DismissRecommendation(context.Background(), &pbc.DismissRecommendationRequest{
		RecommendationId: "flexera-anomaly:drop",
	})
	if err != nil {
		t.Fatalf("DismissRecommendation: %v", err)
	}
	if !dismissed.GetSuccess() || len(api.statusUpdates) != 0 {
		t.Fatalf("success=%v updates=%d", dismissed.GetSuccess(), len(api.statusUpdates))
	}
	after, err := srv.GetRecommendations(context.Background(), &pbc.GetRecommendationsRequest{})
	if err != nil {
		t.Fatalf("GetRecommendations: %v", err)
	}
	if len(after.GetRecommendations()) != 1 || after.GetRecommendations()[0].GetId() != "flexera-anomaly:keep" {
		t.Fatalf("after = %#v", after.GetRecommendations())
	}
	included, err := srv.GetRecommendations(
		context.Background(),
		&pbc.GetRecommendationsRequest{IncludeDismissed: true},
	)
	if err != nil {
		t.Fatalf("include: %v", err)
	}
	if len(included.GetRecommendations()) != 2 {
		t.Fatalf("included = %d", len(included.GetRecommendations()))
	}
	hidden, err := srv.GetRecommendations(context.Background(), &pbc.GetRecommendationsRequest{
		IncludeDismissed:          true,
		ExcludedRecommendationIds: []string{"flexera-anomaly:drop"},
	})
	if err != nil {
		t.Fatalf("excluded: %v", err)
	}
	if len(hidden.GetRecommendations()) != 1 {
		t.Fatalf("excluded rows = %d", len(hidden.GetRecommendations()))
	}
}

func TestGetRecommendationsPagesMixedRows(t *testing.T) {
	api := &fakeAPI{
		recommendations: []unified.OptimaRecommendationsRecommendationResultResponse{{
			Id: "opt-1", Savings: 1, ResourceID: "i-1",
			Status: string(unified.OptimaRecommendationsRecommendationsIndexParamsStatusesActive),
		}},
		anomalies: []unified.BillAnalysisAnomaly{
			sampleAnomaly(t, "b", "2026-02-01", "2026-02-02", 1),
			sampleAnomaly(t, "a", "2026-02-01", "2026-02-02", 10),
		},
	}
	srv := anomalyServer(t, api, 1)
	first, err := srv.GetRecommendations(context.Background(), &pbc.GetRecommendationsRequest{PageSize: 2})
	if err != nil {
		t.Fatalf("first: %v", err)
	}
	if len(first.GetRecommendations()) != 2 || first.GetNextPageToken() != "2" {
		t.Fatalf("first = %#v token %q", idsOf(first), first.GetNextPageToken())
	}
	if first.GetRecommendations()[0].GetId() != "opt-1" ||
		first.GetRecommendations()[1].GetId() != "flexera-anomaly:a" {
		t.Fatalf("order = %v", idsOf(first))
	}
	second, err := srv.GetRecommendations(context.Background(), &pbc.GetRecommendationsRequest{
		PageSize: 2, PageToken: first.GetNextPageToken(),
	})
	if err != nil {
		t.Fatalf("second: %v", err)
	}
	if len(second.GetRecommendations()) != 1 || second.GetRecommendations()[0].GetId() != "flexera-anomaly:b" {
		t.Fatalf("second = %v", idsOf(second))
	}
	if second.GetNextPageToken() != "" {
		t.Fatalf("token = %q", second.GetNextPageToken())
	}
}

func TestGetRecommendationsAnomalyCategoryFilter(t *testing.T) {
	api := &fakeAPI{
		recommendations: []unified.OptimaRecommendationsRecommendationResultResponse{{
			Id: "opt-1", Savings: 1, ResourceID: "i-1",
			Status: string(unified.OptimaRecommendationsRecommendationsIndexParamsStatusesActive),
		}},
		anomalies: []unified.BillAnalysisAnomaly{sampleAnomaly(t, "a-1", "2026-02-01", "2026-02-02", 4)},
	}
	srv := newTestServer(t, "nam")
	srv.UseCostAPI(api, nil, "")
	resp, err := srv.GetRecommendations(context.Background(), &pbc.GetRecommendationsRequest{
		Filter: &pbc.RecommendationFilter{Category: pbc.RecommendationCategory_RECOMMENDATION_CATEGORY_ANOMALY},
	})
	if err != nil {
		t.Fatalf("GetRecommendations: %v", err)
	}
	if api.anomalyCalls == 0 || len(resp.GetRecommendations()) != 1 {
		t.Fatalf("calls=%d rows=%d", api.anomalyCalls, len(resp.GetRecommendations()))
	}
	if resp.GetRecommendations()[0].GetId() != "flexera-anomaly:a-1" {
		t.Fatalf("id = %s", resp.GetRecommendations()[0].GetId())
	}

	srv.UseAnomalies(true, 1)
	api.anomalyCalls = 0
	costOnly, err := srv.GetRecommendations(context.Background(), &pbc.GetRecommendationsRequest{
		Filter: &pbc.RecommendationFilter{Category: pbc.RecommendationCategory_RECOMMENDATION_CATEGORY_COST},
	})
	if err != nil {
		t.Fatalf("cost filter: %v", err)
	}
	if api.anomalyCalls != 0 || len(costOnly.GetRecommendations()) != 1 ||
		costOnly.GetRecommendations()[0].GetId() != "opt-1" {
		t.Fatalf("calls=%d rows=%v", api.anomalyCalls, idsOf(costOnly))
	}
}

func TestAnomalyFailuresAndPaging(t *testing.T) {
	api := &fakeAPI{anomalyErr: context.DeadlineExceeded}
	srv := anomalyServer(t, api, 1)
	_, err := srv.GetRecommendations(context.Background(), &pbc.GetRecommendationsRequest{})
	if status.Code(err) != codes.DeadlineExceeded {
		t.Fatalf("code = %s", status.Code(err))
	}

	items := make([]unified.BillAnalysisAnomaly, anomalyIndexPageSize+1)
	for i := range items {
		items[i].Id = "x"
	}
	api = &fakeAPI{anomalies: items}
	srv = anomalyServer(t, api, 1)
	got, err := srv.listAnomalies(context.Background())
	if err != nil || len(got) != len(items) || api.anomalyCalls != 2 {
		t.Fatalf("len=%d calls=%d err=%v", len(got), api.anomalyCalls, err)
	}
	if !anomalyPageDone(nil, 0) {
		t.Fatal("nil page")
	}
}

func anomalyServer(t *testing.T, api *fakeAPI, detailLimit int) *FlexeraServer {
	t.Helper()
	srv := newTestServer(t, "nam")
	srv.UseCostAPI(api, nil, "")
	srv.UseAnomalies(true, detailLimit)
	return srv
}

func sampleAnomaly(t *testing.T, id, start, end string, impact float64) unified.BillAnalysisAnomaly {
	t.Helper()
	startDay := mustDay(t, start)
	endDay := mustDay(t, end)
	return unified.BillAnalysisAnomaly{
		Id:            id,
		Name:          id,
		DetectionDate: mustDay(t, "2026-03-01"),
		StartDate:     &startDay,
		EndDate:       &endDay,
		Metric:        "EffectiveCost",
		Type:          "cost spike",
		Dimensions:    map[string]string{"vendor": "aws"},
		Metrics:       map[string]float64{anomalyCostImpact: impact},
	}
}

func seriesPoint(t *testing.T, day string, actual, expected float64) unified.BillAnalysisAnomalyTimeseriesPoint {
	t.Helper()
	return unified.BillAnalysisAnomalyTimeseriesPoint{
		Date:         mustDay(t, day),
		ActualCost:   actual,
		ExpectedCost: expected,
	}
}

func mustDay(t *testing.T, day string) openapi_types.Date {
	t.Helper()
	parsed, err := time.Parse(time.DateOnly, day)
	if err != nil {
		t.Fatalf("day %s: %v", day, err)
	}
	return openapi_types.Date{Time: parsed}
}

func idsOf(resp *pbc.GetRecommendationsResponse) []string {
	out := make([]string, 0, len(resp.GetRecommendations()))
	for _, rec := range resp.GetRecommendations() {
		out = append(out, rec.GetId())
	}
	return out
}
