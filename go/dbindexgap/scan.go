package main

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
)

// ForeignKey is one foreign-key column found while scanning the migration
// set, in the order it was introduced.
type ForeignKey struct {
	Table          string
	Column         string
	ReferencedTbl  string
	File           string
	Line           int
	MultiColumn    bool // true if the FK constraint covers more than one column (only the leading column is tracked)
	SelfReferenced bool
}

// IndexLike is anything that gives a leading column an implicit or explicit
// B-tree-style index: CREATE INDEX, a PRIMARY KEY constraint, or a UNIQUE
// constraint. Coverage rules are identical for all three: only the FIRST
// column in Columns is "leading" and efficiently served by the index.
type IndexLike struct {
	Table   string
	Columns []string
	Kind    string // "index", "primary_key", "unique"
	File    string
	Line    int
}

// Schema is the cumulative view of every migration file scanned, in
// filename-sorted order.
type Schema struct {
	ForeignKeys []ForeignKey
	Indexes     []IndexLike
}

var identBody = `[A-Za-z_][A-Za-z0-9_]*`

var (
	reCreateTable = regexp.MustCompile(`(?is)^\s*CREATE\s+TABLE\s+(?:IF\s+NOT\s+EXISTS\s+)?([` + "`" + `"\.\w]+)\s*\(`)
	reAlterTable  = regexp.MustCompile(`(?is)^\s*ALTER\s+TABLE\s+(?:IF\s+EXISTS\s+)?(?:ONLY\s+)?([` + "`" + `"\.\w]+)\s+(.*)$`)
	reCreateIndex = regexp.MustCompile(`(?is)^\s*CREATE\s+(UNIQUE\s+)?INDEX\s+(?:CONCURRENTLY\s+)?(?:IF\s+NOT\s+EXISTS\s+)?[` + "`" + `"\w]*\s*ON\s+(?:ONLY\s+)?([` + "`" + `"\.\w]+)\s*\(`)

	reAddColumn        = regexp.MustCompile(`(?is)^ADD\s+COLUMN\s+(?:IF\s+NOT\s+EXISTS\s+)?([` + "`" + `"\w]+)\s+(.*)$`)
	reAddConstraintFK  = regexp.MustCompile(`(?is)FOREIGN\s+KEY\s*\(([^)]*)\)\s*REFERENCES\s+([` + "`" + `"\.\w]+)`)
	reAddConstraintPK  = regexp.MustCompile(`(?is)PRIMARY\s+KEY\s*\(([^)]*)\)`)
	reAddConstraintUQ  = regexp.MustCompile(`(?is)^ADD\s+(?:CONSTRAINT\s+[` + "`" + `"\w]+\s+)?UNIQUE\s*\(([^)]*)\)`)
	reAddPK            = regexp.MustCompile(`(?is)^ADD\s+(?:CONSTRAINT\s+[` + "`" + `"\w]+\s+)?PRIMARY\s+KEY\s*\(([^)]*)\)`)
	reReferencesInline = regexp.MustCompile(`(?is)REFERENCES\s+([` + "`" + `"\.\w]+)`)
	rePrimaryKeyWord   = regexp.MustCompile(`(?i)\bPRIMARY\s+KEY\b`)
	reUniqueWord       = regexp.MustCompile(`(?i)\bUNIQUE\b`)
	reConstraintPrefix = regexp.MustCompile(`(?is)^CONSTRAINT\s+[` + "`" + `"\w]+\s+(.*)$`)
	reLeadingIdent     = regexp.MustCompile("^[\\s]*[`\"]?(" + identBody + ")")
)

// findSQLFiles returns every *.sql file under path (or path itself if it is
// a single file), sorted by filename so that cumulative schema state is
// built up in the same order the migrations would actually run.
func findSQLFiles(path string) ([]string, error) {
	info, err := os.Stat(path)
	if err != nil {
		return nil, err
	}

	var files []string
	if !info.IsDir() {
		if strings.HasSuffix(strings.ToLower(path), ".sql") {
			files = append(files, path)
		}
		return files, nil
	}

	entries, err := os.ReadDir(path)
	if err != nil {
		return nil, err
	}
	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		if strings.HasSuffix(strings.ToLower(e.Name()), ".sql") {
			files = append(files, filepath.Join(path, e.Name()))
		}
	}
	sort.Strings(files)
	return files, nil
}

