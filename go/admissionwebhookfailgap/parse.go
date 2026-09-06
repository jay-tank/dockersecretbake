package main

import (
	"bytes"
	"errors"
	"fmt"
	"io"

	"gopkg.in/yaml.v3"
)

// Webhook is one entry from a ValidatingWebhookConfiguration's or
// MutatingWebhookConfiguration's webhooks[] list.
type Webhook struct {
	// ConfigKind is "ValidatingWebhookConfiguration" or
	// "MutatingWebhookConfiguration" — the kind of the parent object this
	// webhook entry came from.
	ConfigKind string
	// ConfigName is the parent object's metadata.name.
	ConfigName string
	// Name is the webhook entry's own "name" field (e.g.
	// "validation.gatekeeper.sh"), distinct from ConfigName.
	Name string
	// FailurePolicyRaw is the literal value of failurePolicy as written in
	// the manifest, or "" if the field was absent entirely — the distinction
	// matters because absence resolves to the API version's default, which
	// callers apply via EffectiveFailurePolicy.
	FailurePolicyRaw string
}

// EffectiveFailurePolicy resolves the failurePolicy that the API server will
// actually enforce for this webhook, applying the documented default when
// the field was left unset.
//
// Verified default: for admissionregistration.k8s.io/v1 (the only served,
// non-deprecated version — v1beta1 was removed in Kubernetes 1.22), the
// Kubernetes API reference documents failurePolicy as defaulting to "Fail"
// when omitted. See DETAILS.md for the citations. admissionwebhookfailgap
// therefore treats an absent failurePolicy under apiVersion v1 as "Fail",
// NOT "Ignore" — only an explicit "Ignore" (or an unrecognized/pre-v1
// apiVersion, treated conservatively as unresolved-to-Fail here too, since
// v1beta1 is no longer valid on any supported cluster) triggers a finding.
func (w Webhook) EffectiveFailurePolicy() string {
	if w.FailurePolicyRaw == "" {
		return "Fail"
	}
	return w.FailurePolicyRaw
}

// Manifest is every recognized webhook configuration found across every YAML
// document in the input.
type Manifest struct {
	Webhooks []Webhook
}

type rawWebhookEntry struct {
	Name          string `yaml:"name"`
	FailurePolicy string `yaml:"failurePolicy"`
}

type rawObject struct {
	APIVersion string `yaml:"apiVersion"`
	Kind       string `yaml:"kind"`
	Metadata   struct {
		Name string `yaml:"name"`
	} `yaml:"metadata"`
	Webhooks []rawWebhookEntry `yaml:"webhooks"`
}

// ParseManifests parses one or more '---'-separated YAML documents into a
// Manifest. Documents that aren't ValidatingWebhookConfiguration or
// MutatingWebhookConfiguration are ignored. An object of a recognized kind
// with no webhooks[] entries contributes nothing.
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

		switch obj.Kind {
		case "ValidatingWebhookConfiguration", "MutatingWebhookConfiguration":
			for _, wh := range obj.Webhooks {
				m.Webhooks = append(m.Webhooks, Webhook{
					ConfigKind:       obj.Kind,
					ConfigName:       obj.Metadata.Name,
					Name:             wh.Name,
					FailurePolicyRaw: wh.FailurePolicy,
				})
			}
		}
	}

	return m, nil
}
