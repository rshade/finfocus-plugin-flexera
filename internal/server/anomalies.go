package server

import (
	"context"
	"math"
	"sort"
	"strings"
	"time"
	"unicode/utf8"

	unified "github.com/flexera-public/unified-go-client"
	pbc "github.com/rshade/finfocus-spec/sdk/go/proto/finfocus/v1"
	"google.golang.org/protobuf/types/known/timestamppb"
)

type anomalyCosts struct {
	expected float64
	observed float64
}

func (s *FlexeraServer) wantsAnomalies(req *pbc.GetRecommendationsRequest) bool {
	switch req.GetFilter().GetCategory() {
	case pbc.RecommendationCategory_RECOMMENDATION_CATEGORY_ANOMALY:
		return true
	case pbc.RecommendationCategory_RECOMMENDATION_CATEGORY_UNSPECIFIED:
		return s != nil && s.includeAnomalies
	case pbc.RecommendationCategory_RECOMMENDATION_CATEGORY_COST,
		pbc.RecommendationCategory_RECOMMENDATION_CATEGORY_PERFORMANCE,
		pbc.RecommendationCategory_RECOMMENDATION_CATEGORY_SECURITY,
		pbc.RecommendationCategory_RECOMMENDATION_CATEGORY_RELIABILITY,
		pbc.RecommendationCategory_RECOMMENDATION_CATEGORY_SUSTAINABILITY:
		return false
	default:
		return false
	}
}

func (s *FlexeraServer) anomalyRecommendations(
	ctx context.Context,
	req *pbc.GetRecommendationsRequest,
	currency string,
) ([]*pbc.Recommendation, error) {
	items, err := s.listAnomalies(ctx)
	if err != nil {
		return nil, err
	}
	visible := s.visibleAnomalies(req, items)
	costs, err := s.anomalyDetailCosts(ctx, visible, currency)
	if err != nil {
		return nil, err
	}
	period := projectionPeriod(req)
	out := make([]*pbc.Recommendation, 0, len(visible))
	for _, item := range visible {
		detail, ok := costs[item.Id]
		out = append(out, mapAnomaly(item, currency, period, detail, ok))
	}
	return out, nil
}

func (s *FlexeraServer) listAnomalies(ctx context.Context) ([]unified.BillAnalysisAnomaly, error) {
	now := time.Now().UTC()
	var all []unified.BillAnalysisAnomaly
	offset := int64(0)
	for range maxAnomalyIndexPages {
		result, err := s.api.AnomaliesIndex(ctx, anomalyIndexBody(offset, now))
		if err != nil {
			return nil, err
		}
		if result == nil || len(result.Anomalies) == 0 {
			return all, nil
		}
		all = append(all, result.Anomalies...)
		offset += int64(len(result.Anomalies))
		if anomalyPageDone(result, offset) {
			return all, nil
		}
	}
	return all, nil
}

func anomalyIndexBody(offset int64, now time.Time) unified.BillAnalysisIndexRequestBody {
	end := now.UTC().Truncate(hoursPerDay*time.Hour).AddDate(0, 0, 1)
	start := end.AddDate(0, 0, -anomalyLookbackDays)
	limit := int64(anomalyIndexPageSize)
	column := anomalyCostImpact
	order := unified.BillAnalysisIndexRequestBodySortOrderDesc
	return unified.BillAnalysisIndexRequestBody{
		StartAt:    start.Format(time.DateOnly),
		EndAt:      end.Format(time.DateOnly),
		Metric:     unified.BillAnalysisIndexRequestBodyMetricEffectiveCost,
		Limit:      &limit,
		Offset:     &offset,
		SortColumn: &column,
		SortOrder:  &order,
	}
}

func anomalyPageDone(result *unified.BillAnalysisAnomalyIndexResult, offset int64) bool {
	if result == nil || int64(len(result.Anomalies)) < anomalyIndexPageSize {
		return true
	}
	return result.Pagination.Total > 0 && offset >= result.Pagination.Total
}