// ScanFiles parses every given SQL file, in order, and returns the
// cumulative Schema across all of them.
func ScanFiles(files []string) (Schema, error) {
	var schema Schema
	for _, f := range files {
		data, err := os.ReadFile(f)
		if err != nil {
			return schema, fmt.Errorf("reading %s: %w", f, err)
		}
		fk, idx, err := scanText(string(data), f)
		if err != nil {
			return schema, fmt.Errorf("parsing %s: %w", f, err)
		}
		schema.ForeignKeys = append(schema.ForeignKeys, fk...)
		schema.Indexes = append(schema.Indexes, idx...)
	}
	return schema, nil
}

type statement struct {
	Text string
	Line int
}

// splitStatements splits raw SQL text into top-level statements on ';',
// skipping semicolons found inside single/double-quoted or backtick-quoted
// string literals, and inside '--' line comments. This is a deliberately
// simple, pragmatic tokenizer — not a full SQL lexer — documented as a
// known scope limitation in DETAILS.md.
func splitStatements(text string) []statement {
	var stmts []statement
	var cur strings.Builder
	line := 1
	stmtStartLine := 1
	var quote byte
	inLineComment := false

	runes := []byte(text)
	for i := 0; i < len(runes); i++ {
		c := runes[i]
		if c == '\n' {
			line++
			inLineComment = false
		}
		if inLineComment {
			continue
		}
		if quote == 0 && c == '-' && i+1 < len(runes) && runes[i+1] == '-' {
			inLineComment = true
			continue
		}
		if quote != 0 {
			cur.WriteByte(c)
			if c == quote {
				quote = 0
			}
			continue
		}
		if c == '\'' || c == '"' || c == '`' {
			quote = c
			cur.WriteByte(c)
			continue
		}
		if c == ';' {
			s := strings.TrimSpace(cur.String())
			if s != "" {
				stmts = append(stmts, statement{Text: s, Line: stmtStartLine})
			}
			cur.Reset()
			stmtStartLine = line
			continue
		}
		if cur.Len() == 0 && strings.TrimSpace(string(c)) == "" {
			// leading whitespace before the statement starts — keep
			// stmtStartLine tracking the first non-blank line.
			if c == '\n' {
				stmtStartLine = line
			}
			continue
		}
		cur.WriteByte(c)
	}
	if s := strings.TrimSpace(cur.String()); s != "" {
		stmts = append(stmts, statement{Text: s, Line: stmtStartLine})
	}
	return stmts
}

// extractParenBody returns the text between the first '(' in s and its
// matching ')', plus everything after that closing paren.
func extractParenBody(s string) (body string, rest string, ok bool) {
	start := strings.IndexByte(s, '(')
	if start == -1 {
		return "", s, false
	}
	depth := 0
	for i := start; i < len(s); i++ {
		switch s[i] {
		case '(':
			depth++
		case ')':
			depth--
			if depth == 0 {
				return s[start+1 : i], s[i+1:], true
			}
		}
	}
	return "", s, false
}

// splitTopLevel splits s on sep, ignoring separators nested inside parens
// or quotes.
func splitTopLevel(s string, sep byte) []string {
	var parts []string
	var cur strings.Builder
	depth := 0
	var quote byte
	for i := 0; i < len(s); i++ {
		c := s[i]
		if quote != 0 {
			cur.WriteByte(c)
			if c == quote {
				quote = 0
			}
			continue
		}
		switch c {
		case '\'', '"', '`':
			quote = c
			cur.WriteByte(c)
		case '(':
			depth++
			cur.WriteByte(c)
		case ')':
			depth--
			cur.WriteByte(c)
		default:
			if c == sep && depth == 0 {
				parts = append(parts, strings.TrimSpace(cur.String()))
				cur.Reset()
			} else {
				cur.WriteByte(c)
			}
		}
	}
	if strings.TrimSpace(cur.String()) != "" {
		parts = append(parts, strings.TrimSpace(cur.String()))
	}
	return parts
}

// cleanIdent strips quoting/backticks and schema qualification from a SQL
// identifier and lower-cases it. Identifier matching throughout dbindexgap
// is case-insensitive, matching default Postgres/MySQL unquoted-identifier
// behavior — a documented, deliberate simplification (see DETAILS.md).
func cleanIdent(s string) string {
	s = strings.TrimSpace(s)
	s = strings.Trim(s, "`\"")
	if idx := strings.LastIndex(s, "."); idx != -1 {
		s = s[idx+1:]
		s = strings.Trim(s, "`\"")
	}
	return strings.ToLower(s)
}

