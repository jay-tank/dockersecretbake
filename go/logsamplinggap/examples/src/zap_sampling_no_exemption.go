//go:build ignore

package logging

import (
	"go.uber.org/zap"
)

// buildLogger configures a Zap logger with sampling applied uniformly
// across all levels. There is no level-based exemption anywhere in this
// file, so a fraction of ERROR/FATAL logs will be silently dropped.
func buildLogger() (*zap.Logger, error) {
	cfg := zap.Config{
		Level:    zap.NewAtomicLevelAt(zap.InfoLevel),
		Encoding: "json",
		Sampling: &zap.SamplingConfig{
			Initial:    100,
			Thereafter: 100,
		},
	}
	return cfg.Build()
}
