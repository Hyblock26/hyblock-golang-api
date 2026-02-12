package service

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"bitbucket.org/hyblock/go-api/pkg/constants"
	"bitbucket.org/hyblock/go-api/pkg/response"
)

const toolsHTTPTimeout = 15 * time.Second

// ProfilesToolService proxies to the products API profiles endpoint.
type ProfilesToolService struct {
	baseURL string
	client  *http.Client
}

func NewProfilesToolService(baseURL string) *ProfilesToolService {
	return &ProfilesToolService{
		baseURL: baseURL,
		client:  &http.Client{Timeout: toolsHTTPTimeout},
	}
}

// Get fetches from products API and returns the transformed profile response.
func (s *ProfilesToolService) Get(ctx context.Context, coin, exchange, lookback, profileType, precision string) (*response.ProfileToolResponseWrapper, int, error) {
	baseURL := strings.TrimSuffix(s.baseURL, "/")
	if baseURL == "" {
		return nil, http.StatusServiceUnavailable, fmt.Errorf("PRODUCTS_BASE_URL is not configured")
	}
	apiProfileType, ok := constants.ProfileTypeToAPI[profileType]
	if !ok {
		apiProfileType = profileType
	}
	precVal := "2"
	if p, err := strconv.Atoi(precision); err == nil {
		if p > 0 {
			precVal = strconv.Itoa(p - 1)
		} else {
			precVal = "noPrecision"
		}
	}
	u, _ := url.Parse(baseURL + "/oiprofile/v2/professional-api-v2")
	q := u.Query()
	q.Set("coin", coin)
	q.Set("lookback", lookback)
	q.Set("exchange", exchange)
	q.Set("profileType", apiProfileType)
	q.Set("precision", precVal)
	u.RawQuery = q.Encode()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u.String(), nil)
	if err != nil {
		return nil, 0, err
	}
	resp, err := s.client.Do(req)
	if err != nil {
		return nil, 0, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, resp.StatusCode, fmt.Errorf("profiles API returned %d", resp.StatusCode)
	}
	var raw struct {
		Data struct {
			StartDate   interface{} `json:"startDate"`
			LastUpdated interface{} `json:"lastUpdated"`
			Traces      []struct {
				Price interface{}   `json:"price"`
				X     []interface{} `json:"x"`
				Y     []interface{} `json:"y"`
				Y2    []interface{} `json:"y2"`
			} `json:"traces"`
		} `json:"data"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&raw); err != nil {
		return nil, 0, err
	}
	startSec := toUnixSeconds(raw.Data.StartDate)
	endSec := toUnixSeconds(raw.Data.LastUpdated)
	exchanges := []string{constants.ExchangeMapping[exchange]}
	if exchanges[0] == "" {
		exchanges[0] = exchange
	}
	out := &response.ProfileToolResponseWrapper{
		Data: response.ProfileToolResponseInner{
			CurrentPrice: 0,
			StartDate:    startSec,
			EndDate:      endSec,
			Data:         nil,
			Metadata: struct {
				Exchanges []string `json:"exchanges"`
			}{Exchanges: exchanges},
		},
	}
	if len(raw.Data.Traces) == 0 {
		return out, 0, nil
	}
	trace := raw.Data.Traces[0]
	out.Data.CurrentPrice = toFloat64(trace.Price)
	if len(trace.X) == 0 {
		return out, 0, nil
	}
	hasY2 := len(trace.Y2) > 0 && len(trace.Y2) >= len(trace.X)
	for i := 0; i < len(trace.X) && i < len(trace.Y); i++ {
		px := toFloat64(trace.X[i])
		py := toFloat64(trace.Y[i])
		pt := response.ProfileToolDataPoint{Price: px, Size: py}
		if hasY2 && i < len(trace.Y2) {
			s1 := toFloat64(trace.Y2[i])
			pt.Size1 = &s1
		}
		out.Data.Data = append(out.Data.Data, pt)
	}
	return out, 0, nil
}

// PositionHeatmapService proxies to the products API position-heatmap endpoint.
type PositionHeatmapService struct {
	baseURL string
	client  *http.Client
}

func NewPositionHeatmapService(baseURL string) *PositionHeatmapService {
	return &PositionHeatmapService{
		baseURL: baseURL,
		client:  &http.Client{Timeout: toolsHTTPTimeout},
	}
}

// Get fetches from products API and returns the transformed position heatmap response.
func (s *PositionHeatmapService) Get(ctx context.Context, coin, exchange, lookback, graphType string) (*response.PositionHeatmapResponse, int, error) {
	baseURL := strings.TrimSuffix(s.baseURL, "/")
	if baseURL == "" {
		return nil, http.StatusServiceUnavailable, fmt.Errorf("PRODUCTS_BASE_URL is not configured")
	}
	ticker := constants.GetSymbol(exchange, coin)
	lookbackAPI, ok := constants.PositionHeatmapLookbackToAPI[lookback]
	if !ok {
		lookbackAPI = "12_hours"
	}
	graphAPI, ok := constants.PositionHeatmapGraphTypeToAPI[graphType]
	if !ok {
		graphAPI = "open_interest"
	}
	u, _ := url.Parse(baseURL + "/position-heatmap/professional-api-v2")
	q := u.Query()
	q.Set("ticker", ticker)
	q.Set("exchange", exchange)
	q.Set("graph_type", graphAPI)
	q.Set("lookback", lookbackAPI)
	u.RawQuery = q.Encode()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u.String(), nil)
	if err != nil {
		return nil, 0, err
	}
	resp, err := s.client.Do(req)
	if err != nil {
		return nil, 0, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, resp.StatusCode, fmt.Errorf("position heatmap API returned %d", resp.StatusCode)
	}
	var raw struct {
		D struct {
			BucketList []float64       `json:"bucket_list"`
			Z          [][]interface{} `json:"z"`
		} `json:"d"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&raw); err != nil {
		return nil, 0, err
	}
	exchanges := []string{constants.ExchangeMapping[exchange]}
	if exchanges[0] == "" {
		exchanges[0] = exchange
	}
	result := &response.PositionHeatmapResponse{
		Data: nil,
		Metadata: struct {
			Exchanges []string `json:"exchanges"`
		}{Exchanges: exchanges},
	}
	buckets := raw.D.BucketList
	if len(buckets) == 0 {
		return result, 0, nil
	}
	// z_index per bucket: z[][0]=bucket_index, z[][2]=size
	zIdx := 0
	precisionLen := 2
	for bi := range buckets {
		startPrice := roundTo(buckets[bi], precisionLen)
		var endPrice float64
		if bi == 0 {
			lastBucket := buckets[len(buckets)-1]
			step := buckets[bi] - lastBucket
			endPrice = roundTo(buckets[bi]+step, precisionLen)
		} else {
			endPrice = roundTo(buckets[bi-1], precisionLen)
		}
		var size float64
		for zIdx < len(raw.D.Z) && int(toFloat64(raw.D.Z[zIdx][0])) == bi {
			size += toFloat64(raw.D.Z[zIdx][2])
			zIdx++
		}
		result.Data = append(result.Data, response.PositionHeatmapBucket{
			StartingPrice: startPrice,
			EndingPrice:   endPrice,
			Size:          size,
		})
	}
	return result, 0, nil
}

func toUnixSeconds(v interface{}) int64 {
	switch x := v.(type) {
	case float64:
		return int64(x)
	case int:
		return int64(x)
	case int64:
		return x
	case string:
		f, _ := strconv.ParseFloat(x, 64)
		return int64(f)
	default:
		return 0
	}
}

func toFloat64(v interface{}) float64 {
	switch x := v.(type) {
	case float64:
		return x
	case int:
		return float64(x)
	case int64:
		return float64(x)
	case string:
		f, _ := strconv.ParseFloat(x, 64)
		return f
	default:
		return 0
	}
}

func roundTo(f float64, decimals int) float64 {
	if decimals <= 0 {
		return f
	}
	pow := 1.0
	for i := 0; i < decimals; i++ {
		pow *= 10
	}
	return float64(int64(f*pow+0.5)) / pow
}
