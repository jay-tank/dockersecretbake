package main

import "testing"

func TestCheckZap_FlagsUnexemptedSampling(t *testing.T) {
	f := SourceFile{Path: "logging.go", Content: `
package logging

import "go.uber.org/zap"

func build() {
	cfg := zap.Config{
		Sampling: &zap.SamplingConfig{Initial: 100, Thereafter: 100},
	}
	_ = cfg
}
`}
	findings := checkZap(f)
	if len(findings) != 1 {
		t.Fatalf("expected 1 finding, got %d: %+v", len(findings), findings)
	}
	if findings[0].Rule != "LS001" || findings[0].Severity != Blocker {
		t.Errorf("unexpected finding: %+v", findings[0])
	}
}

func TestCheckZap_ExemptsWithLevelGate(t *testing.T) {
	f := SourceFile{Path: "logging.go", Content: `
package logging

import (
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

func build() {
	cfg := zap.Config{
		Sampling: &zap.SamplingConfig{Initial: 100, Thereafter: 100},
	}
	_ = cfg
	enabler := func(lvl zapcore.Level) bool {
		return lvl >= zapcore.ErrorLevel
	}
	_ = enabler
}
`}
	if findings := checkZap(f); len(findings) != 0 {
		t.Errorf("expected no findings, got %+v", findings)
	}
}

func TestCheckZap_ExemptsWithTeeUnsampledErrorCore(t *testing.T) {
	f := SourceFile{Path: "logging.go", Content: `
package logging

import (
	"go.uber.org/zap/zapcore"
)

func build() zapcore.Core {
	sampled := zapcore.NewSamplerWithOptions(nil, 1, 100, 100)
	return zapcore.NewTee(sampled, errorCore())
}

func errorCore() zapcore.Core {
	return nil // ErrorLevel-only, unsampled
}
`}
	if findings := checkZap(f); len(findings) != 0 {
		t.Errorf("expected no findings, got %+v", findings)
	}
}

func TestCheckZap_IgnoresNonGoFiles(t *testing.T) {
	f := SourceFile{Path: "logging.py", Content: `Sampling: &zap.SamplingConfig{}`}
	if findings := checkZap(f); len(findings) != 0 {
		t.Errorf("expected no findings for non-.go file, got %+v", findings)
	}
}

func TestCheckZap_IgnoresFilesWithoutSamplingConstruct(t *testing.T) {
	f := SourceFile{Path: "logging.go", Content: `
package logging

import "go.uber.org/zap"

func build() (*zap.Logger, error) {
	return zap.NewProduction()
}
`}
	if findings := checkZap(f); len(findings) != 0 {
		t.Errorf("expected no findings, got %+v", findings)
	}
}

func TestCheckPythonFilter_FlagsNoBypass(t *testing.T) {
	f := SourceFile{Path: "filt.py", Content: `
import logging
import random


class SamplingFilter(logging.Filter):
    def filter(self, record):
        if random.random() < 0.9:
            return False
        return True
`}
	findings := checkPythonFilter(f)
	if len(findings) != 1 {
		t.Fatalf("expected 1 finding, got %d: %+v", len(findings), findings)
	}
	if findings[0].Rule != "LS002" || findings[0].Severity != Warning {
		t.Errorf("unexpected finding: %+v", findings[0])
	}
}

func TestCheckPythonFilter_ExemptsWithEarlyBypass(t *testing.T) {
	f := SourceFile{Path: "filt.py", Content: `
import logging
import random


class SamplingFilter(logging.Filter):
    def filter(self, record):
        if record.levelno >= logging.ERROR:
            return True
        if random.random() < 0.9:
            return False
        return True
`}
	if findings := checkPythonFilter(f); len(findings) != 0 {
		t.Errorf("expected no findings, got %+v", findings)
	}
}

func TestCheckPythonFilter_IgnoresBypassAfterRandomCheck(t *testing.T) {
	// The bypass exists but comes after the probabilistic drop, so an
	// ERROR record can still be dropped before ever reaching it.
	f := SourceFile{Path: "filt.py", Content: `
import logging
import random


class SamplingFilter(logging.Filter):
    def filter(self, record):
        if random.random() < 0.9:
            return False
        if record.levelno >= logging.ERROR:
            return True
        return True
`}
	findings := checkPythonFilter(f)
	if len(findings) != 1 {
		t.Fatalf("expected 1 finding (bypass too late), got %d: %+v", len(findings), findings)
	}
}

func TestCheckPythonFilter_IgnoresNonFilterClasses(t *testing.T) {
	f := SourceFile{Path: "thing.py", Content: `
import random


class Thing:
    def filter(self, record):
        if random.random() < 0.5:
            return False
        return True
`}
	if findings := checkPythonFilter(f); len(findings) != 0 {
		t.Errorf("expected no findings, got %+v", findings)
	}
}

func TestCheckOtelConfig_FlagsLowRatioWithoutOverride(t *testing.T) {
	f := SourceFile{Path: "config.yaml", Content: "processors:\n  logs:\n    sample_rate: 0.1\n"}
	findings := checkOtelConfig(f)
	if len(findings) != 1 {
		t.Fatalf("expected 1 finding, got %d: %+v", len(findings), findings)
	}
	if findings[0].Rule != "LS002" || findings[0].Severity != Warning {
		t.Errorf("unexpected finding: %+v", findings[0])
	}
}

func TestCheckOtelConfig_ExemptsWithErrorOverride(t *testing.T) {
	f := SourceFile{Path: "config.yaml", Content: "processors:\n  logs:\n    sample_rate: 0.1\n    error_sample_rate: 1.0\n"}
	if findings := checkOtelConfig(f); len(findings) != 0 {
		t.Errorf("expected no findings, got %+v", findings)
	}
}

func TestCheckOtelConfig_IgnoresFullRatio(t *testing.T) {
	f := SourceFile{Path: "config.yaml", Content: "sampler: 1.0\n"}
	if findings := checkOtelConfig(f); len(findings) != 0 {
		t.Errorf("expected no findings, got %+v", findings)
	}
}

func TestCheckAll_CombinesAllRules(t *testing.T) {
	files := []SourceFile{
		{Path: "a.go", Content: `
package a
import "go.uber.org/zap"
func build() { _ = zap.Config{Sampling: &zap.SamplingConfig{}} }
`},
		{Path: "b.py", Content: `
import logging
import random
class F(logging.Filter):
    def filter(self, record):
        if random.random() < 0.5:
            return False
        return True
`},
	}
	findings := CheckAll(files)
	if len(findings) != 2 {
		t.Fatalf("expected 2 findings, got %d: %+v", len(findings), findings)
	}
}
