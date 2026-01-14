// Package llm provides LLM provider interfaces and implementations.
package llm

import (
	"context"
)

// Provider defines the interface for LLM providers.
type Provider interface {
	// Name returns the provider name.
	Name() string

	// Complete sends a completion request to the LLM.
	Complete(ctx context.Context, req *CompletionRequest) (*CompletionResponse, error)

	// Close releases any resources held by the provider.
	Close() error
}

// CompletionRequest represents a request to the LLM.
type CompletionRequest struct {
	// SystemPrompt is the system prompt for the conversation.
	SystemPrompt string

	// Messages is the list of messages in the conversation.
	Messages []Message

	// MaxTokens is the maximum number of tokens in the response.
	MaxTokens int

	// Temperature controls randomness (0.0-1.0).
	Temperature float64

	// Model overrides the default model for this request.
	Model string
}

// Message represents a message in the conversation.
type Message struct {
	// Role is the message role (user, assistant, system).
	Role string

	// Content is the message content.
	Content string
}

// CompletionResponse represents the LLM response.
type CompletionResponse struct {
	// Content is the generated text.
	Content string

	// Model is the model that generated the response.
	Model string

	// Usage contains token usage information.
	Usage TokenUsage

	// FinishReason indicates why generation stopped.
	FinishReason string
}

// TokenUsage contains token usage statistics.
type TokenUsage struct {
	// PromptTokens is the number of tokens in the prompt.
	PromptTokens int

	// CompletionTokens is the number of tokens in the completion.
	CompletionTokens int

	// TotalTokens is the total number of tokens used.
	TotalTokens int
}

// RoleUser is the user role constant.
const RoleUser = "user"

// RoleAssistant is the assistant role constant.
const RoleAssistant = "assistant"

// RoleSystem is the system role constant.
const RoleSystem = "system"

// NewMessage creates a new message.
func NewMessage(role, content string) Message {
	return Message{
		Role:    role,
		Content: content,
	}
}

// UserMessage creates a user message.
func UserMessage(content string) Message {
	return NewMessage(RoleUser, content)
}

// AssistantMessage creates an assistant message.
func AssistantMessage(content string) Message {
	return NewMessage(RoleAssistant, content)
}
