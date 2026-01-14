package rules

import (
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"strings"

	"github.com/docforge/research/src/models"
	"github.com/docforge/research/src/parser"
)

// BrokenLinksRule checks that all links resolve.
type BrokenLinksRule struct{}

// ID returns the rule identifier.
func (r *BrokenLinksRule) ID() string {
	return "broken-links"
}

// Check validates links in the document.
func (r *BrokenLinksRule) Check(doc *parser.Document, config *models.StyleRule) []models.StyleViolation {
	var violations []models.StyleViolation

	// Get check options
	checkExternal := true
	checkInternal := true
	if config.Options != nil {
		if v, ok := config.Options["check_external"].(bool); ok {
			checkExternal = v
		}
		if v, ok := config.Options["check_internal"].(bool); ok {
			checkInternal = v
		}
	}

	links := doc.GetLinks()

	for _, link := range links {
		dest := link.Attributes["destination"]
		if dest == "" {
			continue
		}

		// Parse the URL
		parsed, err := url.Parse(dest)
		if err != nil {
			violations = append(violations, models.StyleViolation{
				DocumentPath: doc.Path,
				Line:         link.StartLine,
				Column:       1,
				Section:      link.SectionRef,
				RuleID:       r.ID(),
				Severity:     config.Severity,
				Message:      fmt.Sprintf("Invalid URL: %s", dest),
				Suggestion:   "Fix the URL syntax",
				AutoFixable:  false,
			})
			continue
		}

		// Check external links (http/https)
		if parsed.Scheme == "http" || parsed.Scheme == "https" {
			if !checkExternal {
				continue
			}
			// We don't actually check external links as that requires HTTP requests
			// and could be slow/unreliable. This can be enhanced later.
			continue
		}

		// Check internal/local links
		if checkInternal && (parsed.Scheme == "" || parsed.Scheme == "file") {
			// Get the path part (removing any fragment)
			linkPath := parsed.Path
			if linkPath == "" {
				// Fragment-only link (e.g., #section)
				continue
			}

			// Resolve relative path
			var fullPath string
			if filepath.IsAbs(linkPath) {
				fullPath = linkPath
			} else if doc.Path != "" {
				docDir := filepath.Dir(doc.Path)
				fullPath = filepath.Join(docDir, linkPath)
			} else {
				fullPath = linkPath
			}

			// Check if file exists
			if _, err := os.Stat(fullPath); os.IsNotExist(err) {
				violations = append(violations, models.StyleViolation{
					DocumentPath: doc.Path,
					Line:         link.StartLine,
					Column:       1,
					Section:      link.SectionRef,
					RuleID:       r.ID(),
					Severity:     config.Severity,
					Message:      fmt.Sprintf("Broken link: %s (file not found)", dest),
					Suggestion:   "Update the link to point to an existing file or remove it",
					AutoFixable:  false,
				})
			}
		}
	}

	// Also check images
	images := doc.GetElementsByType(parser.ElementTypeImage)
	for _, img := range images {
		src := img.Attributes["source"]
		if src == "" {
			continue
		}

		parsed, err := url.Parse(src)
		if err != nil {
			violations = append(violations, models.StyleViolation{
				DocumentPath: doc.Path,
				Line:         img.StartLine,
				Column:       1,
				Section:      img.SectionRef,
				RuleID:       r.ID(),
				Severity:     config.Severity,
				Message:      fmt.Sprintf("Invalid image URL: %s", src),
				Suggestion:   "Fix the image URL syntax",
				AutoFixable:  false,
			})
			continue
		}

		// Check local images
		if checkInternal && (parsed.Scheme == "" || parsed.Scheme == "file") {
			imgPath := parsed.Path
			if imgPath == "" || strings.HasPrefix(imgPath, "data:") {
				continue
			}

			var fullPath string
			if filepath.IsAbs(imgPath) {
				fullPath = imgPath
			} else if doc.Path != "" {
				docDir := filepath.Dir(doc.Path)
				fullPath = filepath.Join(docDir, imgPath)
			} else {
				fullPath = imgPath
			}

			if _, err := os.Stat(fullPath); os.IsNotExist(err) {
				violations = append(violations, models.StyleViolation{
					DocumentPath: doc.Path,
					Line:         img.StartLine,
					Column:       1,
					Section:      img.SectionRef,
					RuleID:       r.ID(),
					Severity:     config.Severity,
					Message:      fmt.Sprintf("Broken image: %s (file not found)", src),
					Suggestion:   "Update the image path to point to an existing file or remove it",
					AutoFixable:  false,
				})
			}
		}
	}

	return violations
}

// CanAutoFix returns whether this rule supports auto-fixing.
func (r *BrokenLinksRule) CanAutoFix() bool {
	return false
}

// AutoFix is not supported for this rule.
func (r *BrokenLinksRule) AutoFix(doc *parser.Document, violations []models.StyleViolation) ([]byte, []models.StyleViolation, error) {
	return doc.Source, violations, nil
}
