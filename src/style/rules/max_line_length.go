package rules

import (
	"bytes"
	"fmt"
	"unicode/utf8"

	"github.com/docforge/research/src/models"
	"github.com/docforge/research/src/parser"
)

// MaxLineLengthRule checks that lines don't exceed a configurable limit.
type MaxLineLengthRule struct{}

// ID returns the rule identifier.
func (r *MaxLineLengthRule) ID() string {
	return "max-line-length"
}

// Check validates line lengths.
func (r *MaxLineLengthRule) Check(doc *parser.Document, config *models.StyleRule) []models.StyleViolation {
	var violations []models.StyleViolation

	// Get limit from config (default 120)
	limit := 120
	if config.Options != nil {
		if v, ok := config.Options["limit"].(int); ok {
			limit = v
		} else if v, ok := config.Options["limit"].(float64); ok {
			limit = int(v)
		}
	}

	// Get exceptions
	ignoreCodeBlocks := true
	ignoreTables := true
	ignoreURLs := true
	if config.Options != nil {
		if v, ok := config.Options["ignore_code_blocks"].(bool); ok {
			ignoreCodeBlocks = v
		}
		if v, ok := config.Options["ignore_tables"].(bool); ok {
			ignoreTables = v
		}
		if v, ok := config.Options["ignore_urls"].(bool); ok {
			ignoreURLs = v
		}
	}

	lines := bytes.Split(doc.Source, []byte("\n"))
	inCodeBlock := false
	inTable := false

	for lineNum, line := range lines {
		lineNo := lineNum + 1 // 1-indexed

		// Track code blocks
		if bytes.HasPrefix(bytes.TrimSpace(line), []byte("```")) {
			inCodeBlock = !inCodeBlock
			continue
		}

		// Skip code blocks if configured
		if inCodeBlock && ignoreCodeBlocks {
			continue
		}

		// Track tables (lines starting with |)
		trimmed := bytes.TrimSpace(line)
		isTableLine := bytes.HasPrefix(trimmed, []byte("|"))
		if isTableLine {
			inTable = true
		} else if inTable && len(trimmed) == 0 {
			inTable = false
		}

		// Skip tables if configured
		if isTableLine && ignoreTables {
			continue
		}

		// Get line length in characters (not bytes)
		length := utf8.RuneCount(line)
		if length <= limit {
			continue
		}

		// Check for URL exception
		if ignoreURLs && containsLongURL(line, limit) {
			continue
		}

		// Find current section
		section := findSectionForLine(doc, lineNo)

		violations = append(violations, models.StyleViolation{
			DocumentPath: doc.Path,
			Line:         lineNo,
			Column:       limit + 1,
			Section:      section,
			RuleID:       r.ID(),
			Severity:     config.Severity,
			Message:      fmt.Sprintf("Line exceeds %d characters (%d)", limit, length),
			Suggestion:   "Break the line into multiple shorter lines",
			AutoFixable:  true,
		})
	}

	return violations
}

// CanAutoFix returns whether this rule supports auto-fixing.
func (r *MaxLineLengthRule) CanAutoFix() bool {
	return true
}

