package models

import (
	"strings"
	"testing"
)

func TestPRFAQSection_IsValid(t *testing.T) {
	validSections := []PRFAQSection{
		PRFAQSectionHeadline,
		PRFAQSectionSubheadline,
		PRFAQSectionSummary,
		PRFAQSectionProblem,
		PRFAQSectionSolution,
		PRFAQSectionQuote,
		PRFAQSectionCTA,
		PRFAQSectionFAQ,
		PRFAQSectionCitations,
	}

	for _, section := range validSections {
		if !section.IsValid() {
			t.Errorf("Section %v should be valid", section)
		}
	}

	invalidSection := PRFAQSection("invalid_section")
	if invalidSection.IsValid() {
		t.Error("Invalid section should not be valid")
	}
}

func TestClaimVerification_IsValid(t *testing.T) {
	validVerifications := []ClaimVerification{
		ClaimVerified,
		ClaimUnverified,
		ClaimConflicted,
	}

	for _, v := range validVerifications {
		if !v.IsValid() {
			t.Errorf("Verification %v should be valid", v)
		}
	}

	invalidVerification := ClaimVerification("invalid")
	if invalidVerification.IsValid() {
		t.Error("Invalid verification should not be valid")
	}
}

func TestNewPRFAQDocument(t *testing.T) {
	sessionID := "wfs-12345678"
	title := "Test Product"
	audience := "executives"

	doc, err := NewPRFAQDocument(sessionID, title, audience)
	if err != nil {
		t.Fatalf("NewPRFAQDocument() error = %v", err)
	}

	if !strings.HasPrefix(doc.ID, PRFAQIDPrefix) {
		t.Errorf("ID should start with %s, got %s", PRFAQIDPrefix, doc.ID)
	}

	if doc.SessionID != sessionID {
		t.Errorf("SessionID = %v, want %v", doc.SessionID, sessionID)
	}

	if doc.Title != title {
		t.Errorf("Title = %v, want %v", doc.Title, title)
	}

	if doc.TargetAudience != audience {
		t.Errorf("TargetAudience = %v, want %v", doc.TargetAudience, audience)
	}

	if doc.Sections == nil {
		t.Error("Sections should be initialized")
	}

	if doc.FAQEntries == nil {
		t.Error("FAQEntries should be initialized")
	}

	if doc.Citations == nil {
		t.Error("Citations should be initialized")
	}
}

func TestPRFAQDocument_AddSection(t *testing.T) {
	doc, _ := NewPRFAQDocument("wfs-12345678", "Test", "internal")

	content := NewSectionContent(PRFAQSectionHeadline, "Test Headline")
	doc.AddSection(*content)

	if len(doc.Sections) != 1 {
		t.Errorf("Should have 1 section, got %d", len(doc.Sections))
	}

	section := doc.GetSection(PRFAQSectionHeadline)
	if section == nil {
		t.Error("Should be able to get headline section")
	}

	if section.Content != "Test Headline" {
		t.Errorf("Content = %v, want Test Headline", section.Content)
	}
}

func TestNewClaim(t *testing.T) {
	text := "Market is growing at 25% annually"
	section := PRFAQSectionProblem

	claim, err := NewClaim(text, section)
	if err != nil {
		t.Fatalf("NewClaim() error = %v", err)
	}

	if !strings.HasPrefix(claim.ID, ClaimIDPrefix) {
		t.Errorf("ID should start with %s, got %s", ClaimIDPrefix, claim.ID)
	}

	if claim.Text != text {
		t.Errorf("Text = %v, want %v", claim.Text, text)
	}

	if claim.Section != section {
		t.Errorf("Section = %v, want %v", claim.Section, section)
	}

	// Should default to unverified
	if claim.Verification != ClaimUnverified {
		t.Errorf("Verification = %v, want %v", claim.Verification, ClaimUnverified)
	}
}

func TestClaim_SetVerified(t *testing.T) {
	claim, _ := NewClaim("Test claim", PRFAQSectionSolution)

	artifactIDs := []string{"art-12345678", "art-87654321"}
	claim.SetVerified(artifactIDs)

	if claim.Verification != ClaimVerified {
		t.Errorf("Verification = %v, want %v", claim.Verification, ClaimVerified)
	}

	if len(claim.ArtifactIDs) != 2 {
		t.Errorf("Should have 2 artifact IDs, got %d", len(claim.ArtifactIDs))
	}
}

func TestNewFAQEntry(t *testing.T) {
	question := "How does it work?"
	answer := "It uses AI to analyze code."
	category := "customer"
	order := 1

	faq, err := NewFAQEntry(question, answer, category, order)
	if err != nil {
		t.Fatalf("NewFAQEntry() error = %v", err)
	}

	if !strings.HasPrefix(faq.ID, FAQIDPrefix) {
		t.Errorf("ID should start with %s, got %s", FAQIDPrefix, faq.ID)
	}

	if faq.Question != question {
		t.Errorf("Question = %v, want %v", faq.Question, question)
	}

	if faq.Answer != answer {
		t.Errorf("Answer = %v, want %v", faq.Answer, answer)
	}

	if faq.Category != category {
		t.Errorf("Category = %v, want %v", faq.Category, category)
	}

	if faq.Order != order {
		t.Errorf("Order = %v, want %v", faq.Order, order)
	}
}

func TestNewFAQEntry_InvalidCategory(t *testing.T) {
	_, err := NewFAQEntry("Q?", "A.", "invalid_category", 1)
	if err == nil {
		t.Error("Should error on invalid category")
	}
}
