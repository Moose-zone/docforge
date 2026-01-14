package services

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"github.com/docforge/research/src/models"
	"github.com/docforge/research/src/storage"
)

// StyleConfigService provides style configuration management.
type StyleConfigService struct {
	logger      *slog.Logger
	configStore *storage.FileStyleConfigStore
}

// NewStyleConfigService creates a new style config service.
func NewStyleConfigService(baseDir string, logger *slog.Logger) *StyleConfigService {
	if logger == nil {
		logger = slog.Default()
	}

	return &StyleConfigService{
		logger:      logger,
		configStore: storage.NewFileStyleConfigStore(baseDir),
	}
}

// Initialize ensures the style config directories exist.
func (s *StyleConfigService) Initialize(ctx context.Context) error {
	return s.configStore.Initialize(ctx)
}

// CreateConfig creates a new style configuration with default rules.
func (s *StyleConfigService) CreateConfig(ctx context.Context, name string) (*models.StyleConfiguration, error) {
	s.logger.Info("creating style config", slog.String("name", name))

	// Generate ID
	id := fmt.Sprintf("style-%08x", time.Now().UnixNano()&0xFFFFFFFF)

	// Start with default rules
	config := models.DefaultStyleConfiguration()
	config.ID = id
	config.Name = name
	config.CreatedAt = time.Now()
	config.ModifiedAt = time.Now()

	// Validate
	if err := config.Validate(); err != nil {
		return nil, fmt.Errorf("invalid configuration: %w", err)
	}

	// Save
	if err := s.configStore.SaveStyleConfig(ctx, config); err != nil {
		return nil, fmt.Errorf("failed to save config: %w", err)
	}

	s.logger.Info("style config created",
		slog.String("id", id),
		slog.String("name", name),
	)

	return config, nil
}

// GetConfig retrieves a style configuration by ID.
func (s *StyleConfigService) GetConfig(ctx context.Context, id string) (*models.StyleConfiguration, error) {
	if id == "" || id == "default" {
		return s.configStore.GetDefaultStyleConfig(ctx)
	}
	return s.configStore.GetStyleConfig(ctx, id)
}

// SaveConfig saves a style configuration.
func (s *StyleConfigService) SaveConfig(ctx context.Context, config *models.StyleConfiguration) error {
	if err := config.Validate(); err != nil {
		return fmt.Errorf("invalid configuration: %w", err)
	}

	config.ModifiedAt = time.Now()
	return s.configStore.SaveStyleConfig(ctx, config)
}

// ListConfigs returns all style configuration IDs.
func (s *StyleConfigService) ListConfigs(ctx context.Context) ([]string, error) {
	return s.configStore.ListStyleConfigs(ctx)
}

// DeleteConfig removes a style configuration.
func (s *StyleConfigService) DeleteConfig(ctx context.Context, id string) error {
	return s.configStore.DeleteStyleConfig(ctx, id)
}

// ExtendConfig creates a new config that extends a parent config.
func (s *StyleConfigService) ExtendConfig(ctx context.Context, parentID, name string) (*models.StyleConfiguration, error) {
	s.logger.Info("extending style config",
		slog.String("parent", parentID),
		slog.String("name", name),
	)

	// Get parent config
	parent, err := s.GetConfig(ctx, parentID)
	if err != nil {
		return nil, fmt.Errorf("failed to get parent config: %w", err)
	}

	// Generate ID
	id := fmt.Sprintf("style-%08x", time.Now().UnixNano()&0xFFFFFFFF)

	// Create new config based on parent
	config := &models.StyleConfiguration{
		ID:         id,
		Name:       name,
		Version:    parent.Version,
		Extends:    parentID,
		Rules:      make([]models.StyleRule, len(parent.Rules)),
		CreatedAt:  time.Now(),
		ModifiedAt: time.Now(),
	}

	// Copy rules from parent
	copy(config.Rules, parent.Rules)

	// Validate
	if err := config.Validate(); err != nil {
		return nil, fmt.Errorf("invalid configuration: %w", err)
	}

	// Save
	if err := s.configStore.SaveStyleConfig(ctx, config); err != nil {
		return nil, fmt.Errorf("failed to save config: %w", err)
	}

	s.logger.Info("style config created (extended)",
		slog.String("id", id),
		slog.String("parent", parentID),
	)

	return config, nil
}

