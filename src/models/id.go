package models

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
)

// IDPrefix constants for different entity types.
const (
	ArtifactIDPrefix = "art-"
	LinkIDPrefix     = "lnk-"
	CorpusIDPrefix   = "corpus-"
)

// GenerateID creates a new unique identifier with the given prefix.
// Format: <prefix><8 hex chars> (e.g., art-a1b2c3d4)
func GenerateID(prefix string) (string, error) {
	bytes := make([]byte, 4) // 4 bytes = 8 hex chars
	if _, err := rand.Read(bytes); err != nil {
		return "", fmt.Errorf("failed to generate random bytes: %w", err)
	}
	return prefix + hex.EncodeToString(bytes), nil
}

// GenerateArtifactID creates a new artifact ID.
func GenerateArtifactID() (string, error) {
	return GenerateID(ArtifactIDPrefix)
}

// GenerateLinkID creates a new document link ID.
func GenerateLinkID() (string, error) {
	return GenerateID(LinkIDPrefix)
}

// GenerateCorpusID creates a new research corpus ID.
func GenerateCorpusID() (string, error) {
	return GenerateID(CorpusIDPrefix)
}
