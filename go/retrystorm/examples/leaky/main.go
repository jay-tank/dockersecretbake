//go:build ignore

// Package main is an intentionally unsafe example: every retry construct
// here trips at least one retrystorm finding. See examples/clean for the
// fixed versions of the same call sites. This file is a scan target only —
// it is not built as part of the module (it references retry libraries not
// in go.mod, deliberately, so the example stays dependency-free).
package main

import (
	"fmt"
	"time"

	"github.com/avast/retry-go/v4"
	"github.com/hashicorp/go-retryablehttp"
)

func fixedDelayRetry() error {
	// RS001: no DelayType at all -> retry-go's default is FixedDelay.
	return retry.Do(
		func() error { return fmt.Errorf("boom") },
		retry.Attempts(5),
	)
}

func backoffWithoutJitter() error {
	// RS002: exponential backoff configured, but no jitter combined in.
	return retry.Do(
		func() error { return fmt.Errorf("boom") },
		retry.DelayType(retry.BackoffDelay),
		retry.Attempts(5),
	)
}

func unboundedAttempts() error {
	// RS003: Attempts(0) means unlimited retries in retry-go.
	return retry.Do(
		func() error { return fmt.Errorf("boom") },
		retry.DelayType(retry.CombineDelay(retry.BackoffDelay, retry.RandomDelay)),
		retry.Attempts(0),
	)
}

func fixedRetryableHTTP() *retryablehttp.Client {
	client := retryablehttp.NewClient()
	client.RetryWaitMin = 2 * time.Second
	client.RetryWaitMax = 2 * time.Second
	client.RetryMax = 5
	return client
}

func handRolledFixedSleep() error {
	var err error
	for i := 0; i < 5; i++ {
		err = fmt.Errorf("boom")
		if err == nil {
			return nil
		}
		time.Sleep(500 * time.Millisecond)
	}
	return err
}