// ExportConfig exports a configuration as YAML.
func (s *StyleConfigService) ExportConfig(ctx context.Context, id string) ([]byte, error) {
	config, err := s.GetConfig(ctx, id)
	if err != nil {
		return nil, err
	}

	return config.ToYAML()
}

// ImportConfig imports a configuration from YAML.
func (s *StyleConfigService) ImportConfig(ctx context.Context, data []byte) (*models.StyleConfiguration, error) {
	config, err := models.StyleConfigurationFromYAML(data)
	if err != nil {
		return nil, fmt.Errorf("failed to parse YAML: %w", err)
	}

	// Generate new ID if not provided
	if config.ID == "" {
		config.ID = fmt.Sprintf("style-%08x", time.Now().UnixNano()&0xFFFFFFFF)
	}

	config.CreatedAt = time.Now()
	config.ModifiedAt = time.Now()

	// Validate
	if err := config.Validate(); err != nil {
		return nil, fmt.Errorf("invalid configuration: %w", err)
	}

	// Save
	if err := s.configStore.SaveStyleConfig(ctx, config); err != nil {
		return nil, fmt.Errorf("failed to save config: %w", err)
	}

	s.logger.Info("style config imported",
		slog.String("id", config.ID),
		slog.String("name", config.Name),
	)

	return config, nil
}

// EnableRule enables a rule in a configuration.
func (s *StyleConfigService) EnableRule(ctx context.Context, configID, ruleID string) error {
	config, err := s.GetConfig(ctx, configID)
	if err != nil {
		return err
	}

	rule := config.GetRule(ruleID)
	if rule == nil {
		return fmt.Errorf("rule not found: %s", ruleID)
	}

	rule.Enabled = true
	return s.SaveConfig(ctx, config)
}

// DisableRule disables a rule in a configuration.
func (s *StyleConfigService) DisableRule(ctx context.Context, configID, ruleID string) error {
	config, err := s.GetConfig(ctx, configID)
	if err != nil {
		return err
	}

	rule := config.GetRule(ruleID)
	if rule == nil {
		return fmt.Errorf("rule not found: %s", ruleID)
	}

	rule.Enabled = false
	return s.SaveConfig(ctx, config)
}

// SetRuleSeverity sets the severity for a rule.
func (s *StyleConfigService) SetRuleSeverity(ctx context.Context, configID, ruleID string, severity models.Severity) error {
	config, err := s.GetConfig(ctx, configID)
	if err != nil {
		return err
	}

	rule := config.GetRule(ruleID)
	if rule == nil {
		return fmt.Errorf("rule not found: %s", ruleID)
	}

	rule.Severity = severity
	return s.SaveConfig(ctx, config)
}

// SetRuleOption sets an option for a rule.
func (s *StyleConfigService) SetRuleOption(ctx context.Context, configID, ruleID, optionName string, value interface{}) error {
	config, err := s.GetConfig(ctx, configID)
	if err != nil {
		return err
	}

	rule := config.GetRule(ruleID)
	if rule == nil {
		return fmt.Errorf("rule not found: %s", ruleID)
	}

	if rule.Options == nil {
		rule.Options = make(map[string]any)
	}
	rule.Options[optionName] = value

	return s.SaveConfig(ctx, config)
}

// SaveDefaultConfig saves the default style configuration.
func (s *StyleConfigService) SaveDefaultConfig(ctx context.Context) error {
	config := models.DefaultStyleConfiguration()
	return s.configStore.SaveDefaultStyleConfig(ctx, config)
}
