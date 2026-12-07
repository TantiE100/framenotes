package testsupport

import (
	"sync/atomic"
	"time"
)

var (
	ticks atomic.Int64
	epoch = time.Date(2026, 12, 1, 12, 0, 0, 0, time.UTC)
)

func Now() time.Time {
	return epoch.Add(time.Duration(ticks.Add(1)) * time.Second)
}
