package llm

import (
	"fmt"
	"os"
)

// Config holds LLM provider configuration.
type Config struct {
	// Provider is the provider name (anthropic, openai).
	Provider string `json:"provider" yaml:"provider"`

	// APIKey is the API key for the provider.
	APIKey string `json:"apiKey,omitempty" yaml:"apiKey,omitempty"`

	// Model is the default model to use.
	Model string `json:"model" yaml:"model"`

	// MaxTokens is the default max tokens.
	MaxTokens int `json:"maxTokens" yaml:"maxTokens"`

	// Temperature is the default temperature.
	Temperature float64 `json:"temperature" yaml:"temperature"`

	// BaseURL is the custom base URL (optional).
	BaseURL string `json:"baseUrl,omitempty" yaml:"baseUrl,omitempty"`

	// Timeout is the request timeout in seconds.
	Timeout int `json:"timeout" yaml:"timeout"`

	// RetryAttempts is the number of retry attempts.
	RetryAttempts int `json:"retryAttempts" yaml:"retryAttempts"`

	// RetryDelay is the delay between retries in milliseconds.
	RetryDelay int `json:"retryDelay" yaml:"retryDelay"`
}

// DefaultConfig returns the default configuration.
func DefaultConfig() *Config {
	return &Config{
		Provider:      "anthropic",
		Model:         "claude-3-5-sonnet-latest",
		MaxTokens:     4096,
		Temperature:   0.0,
		Timeout:       60,
		RetryAttempts: 3,
		RetryDelay:    1000,
	}
}

// LoadFromEnv loads configuration from environment variables.
func LoadFromEnv() *Config {
	cfg := DefaultConfig()

	if provider := os.Getenv("DOCFORGE_LLM_PROVIDER"); provider != "" {
		cfg.Provider = provider
	}

	if model := os.Getenv("DOCFORGE_LLM_MODEL"); model != "" {
		cfg.Model = model
	}

	// Load API keys based on provider
	switch cfg.Provider {
	case "anthropic":
		if key := os.Getenv("ANTHROPIC_API_KEY"); key != "" {
			cfg.APIKey = key
		}
	case "openai":
		if key := os.Getenv("OPENAI_API_KEY"); key != "" {
			cfg.APIKey = key
		}
	}

	return cfg
}

// Validate checks if the configuration is valid.
func (c *Config) Validate() error {
	if c.Provider == "" {
		return fmt.Errorf("provider is required")
	}

	if c.Provider != "anthropic" && c.Provider != "openai" {
		return fmt.Errorf("unsupported provider: %s", c.Provider)
	}

	if c.APIKey == "" {
		return fmt.Errorf("API key is required for provider %s", c.Provider)
	}

	if c.MaxTokens <= 0 {
		c.MaxTokens = 4096
	}

	if c.Temperature < 0 || c.Temperature > 1 {
		return fmt.Errorf("temperature must be between 0 and 1")
	}

	return nil
}

// NewProvider creates a provider from the configuration.
func NewProvider(cfg *Config) (Provider, error) {
	if err := cfg.Validate(); err != nil {
		return nil, err
	}

	switch cfg.Provider {
	case "anthropic":
		return NewAnthropicProvider(cfg)
	case "openai":
		return NewOpenAIProvider(cfg)
	default:
		return nil, fmt.Errorf("unsupported provider: %s", cfg.Provider)
	}
}

// NewProviderFromEnv creates a provider from environment variables.
func NewProviderFromEnv() (Provider, error) {
	cfg := LoadFromEnv()
	return NewProvider(cfg)
}