// leadingIdent extracts the first identifier-like token from a column-list
// item, e.g. "email DESC" -> "email", "lower(email)" -> "lower" (a function
// expression is not a plain column reference and will simply fail to match
// any real FK column, which is safe/conservative behavior).
func leadingIdent(item string) string {
	m := reLeadingIdent.FindStringSubmatch(item)
	if m == nil {
		return ""
	}
	return cleanIdent(m[1])
}

func columnList(body string) []string {
	var cols []string
	for _, part := range splitTopLevel(body, ',') {
		if id := leadingIdent(part); id != "" {
			cols = append(cols, id)
		}
	}
	return cols
}

// scanText parses one file's SQL text and returns the foreign keys and
// index-like structures it introduces.
func scanText(text, file string) ([]ForeignKey, []IndexLike, error) {
	var fks []ForeignKey
	var idxs []IndexLike

	for _, st := range splitStatements(text) {
		upper := strings.ToUpper(strings.TrimSpace(st.Text))

		switch {
		case strings.HasPrefix(upper, "CREATE TABLE"):
			f, i := scanCreateTable(st.Text, file, st.Line)
			fks = append(fks, f...)
			idxs = append(idxs, i...)

		case strings.HasPrefix(upper, "ALTER TABLE"):
			f, i := scanAlterTable(st.Text, file, st.Line)
			fks = append(fks, f...)
			idxs = append(idxs, i...)

		case strings.HasPrefix(upper, "CREATE INDEX"),
			strings.HasPrefix(upper, "CREATE UNIQUE INDEX"):
			if i, ok := scanCreateIndex(st.Text, file, st.Line); ok {
				idxs = append(idxs, i)
			}
		}
	}

	return fks, idxs, nil
}

func scanCreateTable(stmtText, file string, line int) ([]ForeignKey, []IndexLike) {
	m := reCreateTable.FindStringSubmatchIndex(stmtText)
	if m == nil {
		return nil, nil
	}
	table := cleanIdent(stmtText[m[2]:m[3]])
	body, _, ok := extractParenBody(stmtText[m[1]-1:])
	if !ok {
		return nil, nil
	}

	var fks []ForeignKey
	var idxs []IndexLike

	for _, item := range splitTopLevel(body, ',') {
		item = strings.TrimSpace(item)
		if item == "" {
			continue
		}
		if cm := reConstraintPrefix.FindStringSubmatch(item); cm != nil {
			item = strings.TrimSpace(cm[1])
		}
		itemUpper := strings.ToUpper(item)

		switch {
		case strings.HasPrefix(itemUpper, "PRIMARY KEY"):
			if pm := reAddConstraintPK.FindStringSubmatch(item); pm != nil {
				idxs = append(idxs, IndexLike{Table: table, Columns: columnList(pm[1]), Kind: "primary_key", File: file, Line: line})
			}
		case strings.HasPrefix(itemUpper, "FOREIGN KEY"):
			if fm := reAddConstraintFK.FindStringSubmatch(item); fm != nil {
				cols := columnList(fm[1])
				if len(cols) > 0 {
					fks = append(fks, ForeignKey{
						Table: table, Column: cols[0], ReferencedTbl: cleanIdent(fm[2]),
						File: file, Line: line, MultiColumn: len(cols) > 1,
						SelfReferenced: cleanIdent(fm[2]) == table,
					})
				}
			}
		case strings.HasPrefix(itemUpper, "UNIQUE"):
			if um := regexp.MustCompile(`(?is)^UNIQUE\s*\(([^)]*)\)`).FindStringSubmatch(item); um != nil {
				idxs = append(idxs, IndexLike{Table: table, Columns: columnList(um[1]), Kind: "unique", File: file, Line: line})
			}
		case strings.HasPrefix(itemUpper, "CHECK"), strings.HasPrefix(itemUpper, "CONSTRAINT"):
			// Not a column definition and not an FK/PK/UNIQUE — ignore.
		default:
			// A column definition, e.g. `user_id BIGINT NOT NULL REFERENCES users(id)`.
			col := leadingIdent(item)
			if col == "" {
				continue
			}
			if rm := reReferencesInline.FindStringSubmatch(item); rm != nil {
				ref := cleanIdent(rm[1])
				fks = append(fks, ForeignKey{Table: table, Column: col, ReferencedTbl: ref, File: file, Line: line, SelfReferenced: ref == table})
			}
			if rePrimaryKeyWord.MatchString(item) {
				idxs = append(idxs, IndexLike{Table: table, Columns: []string{col}, Kind: "primary_key", File: file, Line: line})
			}
			if reUniqueWord.MatchString(item) && !strings.Contains(itemUpper, "UNIQUE INDEX") {
				idxs = append(idxs, IndexLike{Table: table, Columns: []string{col}, Kind: "unique", File: file, Line: line})
			}
		}
	}

	return fks, idxs
}

