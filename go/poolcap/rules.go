package main

import "fmt"

// Severity is how a Finding should affect the CLI's exit code.
type Severity string

const (
	Blocker Severity = "blocker"
)

// Finding is one connection-pool max-lifetime gap flagged at a specific
// construction call site.
type Finding struct {
	Code     string   `json:"code"`
	Severity Severity `json:"severity"`
	Message  string   `json:"message"`
	Language Language `json:"language"`
	File     string   `json:"file"`
	Line     int      `json:"line"`
}

// CheckPools inspects every recognized pool construction site and returns
// a DP001 Finding for each one where no max-lifetime setting was detected
// within the proximity window. Findings are sorted by file then line for
// deterministic output.
func CheckPools(pools []PoolConstruction) []Finding {
	var findings []Finding

	for _, p := range pools {
		if p.HasMaxLife {
			continue
		}
		findings = append(findings, Finding{
			Code:     "DP001",
			Severity: Blocker,
			Language: p.Language,
			File:     p.File,
			Line:     p.Line,
			Message:  dp001Message(p),
		})
	}

	sortFindings(findings)
	return findings
}

func dp001Message(p PoolConstruction) string {
	varDesc := "this connection pool"
	if p.VarName != "" {
		varDesc = fmt.Sprintf("%q", p.VarName)
	}
	return fmt.Sprintf(
		"%s has no maximum-connection-lifetime setting configured (%s) — connections can silently go stale after a database failover, load-balancer reconnect, or network blip, and the pool has no way to detect this until a query using one actually fails; set %s to bound how long a pooled connection can be reused",
		varDesc,
		langLabel(p.Language),
		settingName[p.Language],
	)
}

func langLabel(l Language) string {
	switch l {
	case LangGo:
		return "Go database/sql"
	case LangPython:
		return "Python SQLAlchemy"
	case LangJava:
		return "Java HikariCP"
	case LangNodePG:
		return "Node.js node-postgres (pg)"
	default:
		return string(l)
	}
}
