package workflow

import (
	"encoding/json"
	"strings"
)

// cleanJSON removes markdown code blocks and trims whitespace from JSON content.
func cleanJSON(content string) string {
	content = strings.TrimSpace(content)
	content = strings.TrimPrefix(content, "```json")
	content = strings.TrimPrefix(content, "```")
	content = strings.TrimSuffix(content, "```")
	return strings.TrimSpace(content)
}

// parseJSON parses cleaned JSON content into the target struct.
func parseJSON(content string, target any) error {
	return json.Unmarshal([]byte(content), target)
}
