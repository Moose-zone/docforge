package storage

import (
	"context"
	"fmt"
	"os"
	"path/filepath"

	"github.com/docforge/research/src/models"
	"gopkg.in/yaml.v3"
)

// StyleDir is the directory for style configurations.
const StyleDir = "style"

// ConfigsDir is the subdirectory for custom style configurations.
const ConfigsDir = "configs"

// DefaultConfigFile is the default style configuration filename.
const DefaultConfigFile = "default.yaml"

// StyleConfigStore defines storage operations for style configurations.
type StyleConfigStore interface {
	// SaveStyleConfig persists a style configuration.
	SaveStyleConfig(ctx context.Context, config *models.StyleConfiguration) error

	// GetStyleConfig retrieves a style configuration by ID.
	GetStyleConfig(ctx context.Context, id string) (*models.StyleConfiguration, error)

	// GetDefaultStyleConfig retrieves the default style configuration.
	GetDefaultStyleConfig(ctx context.Context) (*models.StyleConfiguration, error)

	// DeleteStyleConfig removes a style configuration.
	DeleteStyleConfig(ctx context.Context, id string) error

	// ListStyleConfigs returns all style configuration IDs.
	ListStyleConfigs(ctx context.Context) ([]string, error)

	// StyleConfigExists checks if a style configuration exists.
	StyleConfigExists(ctx context.Context, id string) (bool, error)
}

// StylePaths holds resolved paths for style storage.
type StylePaths struct {
	Root    string
	Configs string
	Default string
}

// NewStylePaths creates a new StylePaths instance.
func NewStylePaths(baseDir string) *StylePaths {
	root := filepath.Join(baseDir, RootDir, StyleDir)
	return &StylePaths{
		Root:    root,
		Configs: filepath.Join(root, ConfigsDir),
		Default: filepath.Join(root, DefaultConfigFile),
	}
}

// EnsureStyleDirectories creates style storage directories.
func (p *StylePaths) EnsureStyleDirectories() error {
	dirs := []string{p.Root, p.Configs}
	for _, dir := range dirs {
		if err := os.MkdirAll(dir, 0755); err != nil {
			return fmt.Errorf("failed to create style directory %s: %w", dir, err)
		}
	}
	return nil
}

// ConfigPath returns the path for a style configuration file.
func (p *StylePaths) ConfigPath(id string) string {
	return filepath.Join(p.Configs, id+".yaml")
}

// FileStyleConfigStore implements StyleConfigStore using the filesystem.
type FileStyleConfigStore struct {
	paths *StylePaths
}

// NewFileStyleConfigStore creates a new FileStyleConfigStore.
func NewFileStyleConfigStore(baseDir string) *FileStyleConfigStore {
	return &FileStyleConfigStore{
		paths: NewStylePaths(baseDir),
	}
}

// Initialize ensures the style directories exist.
func (s *FileStyleConfigStore) Initialize(ctx context.Context) error {
	return s.paths.EnsureStyleDirectories()
}

// SaveStyleConfig persists a style configuration.
func (s *FileStyleConfigStore) SaveStyleConfig(ctx context.Context, config *models.StyleConfiguration) error {
	if err := config.Validate(); err != nil {
		return fmt.Errorf("invalid style configuration: %w", err)
	}

	path := s.paths.ConfigPath(config.ID)
	return writeYAML(path, config)
}

// GetStyleConfig retrieves a style configuration by ID.
func (s *FileStyleConfigStore) GetStyleConfig(ctx context.Context, id string) (*models.StyleConfiguration, error) {
	path := s.paths.ConfigPath(id)
	var config models.StyleConfiguration
	if err := readYAML(path, &config); err != nil {
		return nil, fmt.Errorf("failed to read style config %s: %w", id, err)
	}
	return &config, nil
}

// GetDefaultStyleConfig retrieves the default style configuration.
func (s *FileStyleConfigStore) GetDefaultStyleConfig(ctx context.Context) (*models.StyleConfiguration, error) {
	var config models.StyleConfiguration
	if err := readYAML(s.paths.Default, &config); err != nil {
		if os.IsNotExist(err) {
			// Return built-in default if file doesn't exist
			return models.DefaultStyleConfiguration(), nil
		}
		return nil, fmt.Errorf("failed to read default style config: %w", err)
	}
	return &config, nil
}

// DeleteStyleConfig removes a style configuration.
func (s *FileStyleConfigStore) DeleteStyleConfig(ctx context.Context, id string) error {
	path := s.paths.ConfigPath(id)
	return deleteFile(path)
}

// ListStyleConfigs returns all style configuration IDs.
func (s *FileStyleConfigStore) ListStyleConfigs(ctx context.Context) ([]string, error) {
	files, err := listFiles(s.paths.Configs, "*.yaml")
	if err != nil {
		return nil, fmt.Errorf("failed to list style configs: %w", err)
	}

	ids := make([]string, 0, len(files))
	for _, f := range files {
		id := f[:len(f)-5] // Remove .yaml extension
		ids = append(ids, id)
	}
	return ids, nil
}

// StyleConfigExists checks if a style configuration exists.
func (s *FileStyleConfigStore) StyleConfigExists(ctx context.Context, id string) (bool, error) {
	path := s.paths.ConfigPath(id)
	return fileExists(path), nil
}

// SaveDefaultStyleConfig saves the default style configuration.
func (s *FileStyleConfigStore) SaveDefaultStyleConfig(ctx context.Context, config *models.StyleConfiguration) error {
	return writeYAML(s.paths.Default, config)
}

// readYAML reads a YAML file and unmarshals it into the target.
func readYAML(path string, target any) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	return yaml.Unmarshal(data, target)
}

// writeYAML marshals the source to YAML and writes it to a file.
func writeYAML(path string, source any) error {
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return fmt.Errorf("failed to create directory %s: %w", dir, err)
	}

	data, err := yaml.Marshal(source)
	if err != nil {
		return fmt.Errorf("failed to marshal YAML: %w", err)
	}

	if err := os.WriteFile(path, data, 0644); err != nil {
		return fmt.Errorf("failed to write file %s: %w", path, err)
	}

	return nil
}
