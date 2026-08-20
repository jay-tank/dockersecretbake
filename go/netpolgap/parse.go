package main

import (
	"bytes"
	"errors"
	"fmt"
	"io"

	"gopkg.in/yaml.v3"
)

// LabelSelector is a minimal representation of a Kubernetes label selector —
// only matchLabels is supported, which covers the overwhelming majority of
// NetworkPolicy and Service selectors seen in the wild.
type LabelSelector struct {
	MatchLabels map[string]string `yaml:"matchLabels"`
}

// Matches reports whether a selector (given as matchLabels) selects an object
// carrying the given labels. LabelSelector is only used for
// NetworkPolicy.spec.podSelector, where an empty/nil selector is defined by
// Kubernetes to select every pod in the namespace (the standard way to write
// a "default deny"/"applies to all" policy) — so an empty selector here
// matches everything.
//
// This is deliberately the opposite of Service.spec.selector's empty-means-
// nothing semantics; Services use their own plain map[string]string selector
// and the separate selectorMatches helper in rules.go, not this type, so the
// two are never conflated.
func (s LabelSelector) Matches(labels map[string]string) bool {
	if len(s.MatchLabels) == 0 {
		return true
	}
	for k, v := range s.MatchLabels {
		if labels[k] != v {
			return false
		}
	}
	return true
}

// Workload is any object that produces Pods with labels: a bare Pod, or a
// Deployment/StatefulSet/DaemonSet/ReplicaSet whose pod template carries them.
type Workload struct {
	Kind      string
	Name      string
	Namespace string
	Labels    map[string]string
}

// Service is a Kubernetes Service that selects pods via spec.selector.
type Service struct {
	Name      string
	Namespace string
	Selector  map[string]string
}

// NetworkPolicy is a Kubernetes NetworkPolicy's namespace, name, and podSelector.
type NetworkPolicy struct {
	Name      string
	Namespace string
	PodSel    LabelSelector
}

// Manifest is every object netpolgap cares about, aggregated across every
// YAML document in the input.
type Manifest struct {
	Workloads       []Workload
	Services        []Service
	NetworkPolicies []NetworkPolicy
}

type rawObject struct {
	APIVersion string `yaml:"apiVersion"`
	Kind       string `yaml:"kind"`
	Metadata   struct {
		Name      string            `yaml:"name"`
		Namespace string            `yaml:"namespace"`
		Labels    map[string]string `yaml:"labels"`
	} `yaml:"metadata"`
	Spec struct {
		Selector    map[string]string `yaml:"selector"`
		PodSelector LabelSelector     `yaml:"podSelector"`
		Template    struct {
			Metadata struct {
				Labels map[string]string `yaml:"labels"`
			} `yaml:"metadata"`
		} `yaml:"template"`
	} `yaml:"spec"`
}

const defaultNamespace = "default"

// ParseManifests parses one or more '---'-separated YAML documents into a
// Manifest. Documents that aren't recognized Kubernetes kinds are ignored.
func ParseManifests(data []byte) (*Manifest, error) {
	m := &Manifest{}
	dec := yaml.NewDecoder(bytes.NewReader(data))

	for {
		var obj rawObject
		err := dec.Decode(&obj)
		if err != nil {
			if errors.Is(err, io.EOF) {
				break
			}
			return nil, fmt.Errorf("parsing manifest document: %w", err)
		}
		if obj.Kind == "" {
			continue
		}

		ns := obj.Metadata.Namespace
		if ns == "" {
			ns = defaultNamespace
		}

		switch obj.Kind {
		case "Pod":
			m.Workloads = append(m.Workloads, Workload{
				Kind: obj.Kind, Name: obj.Metadata.Name, Namespace: ns,
				Labels: obj.Metadata.Labels,
			})
		case "Deployment", "StatefulSet", "DaemonSet", "ReplicaSet":
			m.Workloads = append(m.Workloads, Workload{
				Kind: obj.Kind, Name: obj.Metadata.Name, Namespace: ns,
				Labels: obj.Spec.Template.Metadata.Labels,
			})
		case "Service":
			m.Services = append(m.Services, Service{
				Name: obj.Metadata.Name, Namespace: ns, Selector: obj.Spec.Selector,
			})
		case "NetworkPolicy":
			m.NetworkPolicies = append(m.NetworkPolicies, NetworkPolicy{
				Name: obj.Metadata.Name, Namespace: ns, PodSel: obj.Spec.PodSelector,
			})
		}
	}

	return m, nil
}
