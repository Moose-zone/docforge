package rules

import (
	"bytes"
	"fmt"
	"regexp"
	"strings"

	"github.com/docforge/research/src/models"
	"github.com/docforge/research/src/parser"
)

// PassiveVoiceRule flags excessive use of passive voice.
type PassiveVoiceRule struct{}

// ID returns the rule identifier.
func (r *PassiveVoiceRule) ID() string {
	return "passive-voice"
}

// Common passive voice patterns
// "is/are/was/were/be/been/being + past participle"
var passivePatterns = []*regexp.Regexp{
	regexp.MustCompile(`\b(?i)(is|are|was|were|be|been|being)\s+(\w+ed)\b`),
	regexp.MustCompile(`\b(?i)(is|are|was|were|be|been|being)\s+(\w+en)\b`),
	regexp.MustCompile(`\b(?i)(has|have|had)\s+been\s+(\w+ed)\b`),
	regexp.MustCompile(`\b(?i)(will|would|shall|should|may|might|must|can|could)\s+be\s+(\w+ed)\b`),
}

// Common exceptions - words ending in -ed that aren't past participles
var passiveExceptions = map[string]bool{
	"need":      true,
	"based":     true,
	"used":      true,
	"related":   true,
	"required":  true,
	"preferred": true,
	"expected":  true,
	"supposed":  true,
	"allowed":   true,
	"designed":  true,
	"intended":  true,
}

// Check validates passive voice usage.
func (r *PassiveVoiceRule) Check(doc *parser.Document, config *models.StyleRule) []models.StyleViolation {
	var violations []models.StyleViolation

	// Get threshold from config (max passive sentences per 100 words)
	threshold := 0.2 // 20% passive is the default max
	if config.Options != nil {
		if v, ok := config.Options["threshold"].(float64); ok {
			threshold = v
		}
	}

	// Whether to flag individual instances or just summary
	flagIndividual := true
	if config.Options != nil {
		if v, ok := config.Options["flag_individual"].(bool); ok {
			flagIndividual = v
		}
	}

	lines := bytes.Split(doc.Source, []byte("\n"))
	inCodeBlock := false

	var passiveCount int
	var sentenceCount int
	var passiveInstances []struct {
		line    int
		col     int
		text    string
		section string
	}

	for lineNum, line := range lines {
		lineNo := lineNum + 1

		// Track code blocks
		if bytes.HasPrefix(bytes.TrimSpace(line), []byte("```")) {
			inCodeBlock = !inCodeBlock
			continue
		}
		if inCodeBlock {
			continue
		}

		lineStr := string(line)

		// Count sentences (rough approximation)
		sentenceCount += strings.Count(lineStr, ".") + strings.Count(lineStr, "!") + strings.Count(lineStr, "?")

		// Check for passive voice patterns
		for _, pattern := range passivePatterns {
			matches := pattern.FindAllStringSubmatchIndex(lineStr, -1)
			for _, match := range matches {
				if len(match) >= 6 {
					// Extract the participle
					participle := strings.ToLower(lineStr[match[4]:match[5]])
					if passiveExceptions[participle] {
						continue
					}

					// Check if in inline code
					if isInInlineCode(lineStr, match[0]) {
						continue
					}

					passiveCount++
					section := findSectionForLine(doc, lineNo)

					passiveInstances = append(passiveInstances, struct {
						line    int
						col     int
						text    string
						section string
					}{
						line:    lineNo,
						col:     match[0] + 1,
						text:    lineStr[match[0]:match[1]],
						section: section,
					})
				}
			}
		}
	}

	// Calculate passive voice ratio
	if sentenceCount == 0 {
		return violations
	}

	ratio := float64(passiveCount) / float64(sentenceCount)

	if ratio > threshold {
		if flagIndividual {
			// Flag individual instances
			for _, instance := range passiveInstances {
				violations = append(violations, models.StyleViolation{
					DocumentPath: doc.Path,
					Line:         instance.line,
					Column:       instance.col,
					Section:      instance.section,
					RuleID:       r.ID(),
					Severity:     config.Severity,
					Message:      fmt.Sprintf("Passive voice detected: '%s'", instance.text),
					Suggestion:   "Consider rewriting in active voice",
					AutoFixable:  false,
				})
			}
		} else {
			// Single summary violation
			violations = append(violations, models.StyleViolation{
				DocumentPath: doc.Path,
				Line:         1,
				Column:       1,
				RuleID:       r.ID(),
				Severity:     config.Severity,
				Message:      fmt.Sprintf("Document has %.0f%% passive voice (threshold: %.0f%%)", ratio*100, threshold*100),
				Suggestion:   "Rewrite some sentences in active voice to improve clarity",
				AutoFixable:  false,
			})
		}
	}

	return violations
}

// CanAutoFix returns whether this rule supports auto-fixing.
func (r *PassiveVoiceRule) CanAutoFix() bool {
	return false
}

// AutoFix is not supported for this rule.
func (r *PassiveVoiceRule) AutoFix(doc *parser.Document, violations []models.StyleViolation) ([]byte, []models.StyleViolation, error) {
	return doc.Source, violations, nil
}
