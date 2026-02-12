package mongo

import (
	"time"

	"go.mongodb.org/mongo-driver/bson"
)

// UnixToTime converts unix seconds to UTC time (for MongoDB ts range).
func UnixToTime(sec int64) time.Time {
	return time.Unix(sec, 0).UTC()
}

// TsRangeFromUnix builds a MongoDB "ts" match clause: $gte and $lte from unix seconds.
// If range is at least offsetSec long, endTime is adjusted by (intervalSec - offsetSec) for pipeline boundary.
// Uses time.Time directly; the driver encodes it as BSON DateTime.
func TsRangeFromUnix(dbStartUnix, startUnix, endUnix, intervalSec, offsetSec int64) bson.M {
	endAdj := endUnix
	if intervalSec <= 0 {
		intervalSec = 60
	}
	if offsetSec <= 0 {
		offsetSec = 60
	}
	if (endUnix - startUnix) >= offsetSec {
		endAdj = endUnix + (intervalSec - offsetSec)
	}
	return bson.M{
		"$gte": UnixToTime(dbStartUnix),
		"$lte": UnixToTime(endAdj),
	}
}