func (s *FlexeraServer) visibleAnomalies(
	req *pbc.GetRecommendationsRequest,
	items []unified.BillAnalysisAnomaly,
) []unified.BillAnalysisAnomaly {
	excluded := idSet(req.GetExcludedRecommendationIds())
	include := req.GetIncludeDismissed()
	now := time.Now()
	out := make([]unified.BillAnalysisAnomaly, 0, len(items))
	for _, item := range items {
		if !anomalyUsable(item) || s.hideAnomaly(anomalyRecommendationID(item.Id), excluded, include, now) {
			continue
		}
		out = append(out, item)
	}
	sort.SliceStable(out, func(i, j int) bool {
		return anomalyLess(out[i], out[j])
	})
	return out
}

func anomalyLess(left, right unified.BillAnalysisAnomaly) bool {
	leftImpact := metricOrZero(left, anomalyCostImpact)
	rightImpact := metricOrZero(right, anomalyCostImpact)
	if leftImpact != rightImpact {
		return leftImpact > rightImpact
	}
	return left.Id < right.Id
}

func (s *FlexeraServer) hideAnomaly(
	id string,
	excluded map[string]struct{},
	includeDismissed bool,
	now time.Time,
) bool {
	if _, found := excluded[id]; found {
		return true
	}
	if includeDismissed {
		return false
	}
	return s.dismissalActive(id, now)
}

func (s *FlexeraServer) anomalyDetailCosts(
	ctx context.Context,
	items []unified.BillAnalysisAnomaly,
	currency string,
) (map[string]anomalyCosts, error) {
	limit := s.anomalyDetailLimit
	if limit <= 0 {
		limit = defaultAnomalyDetailLimit
	}
	if limit > len(items) {
		limit = len(items)
	}
	out := make(map[string]anomalyCosts, limit)
	for _, item := range items[:limit] {
		details, err := s.api.AnomalyDetails(ctx, item.Id)
		if err != nil {
			return nil, err
		}
		costs, ok := windowCosts(item, details, currency)
		if ok {
			out[item.Id] = costs
		}
	}
	return out, nil
}

func mapAnomaly(
	item unified.BillAnalysisAnomaly,
	currency, period string,
	costs anomalyCosts,
	haveCosts bool,
) *pbc.Recommendation {
	anomaly := &pbc.AnomalyAction{
		WindowStart: timestamppb.New(calendarDay(item.StartDate.Time)),
		AnomalyType: fitAnomalyText(item.Type),
		Metric:      fitAnomalyText(item.Metric),
		Dimensions:  anomalyDimensions(item.Dimensions),
	}
	if end, ok := anomalyWindowEnd(item); ok {
		anomaly.WindowEnd = timestamppb.New(end)
	}
	if !item.DetectionDate.IsZero() {
		detected := calendarDay(item.DetectionDate.Time)
		anomaly.DetectedAt = timestamppb.New(detected)
	}
	if dev, ok := item.Metrics[anomalyDeviationKey]; ok && finiteNumber(dev) {
		value := dev
		anomaly.Deviation = &value
	}
	applyAnomalyCosts(anomaly, costs, haveCosts)
	rec := &pbc.Recommendation{
		Id:          anomalyRecommendationID(item.Id),
		Category:    pbc.RecommendationCategory_RECOMMENDATION_CATEGORY_ANOMALY,
		ActionType:  pbc.RecommendationActionType_RECOMMENDATION_ACTION_TYPE_INVESTIGATE,
		Description: anomalyDescription(item),
		Source:      PluginName,
		Impact: &pbc.RecommendationImpact{
			EstimatedSavings: roundCurrency(metricOrZero(item, anomalyCostImpact), currency),
			Currency:         currency,
			ProjectionPeriod: period,
		},
		ActionDetail: &pbc.Recommendation_Anomaly{Anomaly: anomaly},
	}
	if !item.DetectionDate.IsZero() {
		rec.CreatedAt = timestamppb.New(calendarDay(item.DetectionDate.Time))
	}
	return rec
}

func applyAnomalyCosts(anomaly *pbc.AnomalyAction, costs anomalyCosts, haveCosts bool) {
	if anomaly == nil || !haveCosts {
		return
	}
	expected := costs.expected
	observed := costs.observed
	anomaly.ExpectedCost = &expected
	anomaly.ObservedCost = &observed
}

