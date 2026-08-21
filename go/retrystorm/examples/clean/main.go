//go:build ignore

// Package main is the safe counterpart to examples/leaky: every retry
// construct here has exponential backoff, jitter (where applicable), and a
// finite attempts cap, so retrystorm reports zero findings against it. This
// file is a scan target only — it is not built as part of the module.
package main

import (
	"fmt"
	"time"

	"github.com/avast/retry-go/v4"
	"github.com/hashicorp/go-retryablehttp"
)

func safeRetryGo() error {
	return retry.Do(
		func() error { return fmt.Errorf("boom") },
		retry.DelayType(retry.CombineDelay(retry.BackoffDelay, retry.RandomDelay)),
		retry.Attempts(5),
	)
}

func safeRetryableHTTP() *retryablehttp.Client {
	client := retryablehttp.NewClient()
	client.RetryWaitMin = 1 * time.Second
	client.RetryWaitMax = 30 * time.Second
	client.RetryMax = 4
	return client
}

func safeHandRolledLoop() error {
	var err error
	for i := 0; i < 5; i++ {
		err = fmt.Errorf("boom")
		if err == nil {
			return nil
		}
		// Wait duration grows with the attempt index instead of being a
		// fixed value repeated on every iteration.
		time.Sleep(time.Duration(i+1) * 250 * time.Millisecond)
	}
	return err
}
