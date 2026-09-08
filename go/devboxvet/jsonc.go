package main

import (
	"encoding/json"
	"fmt"
)

// stripJSONC removes // line comments and /* */ block comments and trailing
// commas from a JSONC document, producing plain JSON that
// encoding/json.Unmarshal can decode. devcontainer.json is specified as
// JSONC (JSON with Comments), and this lightweight character-scanner
// approach avoids pulling in a full JSONC parsing dependency for a
// transformation this small. It respects string literals (including escaped
// quotes) so a "//" or a trailing comma inside a string value is left alone.
func stripJSONC(src []byte) []byte {
	out := make([]byte, 0, len(src))
	inString := false
	inLineComment := false
	inBlockComment := false

	for i := 0; i < len(src); i++ {
		c := src[i]

		if inLineComment {
			if c == '\n' {
				inLineComment = false
				out = append(out, c)
			} else {
				out = append(out, ' ') // preserve byte offsets/line numbers
			}
			continue
		}

		if inBlockComment {
			if c == '*' && i+1 < len(src) && src[i+1] == '/' {
				inBlockComment = false
				out = append(out, ' ', ' ')
				i++
			} else if c == '\n' {
				out = append(out, c)
			} else {
				out = append(out, ' ')
			}
			continue
		}

		if inString {
			out = append(out, c)
			if c == '\\' && i+1 < len(src) {
				// Copy the escaped character verbatim so an escaped quote
				// (\") doesn't prematurely end the string.
				out = append(out, src[i+1])
				i++
				continue
			}
			if c == '"' {
				inString = false
			}
			continue
		}

		switch {
		case c == '"':
			inString = true
			out = append(out, c)
		case c == '/' && i+1 < len(src) && src[i+1] == '/':
			inLineComment = true
			out = append(out, ' ', ' ')
			i++
		case c == '/' && i+1 < len(src) && src[i+1] == '*':
			inBlockComment = true
			out = append(out, ' ', ' ')
			i++
		default:
			out = append(out, c)
		}
	}

	return stripTrailingCommas(out)
}

// stripTrailingCommas replaces a "," that appears (ignoring whitespace) just
// before a closing "}" or "]" with a space, which devcontainer.json permits
// but encoding/json does not. It runs after comment stripping so it only
// sees real structural commas.
func stripTrailingCommas(src []byte) []byte {
	out := make([]byte, len(src))
	copy(out, src)

	inString := false
	for i := 0; i < len(out); i++ {
		c := out[i]
		if inString {
			if c == '\\' {
				i++
				continue
			}
			if c == '"' {
				inString = false
			}
			continue
		}
		if c == '"' {
			inString = true
			continue
		}
		if c == ',' {
			j := i + 1
			for j < len(out) && (out[j] == ' ' || out[j] == '\t' || out[j] == '\n' || out[j] == '\r') {
				j++
			}
			if j < len(out) && (out[j] == '}' || out[j] == ']') {
				out[i] = ' '
			}
		}
	}
	return out
}

// ParseDevContainer strips JSONC syntax from raw and decodes it into a
// DevContainer.
func ParseDevContainer(raw []byte) (*DevContainer, error) {
	plain := stripJSONC(raw)
	var dc DevContainer
	if err := json.Unmarshal(plain, &dc); err != nil {
		return nil, fmt.Errorf("parsing devcontainer.json: %w", err)
	}
	return &dc, nil
}
