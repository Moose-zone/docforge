package workflow

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/docforge/research/src/llm"
	"github.com/docforge/research/src/models"
)

// DocumentBuilder builds PR/FAQ documents from research and analysis.
type DocumentBuilder interface {
	// Build generates a complete PR/FAQ document (FR-005, FR-006).
	Build(ctx context.Context, req *BuildRequest) (*models.PRFAQDocument, error)

	// BuildSection generates a single section (FR-014 for regeneration).
	BuildSection(ctx context.Context, req *SectionRequest) (*models.SectionContent, error)
}

// BuildRequest contains the inputs for building a PR/FAQ document.
type BuildRequest struct {
	// Session is the workflow session.
	Session *models.WorkflowSession

	// Analysis is the prompt analysis result.
	Analysis *AnalysisResult

	// Prompt is the original writing prompt.
	Prompt *models.WritingPrompt

	// Artifacts are the research artifacts to use.
	Artifacts []*models.Artifact
}

// SectionRequest contains the inputs for building a single section.
type SectionRequest struct {
	// Section is the section type to generate.
	Section models.PRFAQSection

	// Document is the existing document (for context).
	Document *models.PRFAQDocument

	// Analysis is the prompt analysis result.
	Analysis *AnalysisResult

	// Prompt is the original writing prompt.
	Prompt *models.WritingPrompt

	// Artifacts are the research artifacts to use.
	Artifacts []*models.Artifact
}

// LLMDocumentBuilder implements DocumentBuilder using an LLM.
type LLMDocumentBuilder struct {
	provider llm.Provider
}

// NewLLMDocumentBuilder creates a new LLM-based document builder.
func NewLLMDocumentBuilder(provider llm.Provider) *LLMDocumentBuilder {
	return &LLMDocumentBuilder{provider: provider}
}

// Build generates a complete PR/FAQ document.
func (b *LLMDocumentBuilder) Build(ctx context.Context, req *BuildRequest) (*models.PRFAQDocument, error) {
	if req == nil || req.Session == nil || req.Prompt == nil {
		return nil, fmt.Errorf("invalid build request")
	}

	// Create the document
	doc, err := models.NewPRFAQDocument(
		req.Session.ID,
		req.Analysis.ProductName,
		req.Prompt.TargetAudience,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to create document: %w", err)
	}

	// Build each section
	sections := []models.PRFAQSection{
		models.PRFAQSectionHeadline,
		models.PRFAQSectionSubheadline,
		models.PRFAQSectionSummary,
		models.PRFAQSectionProblem,
		models.PRFAQSectionSolution,
		models.PRFAQSectionQuote,
		models.PRFAQSectionCTA,
	}

	for _, section := range sections {
		sectionReq := &SectionRequest{
			Section:   section,
			Document:  doc,
			Analysis:  req.Analysis,
			Prompt:    req.Prompt,
			Artifacts: req.Artifacts,
		}

		content, err := b.BuildSection(ctx, sectionReq)
		if err != nil {
			return nil, fmt.Errorf("failed to build section %s: %w", section, err)
		}

		doc.AddSection(*content)
	}

	// Generate FAQs (FR-013: at least 3)
	faqs, err := b.generateFAQs(ctx, req)
	if err != nil {
		return nil, fmt.Errorf("failed to generate FAQs: %w", err)
	}

	for _, faq := range faqs {
		doc.AddFAQEntry(faq)
	}

	return doc, nil
}

// BuildSection generates a single section.
func (b *LLMDocumentBuilder) BuildSection(ctx context.Context, req *SectionRequest) (*models.SectionContent, error) {
	if req == nil {
		return nil, fmt.Errorf("section request is nil")
	}

	systemPrompt := b.getSectionSystemPrompt(req.Section, req.Prompt.TargetAudience)
	userPrompt := b.getSectionUserPrompt(req)

	llmReq := &llm.CompletionRequest{
		SystemPrompt: systemPrompt,
		Messages:     []llm.Message{llm.UserMessage(userPrompt)},
		MaxTokens:    1500,
		Temperature:  0.4,
	}

	resp, err := b.provider.Complete(ctx, llmReq)
	if err != nil {
		return nil, fmt.Errorf("LLM completion failed: %w", err)
	}

	content := models.NewSectionContent(req.Section, strings.TrimSpace(resp.Content))
	return content, nil
}

