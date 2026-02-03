// Package models defines the domain entities for the research library.
package models

import (
	"errors"
	"strings"
	"time"
)

// MinFAQEntries is the minimum number of FAQ entries required (FR-013).
const MinFAQEntries = 3

// PRFAQDocument represents the generated PR/FAQ document.
// ID pattern: prfaq-<8 hex chars>
type PRFAQDocument struct {
	ID             string                     `json:"id"`             // prfaq-xxxxxxxx
	SessionID      string                     `json:"sessionId"`      // Reference to WorkflowSession
	Title          string                     `json:"title"`          // Document title
	TargetAudience string                     `json:"targetAudience"` // Inherited from prompt (FR-016)
	Sections       map[PRFAQSection]SectionContent `json:"sections"`  // Document sections
	FAQEntries     []FAQEntry                 `json:"faqEntries"`     // FAQ question-answer pairs
	Citations      []Citation                 `json:"citations"`      // Citation entries
	CreatedAt      time.Time                  `json:"createdAt"`      // When document was created
	ModifiedAt     time.Time                  `json:"modifiedAt"`     // Last modification time
}

// Validate checks if the PRFAQDocument is valid.
func (d *PRFAQDocument) Validate() error {
	if d.ID == "" {
		return errors.New("document ID is required")
	}
	if !strings.HasPrefix(d.ID, PRFAQIDPrefix) {
		return errors.New("document ID must start with 'prfaq-'")
	}
	if d.SessionID == "" {
		return errors.New("session ID is required")
	}
	if !strings.HasPrefix(d.SessionID, SessionIDPrefix) {
		return errors.New("session ID must start with 'wfs-'")
	}
	if d.Title == "" {
		return errors.New("document title is required")
	}
	if d.TargetAudience == "" {
		return errors.New("target audience is required")
	}

	// Check required sections (FR-006)
	requiredSections := []PRFAQSection{
		PRFAQSectionHeadline,
		PRFAQSectionProblem,
		PRFAQSectionSolution,
	}
	for _, section := range requiredSections {
		if _, exists := d.Sections[section]; !exists {
			return errors.New("missing required section: " + string(section))
		}
	}

	// Check minimum FAQ entries (FR-013)
	if len(d.FAQEntries) < MinFAQEntries {
		return errors.New("document must have at least 3 FAQ entries")
	}

	if d.CreatedAt.IsZero() {
		return errors.New("created at timestamp is required")
	}

	return nil
}

// NewPRFAQDocument creates a new PRFAQDocument with generated ID.
func NewPRFAQDocument(sessionID, title, targetAudience string) (*PRFAQDocument, error) {
	id, err := GeneratePRFAQID()
	if err != nil {
		return nil, err
	}

	now := time.Now().UTC()
	doc := &PRFAQDocument{
		ID:             id,
		SessionID:      sessionID,
		Title:          title,
		TargetAudience: targetAudience,
		Sections:       make(map[PRFAQSection]SectionContent),
		FAQEntries:     []FAQEntry{},
		Citations:      []Citation{},
		CreatedAt:      now,
		ModifiedAt:     now,
	}

	return doc, nil
}

// AddSection adds or updates a section in the document.
func (d *PRFAQDocument) AddSection(section SectionContent) {
	d.Sections[section.Section] = section
	d.ModifiedAt = time.Now().UTC()
}

// AddFAQEntry adds a FAQ entry to the document.
func (d *PRFAQDocument) AddFAQEntry(entry FAQEntry) {
	d.FAQEntries = append(d.FAQEntries, entry)
	d.ModifiedAt = time.Now().UTC()
}

// AddCitation adds a citation to the document.
func (d *PRFAQDocument) AddCitation(citation Citation) {
	d.Citations = append(d.Citations, citation)
	d.ModifiedAt = time.Now().UTC()
}

// GetSection returns a section by type, or nil if not found.
func (d *PRFAQDocument) GetSection(section PRFAQSection) *SectionContent {
	if content, exists := d.Sections[section]; exists {
		return &content
	}
	return nil
}

