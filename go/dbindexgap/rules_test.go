package main

import "testing"

func TestCheckSchemaDI001Unindexed(t *testing.T) {
	schema := Schema{
		ForeignKeys: []ForeignKey{
			{Table: "orders", Column: "user_id", ReferencedTbl: "users", File: "b.sql", Line: 2},
		},
		Indexes: []IndexLike{
			{Table: "users", Columns: []string{"id"}, Kind: "primary_key"},
		},
	}
	findings := CheckSchema(schema)
	if len(findings) != 1 || findings[0].Code != "DI001" || findings[0].Severity != Blocker {
		t.Fatalf("expected 1 DI001 blocker finding, got %+v", findings)
	}
}

func TestCheckSchemaCleanWhenIndexAddedLater(t *testing.T) {
	schema := Schema{
		ForeignKeys: []ForeignKey{
			{Table: "orders", Column: "user_id", ReferencedTbl: "users", File: "a.sql", Line: 1},
		},
		Indexes: []IndexLike{
			{Table: "orders", Columns: []string{"user_id"}, Kind: "index", File: "z_later.sql", Line: 1},
		},
	}
	findings := CheckSchema(schema)
	if len(findings) != 0 {
		t.Fatalf("expected no findings, got %+v", findings)
	}
}

func TestCheckSchemaDI002NonLeadingColumn(t *testing.T) {
	schema := Schema{
		ForeignKeys: []ForeignKey{
			{Table: "line_items", Column: "user_id", ReferencedTbl: "users", File: "a.sql", Line: 3},
		},
		Indexes: []IndexLike{
			{Table: "line_items", Columns: []string{"order_id", "user_id"}, Kind: "index", File: "a.sql", Line: 5},
		},
	}
	findings := CheckSchema(schema)
	if len(findings) != 1 || findings[0].Code != "DI002" || findings[0].Severity != Warning {
		t.Fatalf("expected 1 DI002 warning finding, got %+v", findings)
	}
}

func TestCheckSchemaLeadingColumnOfCompositeIndexIsClean(t *testing.T) {
	schema := Schema{
		ForeignKeys: []ForeignKey{
			{Table: "line_items", Column: "user_id", ReferencedTbl: "users", File: "a.sql", Line: 3},
		},
		Indexes: []IndexLike{
			{Table: "line_items", Columns: []string{"user_id", "order_id"}, Kind: "index", File: "a.sql", Line: 5},
		},
	}
	findings := CheckSchema(schema)
	if len(findings) != 0 {
		t.Fatalf("expected no findings when FK is the leading column, got %+v", findings)
	}
}

func TestCheckSchemaSelfReferencingPrimaryKeyNotFlagged(t *testing.T) {
	schema := Schema{
		ForeignKeys: []ForeignKey{
			{Table: "categories", Column: "id", ReferencedTbl: "categories", File: "a.sql", Line: 1, SelfReferenced: true},
		},
		Indexes: []IndexLike{
			{Table: "categories", Columns: []string{"id"}, Kind: "primary_key", File: "a.sql", Line: 1},
		},
	}
	findings := CheckSchema(schema)
	if len(findings) != 0 {
		t.Fatalf("expected no findings for self-referencing PK column, got %+v", findings)
	}
}

func TestCheckSchemaUniqueConstraintCoversFK(t *testing.T) {
	schema := Schema{
		ForeignKeys: []ForeignKey{
			{Table: "profiles", Column: "user_id", ReferencedTbl: "users", File: "a.sql", Line: 2},
		},
		Indexes: []IndexLike{
			{Table: "profiles", Columns: []string{"user_id"}, Kind: "unique", File: "a.sql", Line: 2},
		},
	}
	findings := CheckSchema(schema)
	if len(findings) != 0 {
		t.Fatalf("expected no findings, UNIQUE constraint implicitly indexes column, got %+v", findings)
	}
}