// getSectionSystemPrompt returns the system prompt for a section type.
func (b *LLMDocumentBuilder) getSectionSystemPrompt(section models.PRFAQSection, audience string) string {
	base := fmt.Sprintf(`You are writing an Amazon-style PR/FAQ document for %s.
Write in a professional, compelling style appropriate for this audience.
Be specific and concrete. Avoid vague marketing language.
Use data and facts from research when available.`, audience)

	switch section {
	case models.PRFAQSectionHeadline:
		return base + `

Generate a compelling headline for a press release. The headline should:
- Be clear and specific about what is being launched
- Capture the key benefit or innovation
- Be 10-15 words maximum
- Follow AP style (capitalize first letter of major words)

Return ONLY the headline text, no quotes or formatting.`

	case models.PRFAQSectionSubheadline:
		return base + `

Generate a subheadline that:
- Expands on the headline with additional context
- Highlights a key differentiator or benefit
- Is 15-25 words
- Complements but doesn't repeat the headline

Return ONLY the subheadline text, no quotes or formatting.`

	case models.PRFAQSectionSummary:
		return base + `

Write a summary paragraph (2-3 sentences) that:
- Provides a high-level overview of the product/feature
- Mentions the target users and key benefits
- Sets context for the rest of the document

Return ONLY the summary paragraph.`

	case models.PRFAQSectionProblem:
		return base + `

Write a problem statement section (2-3 paragraphs) that:
- Clearly articulates the customer pain point
- Uses specific examples or scenarios
- Quantifies the problem when possible
- Creates urgency and relevance

Return ONLY the problem section content.`

	case models.PRFAQSectionSolution:
		return base + `

Write a solution section (2-3 paragraphs) that:
- Explains how the product/feature solves the problem
- Highlights key capabilities and differentiators
- Connects features to customer benefits
- Avoids technical jargon unless appropriate for the audience

Return ONLY the solution section content.`

	case models.PRFAQSectionQuote:
		return base + `

Generate a fictional customer quote that:
- Sounds authentic and specific (not generic praise)
- References a concrete benefit they experienced
- Includes a name and title/role
- Is 2-3 sentences

Format as: "Quote text" - Name, Title at Company

Return ONLY the quote with attribution.`

	case models.PRFAQSectionCTA:
		return base + `

Write a call-to-action section (1-2 sentences) that:
- Tells readers how to get started or learn more
- Creates a sense of next steps
- Is appropriate for the document audience

Return ONLY the call-to-action text.`

	default:
		return base
	}
}

// getSectionUserPrompt builds the user prompt with context.
func (b *LLMDocumentBuilder) getSectionUserPrompt(req *SectionRequest) string {
	var sb strings.Builder

	sb.WriteString("Product/Feature: ")
	sb.WriteString(req.Analysis.ProductName)
	sb.WriteString("\n\n")

	sb.WriteString("Problem: ")
	sb.WriteString(req.Analysis.ProblemStatement)
	sb.WriteString("\n\n")

	sb.WriteString("Key Features:\n")
	for _, f := range req.Analysis.KeyFeatures {
		sb.WriteString("- ")
		sb.WriteString(f)
		sb.WriteString("\n")
	}

	sb.WriteString("\nOriginal Description:\n")
	sb.WriteString(req.Prompt.Text)
	sb.WriteString("\n\n")

	// Include existing sections for context if building later sections
	if req.Document != nil && len(req.Document.Sections) > 0 {
		sb.WriteString("Already written sections:\n")
		for section, content := range req.Document.Sections {
			sb.WriteString(fmt.Sprintf("## %s\n%s\n\n", section, content.Content))
		}
	}

	// Include research summaries if available
	if len(req.Artifacts) > 0 {
		sb.WriteString("\nRelevant Research:\n")
		for i, art := range req.Artifacts {
			if i >= 5 { // Limit to top 5 artifacts
				break
			}
			sb.WriteString(fmt.Sprintf("- %s: %s\n", art.Title, truncate(art.Content, 200)))
		}
	}

	sb.WriteString(fmt.Sprintf("\nNow write the %s section:", req.Section))

	return sb.String()
}

