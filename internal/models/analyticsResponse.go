package models

type AnalyticsResponse struct {
	Sum          float64 `json:"sum"`
	Avg          float64 `json:"avg"`
	Count        int64   `json:"count"`
	Median       float64 `json:"median"`
	Percentile90 float64 `json:"percentile_90"`
}