// AutoFix attempts to break long lines.
func (r *MaxLineLengthRule) AutoFix(doc *parser.Document, violations []models.StyleViolation) ([]byte, []models.StyleViolation, error) {
	if len(violations) == 0 {
		return doc.Source, violations, nil
	}

	// Filter to only this rule's violations
	var ourViolations []models.StyleViolation
	var remainingViolations []models.StyleViolation

	for _, v := range violations {
		if v.RuleID == r.ID() && v.AutoFixable {
			ourViolations = append(ourViolations, v)
		} else {
			remainingViolations = append(remainingViolations, v)
		}
	}

	if len(ourViolations) == 0 {
		return doc.Source, violations, nil
	}

	// Split source into lines
	lines := bytes.Split(doc.Source, []byte("\n"))
	limit := 120 // Default, should match what was used in Check

	// Process in reverse order to maintain line numbers
	for i := len(ourViolations) - 1; i >= 0; i-- {
		v := ourViolations[i]
		lineIdx := v.Line - 1
		if lineIdx < 0 || lineIdx >= len(lines) {
			remainingViolations = append(remainingViolations, v)
			continue
		}

		line := lines[lineIdx]
		wrapped := wrapLine(line, limit)

		if len(wrapped) > 1 {
			// Replace the line with wrapped lines
			newLines := make([][]byte, 0, len(lines)+len(wrapped)-1)
			newLines = append(newLines, lines[:lineIdx]...)
			newLines = append(newLines, wrapped...)
			newLines = append(newLines, lines[lineIdx+1:]...)
			lines = newLines
		} else {
			// Couldn't wrap, keep as violation
			remainingViolations = append(remainingViolations, v)
		}
	}

	return bytes.Join(lines, []byte("\n")), remainingViolations, nil
}

// wrapLine attempts to wrap a line at word boundaries.
func wrapLine(line []byte, limit int) [][]byte {
	length := utf8.RuneCount(line)
	if length <= limit {
		return [][]byte{line}
	}

	// Find the indent of the original line
	indent := getIndent(line)
	indentLen := utf8.RuneCount(indent)

	// For subsequent lines, we'll use the same indent
	words := bytes.Fields(line)
	if len(words) == 0 {
		return [][]byte{line}
	}

	var result [][]byte
	var currentLine []byte
	currentLen := 0
	isFirstLine := true

	for _, word := range words {
		wordLen := utf8.RuneCount(word)

		// Check if adding this word would exceed the limit
		if currentLen > 0 && currentLen+1+wordLen > limit {
			// Start a new line
			result = append(result, currentLine)
			currentLine = make([]byte, len(indent))
			copy(currentLine, indent)
			currentLen = indentLen
			isFirstLine = false
		}

		// Add word to current line
		if currentLen == 0 || (isFirstLine && currentLen == 0) {
			currentLine = append(currentLine, word...)
			currentLen = wordLen
		} else if isFirstLine && len(currentLine) == 0 {
			currentLine = word
			currentLen = wordLen
		} else {
			if currentLen > indentLen || (!isFirstLine && currentLen > 0) {
				currentLine = append(currentLine, ' ')
				currentLen++
			}
			currentLine = append(currentLine, word...)
			currentLen += wordLen
		}
	}

	if len(currentLine) > 0 {
		result = append(result, currentLine)
	}

	// If we couldn't improve anything, return original
	if len(result) <= 1 {
		return [][]byte{line}
	}

	return result
}

// containsLongURL checks if the line contains a URL that makes it long.
func containsLongURL(line []byte, limit int) bool {
	// Simple check for http:// or https://
	if bytes.Contains(line, []byte("http://")) || bytes.Contains(line, []byte("https://")) {
		// Check if removing the URL would make the line acceptable
		withoutURL := removeURLs(line)
		return utf8.RuneCount(withoutURL) <= limit
	}
	return false
}

// removeURLs removes URLs from the line for length checking.
func removeURLs(line []byte) []byte {
	result := line
	for {
		httpIdx := bytes.Index(result, []byte("http"))
		if httpIdx == -1 {
			break
		}
		// Find the end of the URL
		endIdx := httpIdx
		for endIdx < len(result) && result[endIdx] != ' ' && result[endIdx] != ')' && result[endIdx] != '"' && result[endIdx] != '\'' {
			endIdx++
		}
		result = append(result[:httpIdx], result[endIdx:]...)
	}
	return result
}

// findSectionForLine finds the section containing a given line.
func findSectionForLine(doc *parser.Document, lineNo int) string {
	var currentSection string
	for _, s := range doc.Sections {
		if s.StartLine <= lineNo {
			currentSection = s.Ref
		} else {
			break
		}
	}
	return currentSection
}
