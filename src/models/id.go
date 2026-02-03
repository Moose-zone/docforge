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

	// PR/FAQ Workflow ID prefixes (004-prfaq-workflow)
	PromptIDPrefix   = "prm-"
	SessionIDPrefix  = "wfs-"
	PRFAQIDPrefix    = "prfaq-"
	ClaimIDPrefix    = "clm-"
	CitationIDPrefix = "cit-"
	FAQIDPrefix      = "faq-"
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

// =========================================================================
// PR/FAQ Workflow ID Generators (004-prfaq-workflow)
// =========================================================================

// GeneratePromptID creates a new writing prompt ID.
func GeneratePromptID() (string, error) {
	return GenerateID(PromptIDPrefix)
}

// GenerateSessionID creates a new workflow session ID.
func GenerateSessionID() (string, error) {
	return GenerateID(SessionIDPrefix)
}

// GeneratePRFAQID creates a new PR/FAQ document ID.
func GeneratePRFAQID() (string, error) {
	return GenerateID(PRFAQIDPrefix)
}

// GenerateClaimID creates a new claim ID.
func GenerateClaimID() (string, error) {
	return GenerateID(ClaimIDPrefix)
}

// GenerateCitationID creates a new citation ID.
func GenerateCitationID() (string, error) {
	return GenerateID(CitationIDPrefix)
}

// GenerateFAQID creates a new FAQ entry ID.
func GenerateFAQID() (string, error) {
	return GenerateID(FAQIDPrefix)
}
