package style

import (
	"fmt"
	"sync"

	"github.com/docforge/research/src/models"
	"github.com/docforge/research/src/parser"
	"github.com/docforge/research/src/style/rules"
)

// Registry manages available style rules.
type Registry struct {
	mu    sync.RWMutex
	rules map[string]rules.Rule
}

// NewRegistry creates a new rule registry.
func NewRegistry() *Registry {
	return &Registry{
		rules: make(map[string]rules.Rule),
	}
}

// Register adds a rule to the registry.
func (r *Registry) Register(rule rules.Rule) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	id := rule.ID()
	if _, exists := r.rules[id]; exists {
		return fmt.Errorf("rule %s already registered", id)
	}
	r.rules[id] = rule
	return nil
}

// Get retrieves a rule by ID.
func (r *Registry) Get(id string) (rules.Rule, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	rule, ok := r.rules[id]
	return rule, ok
}

// List returns all registered rule IDs.
func (r *Registry) List() []string {
	r.mu.RLock()
	defer r.mu.RUnlock()

	ids := make([]string, 0, len(r.rules))
	for id := range r.rules {
		ids = append(ids, id)
	}
	return ids
}

// Validate runs all enabled rules against a document.
func (r *Registry) Validate(doc *parser.Document, config *models.StyleConfiguration) []models.StyleViolation {
	r.mu.RLock()
	defer r.mu.RUnlock()

	var violations []models.StyleViolation

	for _, ruleConfig := range config.Rules {
		if !ruleConfig.Enabled {
			continue
		}

		rule, ok := r.rules[ruleConfig.ID]
		if !ok {
			// Rule not registered, skip
			continue
		}

		ruleViolations := rule.Check(doc, &ruleConfig)
		violations = append(violations, ruleViolations...)
	}

	return violations
}

// ValidateWithRules runs specific rules against a document.
func (r *Registry) ValidateWithRules(doc *parser.Document, config *models.StyleConfiguration, ruleIDs []string) []models.StyleViolation {
	r.mu.RLock()
	defer r.mu.RUnlock()

	// Build a set of requested rule IDs
	requestedRules := make(map[string]bool)
	for _, id := range ruleIDs {
		requestedRules[id] = true
	}

	var violations []models.StyleViolation

	for _, ruleConfig := range config.Rules {
		if !ruleConfig.Enabled {
			continue
		}

		// Skip if not in requested rules
		if len(requestedRules) > 0 && !requestedRules[ruleConfig.ID] {
			continue
		}

		rule, ok := r.rules[ruleConfig.ID]
		if !ok {
			continue
		}

		ruleViolations := rule.Check(doc, &ruleConfig)
		violations = append(violations, ruleViolations...)
	}

	return violations
}

// DefaultRegistry returns a registry with all default rules registered.
func DefaultRegistry() *Registry {
	r := NewRegistry()

	// Register all default rules
	_ = r.Register(&rules.HeadingHierarchyRule{})
	_ = r.Register(&rules.BrokenLinksRule{})
	_ = r.Register(&rules.ListFormattingRule{})
	_ = r.Register(&rules.CodeBlockLanguageRule{})
	_ = r.Register(&rules.MaxLineLengthRule{})
	_ = r.Register(&rules.TerminologyConsistencyRule{})
	_ = r.Register(&rules.PassiveVoiceRule{})
	_ = r.Register(&rules.SentenceLengthRule{})

	return r
}
