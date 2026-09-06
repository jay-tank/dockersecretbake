package main

import (
	"bufio"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
)

// Language identifies which connection-pool library family a matched file
// belongs to, which controls which construction/setting regexes apply and
// which exact config name is reported in the Finding message.
type Language string

const (
	LangGo     Language = "go"
	LangPython Language = "python"
	LangJava   Language = "java"
	LangNodePG Language = "node-pg"
)

// settingName is the exact, verified config option/method name for the
// max-connection-lifetime mechanism in each supported library. See
// DETAILS.md for the research behind each of these.
var settingName = map[Language]string{
	LangGo:     `SetConnMaxLifetime(d time.Duration)`,
	LangPython: `pool_recycle=<seconds>`,
	LangJava:   `maxLifetime` + ` (HikariConfig.setMaxLifetime / config property)`,
	LangNodePG: `maxLifetimeSeconds`,
}

// PoolConstruction is one recognized connection-pool construction call site.
type PoolConstruction struct {
	File       string   `json:"file"`
	Line       int      `json:"line"`
	Language   Language `json:"language"`
	VarName    string   `json:"var_name"`
	HasMaxLife bool     `json:"has_max_lifetime"`
	SourceRaw  string   `json:"source_line"`
}

type constructionPattern struct {
	lang Language
	re   *regexp.Regexp
	// varGroup is the regex submatch index holding the pool variable's
	// name, or 0 if the construction shape has no capturable variable
	// (documented in DETAILS.md's per-language recognition scope).
	varGroup int
}

var constructionPatterns = []constructionPattern{
	// Go: db, err := sql.Open("postgres", dsn)  /  db := sql.Open(...)
	{LangGo, regexp.MustCompile(`\b(\w+)\s*,?\s*\w*\s*:?=\s*sql\.Open\(`), 1},

	// Python: engine = create_engine("postgresql://...")
	{LangPython, regexp.MustCompile(`\b(\w+)\s*=\s*create_engine\(`), 1},

	// Java: HikariConfig config = new HikariConfig();
	//       HikariDataSource ds = new HikariDataSource(config);
	{LangJava, regexp.MustCompile(`\b(\w+)\s*=\s*new\s+HikariConfig\s*\(`), 1},
	{LangJava, regexp.MustCompile(`\b(\w+)\s*=\s*new\s+HikariDataSource\s*\(`), 1},

	// Node.js (node-postgres): const pool = new Pool({ ... })
	{LangNodePG, regexp.MustCompile(`\b(?:const|let|var)\s+(\w+)\s*=\s*new\s+Pool\s*\(`), 1},
}

// settingPatterns match the exact, verified max-lifetime mechanism per
// language, as documented in DETAILS.md.
var settingPatterns = map[Language]*regexp.Regexp{
	LangGo:     regexp.MustCompile(`\.SetConnMaxLifetime\(`),
	LangPython: regexp.MustCompile(`\bpool_recycle\s*=`),
	LangJava:   regexp.MustCompile(`\.setMaxLifetime\(|["']maxLifetime["']\s*[,:]|\bmaxLifetime\s*=`),
	LangNodePG: regexp.MustCompile(`\bmaxLifetimeSeconds\s*:`),
}

var extLanguage = map[string]Language{
	".go":   LangGo,
	".py":   LangPython,
	".java": LangJava,
	".js":   LangNodePG,
	".ts":   LangNodePG,
	".jsx":  LangNodePG,
	".tsx":  LangNodePG,
}

// proximityWindow is how many lines forward of a pool construction site
// dbconnpoolgap looks for the max-lifetime setting. This is a deliberate,
// documented v0.1 heuristic (a fixed line window, not a function/scope
// parser) — see DETAILS.md for its exact behavior and known limits.
const proximityWindow = 40

// ScanDir walks root and returns every recognized connection-pool
// construction site, plus a count of files whose extension dbconnpoolgap
// recognizes (used by the caller to distinguish "no source files found"
// from "source files found, nothing to flag"). Results are sorted by file
// then line for deterministic output.
func ScanDir(root string) ([]PoolConstruction, int, error) {
	var pools []PoolConstruction
	scannedFiles := 0

	err := filepath.WalkDir(root, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			name := d.Name()
			if name != "." && strings.HasPrefix(name, ".") {
				return filepath.SkipDir
			}
			if name == "node_modules" || name == "vendor" || name == "__pycache__" || name == "target" {
				return filepath.SkipDir
			}
			return nil
		}

		lang, ok := extLanguage[filepath.Ext(path)]
		if !ok {
			return nil
		}
		scannedFiles++

		filePools, err := scanFile(path, lang)
		if err != nil {
			return err
		}
		pools = append(pools, filePools...)
		return nil
	})
	if err != nil {
		return nil, 0, err
	}

	sort.Slice(pools, func(i, j int) bool {
		if pools[i].File != pools[j].File {
			return pools[i].File < pools[j].File
		}
		return pools[i].Line < pools[j].Line
	})

	return pools, scannedFiles, nil
}

func scanFile(path string, lang Language) ([]PoolConstruction, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	var lines []string
	scanner := bufio.NewScanner(f)
	scanner.Buffer(make([]byte, 0, 64*1024), 1024*1024)
	for scanner.Scan() {
		lines = append(lines, scanner.Text())
	}
	if err := scanner.Err(); err != nil {
		return nil, err
	}

	settingRe := settingPatterns[lang]

	var pools []PoolConstruction
	for i, line := range lines {
		for _, p := range constructionPatterns {
			if p.lang != lang {
				continue
			}
			m := p.re.FindStringSubmatch(line)
			if m == nil {
				continue
			}

			varName := ""
			if p.varGroup > 0 && p.varGroup < len(m) {
				varName = m[p.varGroup]
			}

			end := i + 1 + proximityWindow
			if end > len(lines) {
				end = len(lines)
			}
			hasMaxLife := false
			for j := i; j < end; j++ {
				if settingRe.MatchString(lines[j]) {
					hasMaxLife = true
					break
				}
			}

			pools = append(pools, PoolConstruction{
				File:       path,
				Line:       i + 1,
				Language:   lang,
				VarName:    varName,
				HasMaxLife: hasMaxLife,
				SourceRaw:  strings.TrimSpace(line),
			})
		}
	}
	return pools, nil
}
