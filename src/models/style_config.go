package models

import (
	"fmt"
	"regexp"
	"time"

	"gopkg.in/yaml.v3"
)

// StyleConfiguration represents a set of rules defining document style requirements.
type StyleConfiguration struct {
	// ID is the unique configuration identifier (format: style-<uuid8>).
	ID string `json:"id" yaml:"id"`
	// Name is the human-readable name for this configuration.
	Name string `json:"name" yaml:"name"`
	// Version is the semantic version of this configuration.
	Version string `json:"version" yaml:"version"`
	// Extends is the ID or path of the parent configuration to extend.
	Extends string `json:"extends,omitempty" yaml:"extends,omitempty"`
	// Rules is the array of style rules in this configuration.
	Rules []StyleRule `json:"rules" yaml:"rules"`
	// CreatedAt is when the configuration was created.
	CreatedAt time.Time `json:"createdAt" yaml:"createdAt"`
	// ModifiedAt is when the configuration was last modified.
	ModifiedAt time.Time `json:"modifiedAt" yaml:"modifiedAt"`
}

var (
	styleIDPattern   = regexp.MustCompile(`^style-[a-f0-9]{8}$`)
	styleNamePattern = regexp.MustCompile(`^[a-zA-Z0-9][a-zA-Z0-9-]{0,98}[a-zA-Z0-9]$|^[a-zA-Z0-9]$`)
	semverPattern    = regexp.MustCompile(`^(0|[1-9]\d*)\.(0|[1-9]\d*)\.(0|[1-9]\d*)(?:-((?:0|[1-9]\d*|\d*[a-zA-Z-][0-9a-zA-Z-]*)(?:\.(?:0|[1-9]\d*|\d*[a-zA-Z-][0-9a-zA-Z-]*))*))?(?:\+([0-9a-zA-Z-]+(?:\.[0-9a-zA-Z-]+)*))?$`)
)

// Validate checks if the configuration is valid.
func (c *StyleConfiguration) Validate() error {
	// Validate ID format (if not default)
	if c.ID != "" && c.ID != "default" && !styleIDPattern.MatchString(c.ID) {
		return fmt.Errorf("invalid style configuration ID: must match pattern style-<uuid8>")
	}

	// Validate name
	if c.Name == "" {
		return fmt.Errorf("style configuration name is required")
	}
	if len(c.Name) > 100 {
		return fmt.Errorf("style configuration name must be 1-100 characters")
	}
	if !styleNamePattern.MatchString(c.Name) {
		return fmt.Errorf("style configuration name must be alphanumeric with hyphens")
	}

	// Validate version
	if c.Version == "" {
		return fmt.Errorf("style configuration version is required")
	}
	if !semverPattern.MatchString(c.Version) {
		return fmt.Errorf("style configuration version must follow semver format")
	}

	// Validate rules
	if len(c.Rules) == 0 {
		return fmt.Errorf("style configuration must have at least one rule")
	}

	ruleIDs := make(map[string]bool)
	for _, rule := range c.Rules {
		if rule.ID == "" {
			return fmt.Errorf("rule ID is required")
		}
		if ruleIDs[rule.ID] {
			return fmt.Errorf("duplicate rule ID: %s", rule.ID)
		}
		ruleIDs[rule.ID] = true

		if !rule.Category.IsValid() {
			return fmt.Errorf("invalid rule category for rule %s", rule.ID)
		}
		if !rule.Severity.IsValid() {
			return fmt.Errorf("invalid severity for rule %s", rule.ID)
		}
	}

	return nil
}

// GetRule returns a rule by ID, or nil if not found.
func (c *StyleConfiguration) GetRule(id string) *StyleRule {
	for i := range c.Rules {
		if c.Rules[i].ID == id {
			return &c.Rules[i]
		}
	}
	return nil
}

// GetEnabledRules returns only the enabled rules.
func (c *StyleConfiguration) GetEnabledRules() []StyleRule {
	var enabled []StyleRule
	for _, rule := range c.Rules {
		if rule.Enabled {
			enabled = append(enabled, rule)
		}
	}
	return enabled
}

// DefaultStyleConfiguration returns the default style configuration with all default rules.
func DefaultStyleConfiguration() *StyleConfiguration {
	now := time.Now()
	return &StyleConfiguration{
		ID:         "default",
		Name:       "default",
		Version:    "1.0.0",
		Rules:      DefaultRules(),
		CreatedAt:  now,
		ModifiedAt: now,
	}
}

// ToYAML serializes the configuration to YAML.
func (c *StyleConfiguration) ToYAML() ([]byte, error) {
	return yaml.Marshal(c)
}

// StyleConfigurationFromYAML parses a configuration from YAML.
func StyleConfigurationFromYAML(data []byte) (*StyleConfiguration, error) {
	var config StyleConfiguration
	if err := yaml.Unmarshal(data, &config); err != nil {
		return nil, err
	}
	return &config, nil
}
