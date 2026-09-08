package main

import "fmt"

// Severity is how a Finding should affect the CLI's exit code.
type Severity string

const (
	Blocker Severity = "blocker"
	Warning Severity = "warning"
)

// Finding is one unindexed (or weakly indexed) foreign-key column.
type Finding struct {
	Code     string   `json:"code"`
	Severity Severity `json:"severity"`
	Message  string   `json:"message"`
	Table    string   `json:"table"`
	Column   string   `json:"column"`
	File     string   `json:"file"`
	Line     int      `json:"line"`
}

// CheckSchema cross-references every foreign-key column found in the
// cumulative migration set against every index-like structure (CREATE
// INDEX, PRIMARY KEY, UNIQUE) found ANYWHERE in that same set, and returns
// every Finding, sorted for deterministic output.
//
// Coverage rules:
//   - A FK column that is the LEADING column of any index-like structure on
//     its table needs nothing further — it is efficiently served.
//   - A FK column that appears in an index-like structure's column list but
//     NOT as the leading column is only weakly covered (DI002): a composite
//     index on (other_col, fk_col) does not serve a lookup filtered by
//     fk_col alone, since B-tree indexes are only efficiently searchable as
//     a prefix of their column list.
//   - A FK column that appears in no index-like structure at all is DI001.
func CheckSchema(schema Schema) []Finding {
	var findings []Finding

	for _, fk := range schema.ForeignKeys {
		if fk.SelfReferenced && isPrimaryKeyColumn(schema, fk.Table, fk.Column) {
			// A self-referencing FK on the table's own primary key column is
			// always indexed via the primary key itself.
			continue
		}

		leading := false
		anywhere := false
		for _, ix := range schema.Indexes {
			if ix.Table != fk.Table || len(ix.Columns) == 0 {
				continue
			}
			for pos, c := range ix.Columns {
				if c != fk.Column {
					continue
				}
				anywhere = true
				if pos == 0 {
					leading = true
				}
			}
		}

		if leading {
			continue
		}

		if anywhere {
			findings = append(findings, Finding{
				Code:     "DI002",
				Severity: Warning,
				Table:    fk.Table,
				Column:   fk.Column,
				File:     fk.File,
				Line:     fk.Line,
				Message: fmt.Sprintf(
					"foreign key %s.%s references %s but is only covered as a NON-leading column of a composite index — a composite index only efficiently serves lookups on a PREFIX of its column list, so queries and ON DELETE CASCADE scans filtered by %s alone will not use it; add a dedicated index with %s as the leading column if this FK is looked up or cascaded on its own",
					fk.Table, fk.Column, fk.ReferencedTbl, fk.Column, fk.Column,
				),
			})
			continue
		}

		findings = append(findings, Finding{
			Code:     "DI001",
			Severity: Blocker,
			Table:    fk.Table,
			Column:   fk.Column,
			File:     fk.File,
			Line:     fk.Line,
			Message: fmt.Sprintf(
				"foreign key %s.%s references %s but has no covering index anywhere in the scanned migrations — Postgres/MySQL do NOT automatically index foreign-key columns, so joins on %s.%s and ON DELETE CASCADE from %s will full-scan %s",
				fk.Table, fk.Column, fk.ReferencedTbl, fk.Table, fk.Column, fk.ReferencedTbl, fk.Table,
			),
		})
	}

	sortFindings(findings)
	return findings
}

func isPrimaryKeyColumn(schema Schema, table, column string) bool {
	for _, ix := range schema.Indexes {
		if ix.Table != table || ix.Kind != "primary_key" {
			continue
		}
		if len(ix.Columns) > 0 && ix.Columns[0] == column {
			return true
		}
	}
	return false
}
