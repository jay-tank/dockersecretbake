package main

// Severity is how a Finding should affect the CLI's exit code.
type Severity string

const (
	Blocker Severity = "blocker"
	Warning Severity = "warning"
)

// Finding is one signature-verification gap detected in a pipeline file or
// Kubernetes manifest.
type Finding struct {
	Code     string   `json:"code"`
	Severity Severity `json:"severity"`
	File     string   `json:"file"`
	Line     int      `json:"line,omitempty"`
	Message  string   `json:"message"`
}

// triggerKeywords are the shell/command substrings that mean "this pipeline
// step delivers or deploys a container image" — the point at which an
// unverified image becomes a real supply-chain exposure.
var triggerKeywords = []string{
	"docker push",
	"docker run",
	"kubectl apply",
	"helm install",
	"helm upgrade",
}

// cosignKeywords are the substrings that mean "a signature was checked
// somewhere in this file before the image was used." Any one of these
// anywhere in the file suppresses SV001 for that file, per the v0.1 spec
// (whole-file gate, not step-ordered).
var cosignKeywords = []string{
	"cosign verify",
}

// policyKinds are Kubernetes/Helm resource kinds that represent an
// admission-time (or CI-time) image-signature enforcement policy. Finding
// one anywhere in the scanned directory tree suppresses SV002 for every
// image reference in that tree.
var policyKinds = []string{
	"clusterimagepolicy",      // Kyverno
	"imageverificationpolicy", // Kyverno (newer policy CRD name)
	"imagepolicy",             // Connaisseur
}

// trivialImages are image values that are never worth flagging — local
// dev-only or placeholder references that are never actually pulled from a
// registry or deployed as-is.
var trivialImages = map[string]bool{
	"scratch": true,
	"":        true,
}