func windowCosts(
	item unified.BillAnalysisAnomaly,
	details *unified.BillAnalysisAnomalyDetails,
	currency string,
) (anomalyCosts, bool) {
	if details == nil {
		return anomalyCosts{}, false
	}
	start := calendarDay(item.StartDate.Time)
	var end *time.Time
	if item.EndDate != nil && !item.EndDate.IsZero() && !calendarDay(item.EndDate.Time).Before(start) {
		day := calendarDay(item.EndDate.Time)
		end = &day
	}
	var expected, observed float64
	for _, point := range details.TimeSeries {
		day := calendarDay(point.Date.Time)
		if day.Before(start) || (end != nil && day.After(*end)) {
			continue
		}
		expected += point.ExpectedCost
		observed += point.ActualCost
	}
	expected = roundCurrency(expected, currency)
	observed = roundCurrency(observed, currency)
	if !finiteNonNegative(expected) || !finiteNonNegative(observed) {
		return anomalyCosts{}, false
	}
	return anomalyCosts{expected: expected, observed: observed}, true
}

func anomalyUsable(item unified.BillAnalysisAnomaly) bool {
	if strings.TrimSpace(item.Id) == "" || item.StartDate == nil || item.StartDate.IsZero() {
		return false
	}
	if item.EndDate != nil && !item.EndDate.IsZero() {
		if calendarDay(item.EndDate.Time).Before(calendarDay(item.StartDate.Time)) {
			return false
		}
	}
	if impact, ok := item.Metrics[anomalyCostImpact]; ok && !finiteNumber(impact) {
		return false
	}
	return len(anomalyDimensions(item.Dimensions)) > 0
}

func anomalyWindowEnd(item unified.BillAnalysisAnomaly) (time.Time, bool) {
	if item.EndDate == nil || item.EndDate.IsZero() || item.StartDate == nil {
		return time.Time{}, false
	}
	end := calendarDay(item.EndDate.Time)
	if !end.After(calendarDay(item.StartDate.Time)) {
		return time.Time{}, false
	}
	return end, true
}

func anomalyDescription(item unified.BillAnalysisAnomaly) string {
	name := strings.TrimSpace(item.Name)
	extra := ""
	if item.Description != nil {
		extra = strings.TrimSpace(*item.Description)
	}
	if name == "" {
		return extra
	}
	if extra == "" {
		return name
	}
	return name + ": " + extra
}

func anomalyDimensions(src map[string]string) map[string]string {
	if len(src) == 0 {
		return nil
	}
	keys := make([]string, 0, len(src))
	for key, value := range src {
		if dimensionEntryOK(key, value) {
			keys = append(keys, key)
		}
	}
	sort.Strings(keys)
	if len(keys) > maxAnomalyDimensions {
		keys = keys[:maxAnomalyDimensions]
	}
	if len(keys) == 0 {
		return nil
	}
	out := make(map[string]string, len(keys))
	for _, key := range keys {
		out[key] = src[key]
	}
	return out
}

func dimensionEntryOK(key, value string) bool {
	if key == "" || len(key) > maxDimensionKeyLen || len(value) > maxDimensionValueLen || !utf8.ValidString(value) {
		return false
	}
	for i := range len(key) {
		if key[i] <= ' ' || key[i] > '~' {
			return false
		}
	}
	for i := range len(value) {
		if value[i] <= 0x1F || value[i] == 0x7F {
			return false
		}
	}
	return true
}

func fitAnomalyText(value string) string {
	if len(value) > maxAnomalyTextLen {
		return ""
	}
	return value
}

func metricOrZero(item unified.BillAnalysisAnomaly, key string) float64 {
	if item.Metrics == nil {
		return 0
	}
	return item.Metrics[key]
}

func finiteNumber(value float64) bool {
	return !math.IsNaN(value) && !math.IsInf(value, 0)
}

func finiteNonNegative(value float64) bool {
	return value >= 0 && finiteNumber(value)
}

func calendarDay(value time.Time) time.Time {
	utc := value.UTC()
	return time.Date(utc.Year(), utc.Month(), utc.Day(), 0, 0, 0, 0, time.UTC)
}

func anomalyRecommendationID(id string) string {
	return anomalyIDPrefix + id
}

func isAnomalyRecommendationID(id string) bool {
	return strings.HasPrefix(id, anomalyIDPrefix)
}
