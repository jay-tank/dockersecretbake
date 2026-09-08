//go:build ignore

package logging

import (
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

// buildLogger configures a sampled core for normal traffic and a separate,
// unsampled core for ErrorLevel-and-above records, combined via
// zapcore.NewTee. Error/fatal logs are never dropped by the sampler.
func buildLogger(sampled, errSink zapcore.WriteSyncer) *zap.Logger {
	sampledCore := zapcore.NewSamplerWithOptions(
		zapcore.NewCore(zapcore.NewJSONEncoder(zapcore.EncoderConfig{}), sampled, zapcore.InfoLevel),
		1, 100, 100,
	)

	errorCore := zapcore.NewCore(
		zapcore.NewJSONEncoder(zapcore.EncoderConfig{}),
		errSink,
		zap.LevelEnablerFunc(func(lvl zapcore.Level) bool {
			return lvl >= zapcore.ErrorLevel
		}),
	)

	core := zapcore.NewTee(sampledCore, errorCore)
	return zap.New(core)
}