// SectionContent represents content for a PR/FAQ section with claim tracking.
type SectionContent struct {
	Section     PRFAQSection `json:"section"`     // Section type
	Content     string       `json:"content"`     // Markdown content
	Claims      []Claim      `json:"claims"`      // Identified claims
	GeneratedAt time.Time    `json:"generatedAt"` // When section was generated
	Regenerated bool         `json:"regenerated"` // FR-014: section was regenerated
}

// NewSectionContent creates a new SectionContent.
func NewSectionContent(section PRFAQSection, content string) *SectionContent {
	return &SectionContent{
		Section:     section,
		Content:     content,
		Claims:      []Claim{},
		GeneratedAt: time.Now().UTC(),
		Regenerated: false,
	}
}

// AddClaim adds a claim to the section.
func (s *SectionContent) AddClaim(claim Claim) {
	s.Claims = append(s.Claims, claim)
}

// Claim represents a factual claim within the document.
// ID pattern: clm-<8 hex chars>
type Claim struct {
	ID           string            `json:"id"`           // clm-xxxxxxxx
	Text         string            `json:"text"`         // The claim text
	Section      PRFAQSection      `json:"section"`      // Which section contains this
	Verification ClaimVerification `json:"verification"` // Verification status
	ArtifactIDs  []string          `json:"artifactIds"`  // Supporting artifact IDs
}

// Validate checks if the Claim is valid.
func (c *Claim) Validate() error {
	if c.ID == "" {
		return errors.New("claim ID is required")
	}
	if !strings.HasPrefix(c.ID, ClaimIDPrefix) {
		return errors.New("claim ID must start with 'clm-'")
	}
	if c.Text == "" {
		return errors.New("claim text is required")
	}
	if !c.Section.IsValid() {
		return errors.New("invalid section for claim")
	}
	if !c.Verification.IsValid() {
		return errors.New("invalid verification status")
	}
	return nil
}

// NewClaim creates a new Claim with generated ID.
func NewClaim(text string, section PRFAQSection) (*Claim, error) {
	id, err := GenerateClaimID()
	if err != nil {
		return nil, err
	}

	claim := &Claim{
		ID:           id,
		Text:         text,
		Section:      section,
		Verification: ClaimUnverified, // Default to unverified (FR-015)
		ArtifactIDs:  []string{},
	}

	return claim, nil
}

// SetVerified marks the claim as verified with supporting artifacts.
func (c *Claim) SetVerified(artifactIDs []string) {
	c.Verification = ClaimVerified
	c.ArtifactIDs = artifactIDs
}

// SetConflicted marks the claim as having conflicting sources (FR-017).
func (c *Claim) SetConflicted(artifactIDs []string) {
	c.Verification = ClaimConflicted
	c.ArtifactIDs = artifactIDs
}

// FAQEntry represents a single FAQ question and answer.
// ID pattern: faq-<8 hex chars>
type FAQEntry struct {
	ID          string   `json:"id"`          // faq-xxxxxxxx
	Question    string   `json:"question"`    // The question
	Answer      string   `json:"answer"`      // The answer
	Category    string   `json:"category"`    // "customer" or "internal"
	ArtifactIDs []string `json:"artifactIds"` // Supporting research
	Order       int      `json:"order"`       // Display order
}

// Validate checks if the FAQEntry is valid.
func (f *FAQEntry) Validate() error {
	if f.ID == "" {
		return errors.New("FAQ ID is required")
	}
	if !strings.HasPrefix(f.ID, FAQIDPrefix) {
		return errors.New("FAQ ID must start with 'faq-'")
	}
	if f.Question == "" {
		return errors.New("FAQ question is required")
	}
	if f.Answer == "" {
		return errors.New("FAQ answer is required")
	}
	if f.Category != "customer" && f.Category != "internal" {
		return errors.New("FAQ category must be 'customer' or 'internal'")
	}
	return nil
}

// NewFAQEntry creates a new FAQEntry with generated ID.
func NewFAQEntry(question, answer, category string, order int) (*FAQEntry, error) {
	id, err := GenerateFAQID()
	if err != nil {
		return nil, err
	}

	entry := &FAQEntry{
		ID:          id,
		Question:    question,
		Answer:      answer,
		Category:    category,
		ArtifactIDs: []string{},
		Order:       order,
	}

	if err := entry.Validate(); err != nil {
		return nil, err
	}

	return entry, nil
}