// generateFAQs generates FAQ entries for the document.
func (b *LLMDocumentBuilder) generateFAQs(ctx context.Context, req *BuildRequest) ([]models.FAQEntry, error) {
	systemPrompt := fmt.Sprintf(`You are generating FAQs for an Amazon-style PR/FAQ document.
Target audience: %s

Generate FAQs that:
- Address likely questions from the target audience
- Mix "customer" FAQs (product usage, benefits) and "internal" FAQs (strategy, technical)
- Have clear, specific answers
- Reference research when supporting claims

Respond with JSON array in this format:
[
  {
    "question": "Question text?",
    "answer": "Answer text with specific details.",
    "category": "customer" or "internal"
  }
]

Generate at least 4 FAQs (2 customer, 2 internal).`, req.Prompt.TargetAudience)

	var sb strings.Builder
	sb.WriteString("Product: ")
	sb.WriteString(req.Analysis.ProductName)
	sb.WriteString("\n\nProblem: ")
	sb.WriteString(req.Analysis.ProblemStatement)
	sb.WriteString("\n\nKey Features:\n")
	for _, f := range req.Analysis.KeyFeatures {
		sb.WriteString("- " + f + "\n")
	}
	sb.WriteString("\nGenerate FAQs for this product/feature:")

	llmReq := &llm.CompletionRequest{
		SystemPrompt: systemPrompt,
		Messages:     []llm.Message{llm.UserMessage(sb.String())},
		MaxTokens:    2000,
		Temperature:  0.4,
	}

	resp, err := b.provider.Complete(ctx, llmReq)
	if err != nil {
		return nil, fmt.Errorf("LLM completion failed: %w", err)
	}

	// Parse FAQ JSON
	faqs, err := parseFAQs(resp.Content)
	if err != nil {
		return nil, fmt.Errorf("failed to parse FAQs: %w", err)
	}

	return faqs, nil
}

// parseFAQs parses the LLM response into FAQ entries.
func parseFAQs(content string) ([]models.FAQEntry, error) {
	content = strings.TrimSpace(content)
	content = strings.TrimPrefix(content, "```json")
	content = strings.TrimPrefix(content, "```")
	content = strings.TrimSuffix(content, "```")
	content = strings.TrimSpace(content)

	var rawFAQs []struct {
		Question string `json:"question"`
		Answer   string `json:"answer"`
		Category string `json:"category"`
	}

	if err := json.Unmarshal([]byte(content), &rawFAQs); err != nil {
		return nil, fmt.Errorf("invalid FAQ JSON: %w", err)
	}

	var faqs []models.FAQEntry
	for i, raw := range rawFAQs {
		faq, err := models.NewFAQEntry(raw.Question, raw.Answer, raw.Category, i+1)
		if err != nil {
			// Try with default category if validation fails
			faq, err = models.NewFAQEntry(raw.Question, raw.Answer, "customer", i+1)
			if err != nil {
				continue // Skip invalid FAQs
			}
		}
		faqs = append(faqs, *faq)
	}

	if len(faqs) < models.MinFAQEntries {
		return nil, fmt.Errorf("insufficient FAQs generated: got %d, need at least %d", len(faqs), models.MinFAQEntries)
	}

	return faqs, nil
}

// truncate shortens a string to the specified length.
func truncate(s string, maxLen int) string {
	if len(s) <= maxLen {
		return s
	}
	return s[:maxLen-3] + "..."
}