func scanAlterTable(stmtText, file string, line int) ([]ForeignKey, []IndexLike) {
	m := reAlterTable.FindStringSubmatch(stmtText)
	if m == nil {
		return nil, nil
	}
	table := cleanIdent(m[1])
	rest := strings.TrimSpace(m[2])
	restUpper := strings.ToUpper(rest)

	var fks []ForeignKey
	var idxs []IndexLike

	switch {
	case strings.HasPrefix(restUpper, "ADD COLUMN") || (strings.HasPrefix(restUpper, "ADD ") && !strings.Contains(restUpper, "CONSTRAINT") && !strings.HasPrefix(restUpper, "ADD PRIMARY") && reAddColumn.MatchString(normalizeAddColumn(rest))):
		am := reAddColumn.FindStringSubmatch(normalizeAddColumn(rest))
		if am != nil {
			col := cleanIdent(am[1])
			def := am[2]
			if rm := reReferencesInline.FindStringSubmatch(def); rm != nil {
				ref := cleanIdent(rm[1])
				fks = append(fks, ForeignKey{Table: table, Column: col, ReferencedTbl: ref, File: file, Line: line, SelfReferenced: ref == table})
			}
			if rePrimaryKeyWord.MatchString(def) {
				idxs = append(idxs, IndexLike{Table: table, Columns: []string{col}, Kind: "primary_key", File: file, Line: line})
			}
			if reUniqueWord.MatchString(def) {
				idxs = append(idxs, IndexLike{Table: table, Columns: []string{col}, Kind: "unique", File: file, Line: line})
			}
		}

	case strings.HasPrefix(restUpper, "ADD CONSTRAINT") || strings.HasPrefix(restUpper, "ADD FOREIGN KEY"):
		if fm := reAddConstraintFK.FindStringSubmatch(rest); fm != nil {
			cols := columnList(fm[1])
			if len(cols) > 0 {
				fks = append(fks, ForeignKey{
					Table: table, Column: cols[0], ReferencedTbl: cleanIdent(fm[2]),
					File: file, Line: line, MultiColumn: len(cols) > 1,
					SelfReferenced: cleanIdent(fm[2]) == table,
				})
			}
		} else if um := reAddConstraintUQ.FindStringSubmatch(rest); um != nil {
			idxs = append(idxs, IndexLike{Table: table, Columns: columnList(um[1]), Kind: "unique", File: file, Line: line})
		} else if pm := reAddPK.FindStringSubmatch(rest); pm != nil {
			idxs = append(idxs, IndexLike{Table: table, Columns: columnList(pm[1]), Kind: "primary_key", File: file, Line: line})
		}

	case strings.HasPrefix(restUpper, "ADD PRIMARY KEY"):
		if pm := reAddPK.FindStringSubmatch(rest); pm != nil {
			idxs = append(idxs, IndexLike{Table: table, Columns: columnList(pm[1]), Kind: "primary_key", File: file, Line: line})
		}

	case strings.HasPrefix(restUpper, "ADD UNIQUE"):
		if um := reAddConstraintUQ.FindStringSubmatch(rest); um != nil {
			idxs = append(idxs, IndexLike{Table: table, Columns: columnList(um[1]), Kind: "unique", File: file, Line: line})
		}
	}

	return fks, idxs
}

// normalizeAddColumn trims a leading "ADD" with no "COLUMN" keyword into a
// form reAddColumn can match, i.e. "ADD foo INT" -> "ADD COLUMN foo INT".
func normalizeAddColumn(rest string) string {
	upper := strings.ToUpper(rest)
	if strings.HasPrefix(upper, "ADD COLUMN") {
		return rest
	}
	if strings.HasPrefix(upper, "ADD ") {
		return "ADD COLUMN " + strings.TrimSpace(rest[len("ADD "):])
	}
	return rest
}

func scanCreateIndex(stmtText, file string, line int) (IndexLike, bool) {
	m := reCreateIndex.FindStringSubmatchIndex(stmtText)
	if m == nil {
		return IndexLike{}, false
	}
	table := cleanIdent(stmtText[m[4]:m[5]])
	body, _, ok := extractParenBody(stmtText[m[1]-1:])
	if !ok {
		return IndexLike{}, false
	}
	cols := columnList(body)
	if len(cols) == 0 {
		return IndexLike{}, false
	}
	return IndexLike{Table: table, Columns: cols, Kind: "index", File: file, Line: line}, true
}
