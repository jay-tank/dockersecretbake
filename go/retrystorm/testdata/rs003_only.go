//go:build ignore

package testdata

import (
	"fmt"

	"github.com/avast/retry-go/v4"
)

// A construct with real backoff and jitter, but no visible Attempts cap —
// should trip only RS003 (warning), never a blocker.
func retryGoNoCapButSafeOtherwise() error {
	return retry.Do(
		func() error { return fmt.Errorf("boom") },
		retry.DelayType(retry.CombineDelay(retry.BackoffDelay, retry.RandomDelay)),
	)
}
