package main

import (
	"bytes"
	"errors"
	"fmt"
	"io"

	"gopkg.in/yaml.v3"
)

// supportedAPIVersions are the batch apiVersions cronoverlapgap recognizes
// for kind: CronJob. batch/v1 is the only version served by any Kubernetes
// release still in support; batch/v1beta1 was removed entirely in
// Kubernetes 1.25 (June 2022) but is still accepted here so manifests
// written for older clusters (or not yet migrated) are still checked.
var supportedAPIVersions = map[string]bool{
	"batch/v1":      true,
	"batch/v1beta1": true,
}

// CronJob is the subset of a Kubernetes CronJob object cronoverlapgap needs.
type CronJob struct {
	Name                  string
	Namespace             string
	APIVersion            string
	Schedule              string
	ConcurrencyPolicy     string // "", "Allow", "Forbid", or "Replace" as written in the manifest
	ActiveDeadlineSeconds *int64
}

type rawCronJob struct {
	APIVersion string `yaml:"apiVersion"`
	Kind       string `yaml:"kind"`
	Metadata   struct {
		Name      string `yaml:"name"`
		Namespace string `yaml:"namespace"`
	} `yaml:"metadata"`
	Spec struct {
		Schedule          string `yaml:"schedule"`
		ConcurrencyPolicy string `yaml:"concurrencyPolicy"`
		JobTemplate       struct {
			Spec struct {
				ActiveDeadlineSeconds *int64 `yaml:"activeDeadlineSeconds"`
			} `yaml:"spec"`
		} `yaml:"jobTemplate"`
	} `yaml:"spec"`
}

const defaultNamespace = "default"

// ParseCronJobs parses one or more '---'-separated YAML documents and
// returns every kind: CronJob object found with a recognized batch
// apiVersion. Documents that aren't CronJobs, or that carry an
// unrecognized apiVersion, are ignored.
func ParseCronJobs(data []byte) ([]CronJob, error) {
	var jobs []CronJob
	dec := yaml.NewDecoder(bytes.NewReader(data))

	for {
		var raw rawCronJob
		err := dec.Decode(&raw)
		if err != nil {
			if errors.Is(err, io.EOF) {
				break
			}
			return nil, fmt.Errorf("parsing manifest document: %w", err)
		}
		if raw.Kind != "CronJob" {
			continue
		}
		if !supportedAPIVersions[raw.APIVersion] {
			continue
		}

		ns := raw.Metadata.Namespace
		if ns == "" {
			ns = defaultNamespace
		}

		jobs = append(jobs, CronJob{
			Name:                  raw.Metadata.Name,
			Namespace:             ns,
			APIVersion:            raw.APIVersion,
			Schedule:              raw.Spec.Schedule,
			ConcurrencyPolicy:     raw.Spec.ConcurrencyPolicy,
			ActiveDeadlineSeconds: raw.Spec.JobTemplate.Spec.ActiveDeadlineSeconds,
		})
	}

	return jobs, nil
}
