package main

import "testing"

func TestScanK8sManifest_ExtractsDeploymentImage(t *testing.T) {
	content := []byte(`
apiVersion: apps/v1
kind: Deployment
metadata:
  name: app
spec:
  template:
    spec:
      containers:
        - name: app
          image: registry.example.com/app:1.2.3
`)
	refs, hasPolicy := ScanK8sManifest("deployment.yaml", content)
	if hasPolicy {
		t.Fatalf("expected hasPolicy=false")
	}
	if len(refs) != 1 || refs[0].Image != "registry.example.com/app:1.2.3" {
		t.Fatalf("unexpected refs: %+v", refs)
	}
	if refs[0].Kind != "Deployment" || refs[0].Name != "app" {
		t.Fatalf("unexpected kind/name: %+v", refs[0])
	}
}

func TestScanK8sManifest_DetectsKyvernoClusterImagePolicy(t *testing.T) {
	content := []byte(`
apiVersion: kyverno.io/v1
kind: ClusterImagePolicy
metadata:
  name: require-signed
spec:
  images:
    - glob: "*"
`)
	refs, hasPolicy := ScanK8sManifest("policy.yaml", content)
	if !hasPolicy {
		t.Fatalf("expected hasPolicy=true")
	}
	if len(refs) != 0 {
		t.Fatalf("expected no workload image refs, got %+v", refs)
	}
}

func TestScanK8sManifest_DetectsConnaisseurImagePolicy(t *testing.T) {
	content := []byte(`
apiVersion: connaisseur.securesystemsengineering.com/v1
kind: ImagePolicy
metadata:
  name: default
`)
	_, hasPolicy := ScanK8sManifest("policy.yaml", content)
	if !hasPolicy {
		t.Fatalf("expected hasPolicy=true")
	}
}

func TestScanK8sManifest_KyvernoClusterPolicyWithVerifyImagesCounts(t *testing.T) {
	content := []byte(`
apiVersion: kyverno.io/v1
kind: ClusterPolicy
metadata:
  name: verify-images
spec:
  rules:
    - name: check-image
      verifyImages:
        - imageReferences:
            - "registry.example.com/*"
`)
	_, hasPolicy := ScanK8sManifest("policy.yaml", content)
	if !hasPolicy {
		t.Fatalf("expected hasPolicy=true for ClusterPolicy with verifyImages")
	}
}

func TestScanK8sManifest_PlainClusterPolicyDoesNotCount(t *testing.T) {
	content := []byte(`
apiVersion: kyverno.io/v1
kind: ClusterPolicy
metadata:
  name: add-labels
spec:
  rules:
    - name: add-label
      mutate:
        patchStrategicMerge:
          metadata:
            labels:
              team: platform
`)
	_, hasPolicy := ScanK8sManifest("policy.yaml", content)
	if hasPolicy {
		t.Fatalf("expected hasPolicy=false for unrelated ClusterPolicy")
	}
}

func TestScanK8sManifest_TrivialScratchImageSkipped(t *testing.T) {
	content := []byte(`
apiVersion: apps/v1
kind: Pod
metadata:
  name: app
spec:
  containers:
    - name: app
      image: scratch
`)
	refs, _ := ScanK8sManifest("pod.yaml", content)
	if len(refs) != 0 {
		t.Fatalf("expected trivial 'scratch' image to be skipped, got %+v", refs)
	}
}

func TestScanK8sManifest_SkipsTemplatedManifests(t *testing.T) {
	content := []byte(`
apiVersion: apps/v1
kind: Deployment
metadata:
  name: {{ .Release.Name }}
spec:
  template:
    spec:
      containers:
        - name: app
          image: "{{ .Values.image.repository }}:{{ .Values.image.tag }}"
`)
	refs, hasPolicy := ScanK8sManifest("templated.yaml", content)
	if refs != nil || hasPolicy {
		t.Fatalf("expected templated manifest to be skipped entirely, got refs=%+v hasPolicy=%v", refs, hasPolicy)
	}
}
