package main

import (
	"os"
	"testing"
)

func TestExtractPlanConfigHash_Deterministic(t *testing.T) {
	data, err := os.ReadFile("testdata/plan.json")
	if err != nil {
		t.Fatal(err)
	}

	h1, err := ExtractPlanConfigHash(data)
	if err != nil {
		t.Fatal(err)
	}
	h2, err := ExtractPlanConfigHash(data)
	if err != nil {
		t.Fatal(err)
	}
	if h1 != h2 {
		t.Fatalf("hash not deterministic: %s != %s", h1, h2)
	}
	if h1 == "" {
		t.Fatal("expected non-empty hash")
	}
}

func TestExtractPlanConfigHash_ChangesWithExpressionValue(t *testing.T) {
	data, err := os.ReadFile("testdata/plan.json")
	if err != nil {
		t.Fatal(err)
	}
	base, err := ExtractPlanConfigHash(data)
	if err != nil {
		t.Fatal(err)
	}

	changed := []byte(`{
		"configuration": {
			"root_module": {
				"resources": [
					{
						"address": "aws_s3_bucket.example",
						"mode": "managed",
						"type": "aws_s3_bucket",
						"name": "example",
						"expressions": {"bucket": {"constant_value": "a-different-bucket"}}
					}
				],
				"module_calls": {}
			}
		}
	}`)
	changedHash, err := ExtractPlanConfigHash(changed)
	if err != nil {
		t.Fatal(err)
	}
	if changedHash == base {
		t.Fatal("expected hash to change when expression value changes")
	}
}

func TestExtractPlanConfigHash_ModuleOrderDoesNotMatter(t *testing.T) {
	a := []byte(`{"configuration":{"root_module":{"resources":[],"module_calls":{
		"b":{"module":{"resources":[{"address":"x.b","mode":"managed","type":"x","name":"b","expressions":{}}],"module_calls":{}}},
		"a":{"module":{"resources":[{"address":"x.a","mode":"managed","type":"x","name":"a","expressions":{}}],"module_calls":{}}}
	}}}}`)
	b := []byte(`{"configuration":{"root_module":{"resources":[],"module_calls":{
		"a":{"module":{"resources":[{"address":"x.a","mode":"managed","type":"x","name":"a","expressions":{}}],"module_calls":{}}},
		"b":{"module":{"resources":[{"address":"x.b","mode":"managed","type":"x","name":"b","expressions":{}}],"module_calls":{}}}
	}}}}`)

	ha, err := ExtractPlanConfigHash(a)
	if err != nil {
		t.Fatal(err)
	}
	hb, err := ExtractPlanConfigHash(b)
	if err != nil {
		t.Fatal(err)
	}
	if ha != hb {
		t.Fatalf("expected order-independent hash, got %s != %s", ha, hb)
	}
}

func TestExtractPlanConfigHash_MissingConfiguration(t *testing.T) {
	_, err := ExtractPlanConfigHash([]byte(`{"format_version": "1.2"}`))
	if err == nil {
		t.Fatal("expected error for plan JSON without configuration.root_module")
	}
}

func TestExtractPlanConfigHash_InvalidJSON(t *testing.T) {
	_, err := ExtractPlanConfigHash([]byte(`not json`))
	if err == nil {
		t.Fatal("expected error for invalid JSON")
	}
}
