package data

// Float64Ptr returns a pointer to f; used when building rows with present values.
func Float64Ptr(f float64) *float64 { return &f }

// Float64Val returns the value of p, or 0 if p is nil; used when aggregating.
func Float64Val(p *float64) float64 {
	if p == nil {
		return 0
	}
	return *p
}

// ReverseSlice reverses the slice in place.
func ReverseSlice[T any](s []T) {
	for i, j := 0, len(s)-1; i < j; i, j = i+1, j-1 {
		s[i], s[j] = s[j], s[i]
	}
}

// FindFirstMissingDateBy returns the first timestamp in [startTime, endTime) not covered by rows
// when iterating by interval. endTime is exclusive. Rows must be sorted by openDate ascending.
// getOpenDate extracts the openDate (unix seconds) from a row.
func FindFirstMissingDateBy[T any](rows []T, startTime, endTime, interval int64, getOpenDate func(T) int64) *int64 {
	var idx int
	for t := startTime; t < endTime; t += interval {
		if idx >= len(rows) {
			return &t
		}
		if getOpenDate(rows[idx]) != t {
			return &t
		}
		idx++
	}
	return nil
}

// MergeByOpenDate merges two slices of rows sorted by openDate, preferring dbData when openDate matches (DB wins).
// getOpenDate extracts the openDate (unix seconds) from a row.
func MergeByOpenDate[T any](redisData, dbData []T, getOpenDate func(T) int64) []T {
	var out []T
	ri, di := 0, 0
	for ri < len(redisData) || di < len(dbData) {
		if di >= len(dbData) {
			out = append(out, redisData[ri])
			ri++
			continue
		}
		if ri >= len(redisData) {
			out = append(out, dbData[di])
			di++
			continue
		}
		r, d := redisData[ri], dbData[di]
		rd, dd := getOpenDate(r), getOpenDate(d)
		if rd == dd {
			out = append(out, d)
			ri++
			di++
		} else if rd < dd {
			out = append(out, r)
			ri++
		} else {
			out = append(out, d)
			di++
		}
	}
	return out
}
