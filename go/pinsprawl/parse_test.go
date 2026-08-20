package main

import "testing"

func TestScanDir_Conflict(t *testing.T) {
	res, err := ScanDir("testdata/conflict")
	if err != nil {
		t.Fatalf("ScanDir: %v", err)
	}
	if len(res.Pins) != 4 {
		t.Fatalf("expected 4 pins, got %d: %+v", len(res.Pins), res.Pins)
	}
	if len(res.Modules) != 2 {
		t.Fatalf("expected 2 modules, got %d: %+v", len(res.Modules), res.Modules)
	}
}

func TestParseFile_Basic(t *testing.T) {
	content := `
terraform {
  required_version = ">= 1.5.0"
  required_providers {
    aws = {
      source  = "hashicorp/aws"
      version = "~> 5.0"
    }
  }
}
`
	pins, mod := parseFile(content, "modA", "modA/versions.tf")
	if mod == nil || mod.RequiredVersion != ">= 1.5.0" {
		t.Fatalf("expected required_version, got %+v", mod)
	}
	if len(pins) != 1 {
		t.Fatalf("expected 1 pin, got %d", len(pins))
	}
	p := pins[0]
	if p.Name != "aws" || p.Source != "hashicorp/aws" || p.Version != "~> 5.0" || !p.HasEntry {
		t.Fatalf("unexpected pin: %+v", p)
	}
}

func TestParseFile_NoTerraformBlock(t *testing.T) {
	pins, mod := parseFile("resource \"aws_instance\" \"x\" {}\n", "modA", "modA/main.tf")
	if mod != nil {
		t.Fatalf("expected nil module info, got %+v", mod)
	}
	if len(pins) != 0 {
		t.Fatalf("expected no pins, got %+v", pins)
	}
}
