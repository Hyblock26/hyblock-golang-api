package data

import (
	"testing"
)

func TestFindFirstMissingDate(t *testing.T) {
	interval := int64(60)
	redisData := []FundingRow{
		{OpenDate: 1000},
		{OpenDate: 1060},
		{OpenDate: 1120},
	}
	start := int64(1000)
	// end is exclusive: [1000, 1240) gives t = 1000, 1060, 1120, 1180
	end := int64(1240)

	got := FindFirstMissingDate(redisData, start, end, interval)
	if got == nil {
		t.Fatal("expected non-nil (missing 1180)")
	}
	if *got != 1180 {
		t.Errorf("first missing = %d, want 1180", *got)
	}

	// No gap: redis has 1000, 1060, 1120, 1180
	redisData2 := append(redisData, FundingRow{OpenDate: 1180})
	got2 := FindFirstMissingDate(redisData2, start, end, interval)
	if got2 != nil {
		t.Errorf("expected nil when no gap, got %d", *got2)
	}
}

func TestMergeDBRedisData(t *testing.T) {
	f1, f2 := 1.0, 2.0
	f3, f4 := 3.0, 4.0
	redisData := []FundingRow{
		{OpenDate: 1000, FundingRate: &f1},
		{OpenDate: 1060, FundingRate: &f2},
	}
	dbData := []FundingRow{
		{OpenDate: 1060, FundingRate: &f3}, // same ts: prefer DB
		{OpenDate: 1120, FundingRate: &f4},
	}
	merged := MergeDBRedisData(redisData, dbData)
	if len(merged) != 3 {
		t.Fatalf("len(merged) = %d, want 3", len(merged))
	}
	// Order: 1000 (R), 1060 (DB), 1120 (DB)
	if merged[0].OpenDate != 1000 || Float64Val(merged[0].FundingRate) != 1 {
		t.Errorf("merged[0] = %+v", merged[0])
	}
	if merged[1].OpenDate != 1060 || Float64Val(merged[1].FundingRate) != 3 {
		t.Errorf("merged[1] should be DB at 1060: %+v", merged[1])
	}
}

func TestAggregateNonNested(t *testing.T) {
	a1, a2, a3, a4 := 1.0, 2.0, 3.0, 4.0
	b10, b20, b30, b40 := 10.0, 20.0, 30.0, 40.0
	ex1 := []FundingRow{
		{OpenDate: 1000, FundingRate: &a1, IndicativeFundingRate: &b10},
		{OpenDate: 1060, FundingRate: &a2, IndicativeFundingRate: &b20},
	}
	ex2 := []FundingRow{
		{OpenDate: 1000, FundingRate: &a3, IndicativeFundingRate: &b30},
		{OpenDate: 1060, FundingRate: &a4, IndicativeFundingRate: &b40},
	}
	// end is exclusive: [1000, 1120) gives t = 1000, 1060
	agg := AggregateNonNested([][]FundingRow{ex1, ex2}, 1000, 1120, 60)
	if len(agg) != 2 {
		t.Fatalf("len(agg) = %d, want 2", len(agg))
	}
	if Float64Val(agg[0].FundingRate) != 4 || Float64Val(agg[0].IndicativeFundingRate) != 40 {
		t.Errorf("agg[0] = %+v", agg[0])
	}
	if Float64Val(agg[1].FundingRate) != 6 || Float64Val(agg[1].IndicativeFundingRate) != 60 {
		t.Errorf("agg[1] = %+v", agg[1])
	}
}
