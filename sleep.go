package bits

import (
	"math/rand/v2"
	"time"
)

// SleepRandom sleeps randomly between two durations
func SleepRandom(from, to time.Duration) {
	if from >= to {
		time.Sleep(from)
		return
	}

	minTime := int64(from)
	maxTime := int64(to)

	jitter := rand.Int64N(maxTime - minTime + 1) // nolint:gosec // strong random number not needed

	time.Sleep(time.Duration(minTime + jitter))
}
