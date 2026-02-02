package workflow

import (
	"context"
	"fmt"
	"time"

	"github.com/docforge/research/src/llm"
	"github.com/docforge/research/src/models"
	"github.com/docforge/research/src/storage"
)

// Service orchestrates the complete PR/FAQ generation workflow.
type Service struct {
	promptStore   storage.PromptStore
	sessionStore  storage.SessionStore
	documentStore storage.DocumentStore
	artifactStore storage.ArtifactStore

	analyzer       PromptAnalyzer
	builder        DocumentBuilder
	claimExtractor ClaimExtractor
	researcher     ResearchGenerator
	qualityScorer  QualityScorer

	// Optional callbacks
	progressCallback ProgressCallback
}

// ProgressCallback is called during workflow execution to report progress.
type ProgressCallback func(status *Status)

// Status provides current workflow state for progress tracking.
type Status struct {
	SessionID   string
	Stage       models.WorkflowStage
	Progress    float64
	StageDetail string
	Error       *models.WorkflowError
	IsComplete  bool
}

// Config holds configuration for the workflow service.
type Config struct {
	PromptStore   storage.PromptStore
	SessionStore  storage.SessionStore
	DocumentStore storage.DocumentStore
	ArtifactStore storage.ArtifactStore
	QualityStore  storage.QualityScoreStore // Optional - for quality scoring persistence
	LLMProvider   llm.Provider
	WebSearcher   WebSearcher // Optional - if nil, uses mock searcher
}

// NewService creates a new workflow service.
func NewService(cfg *Config) (*Service, error) {
	if cfg == nil {
		return nil, fmt.Errorf("config is nil")
	}
	if cfg.PromptStore == nil {
		return nil, fmt.Errorf("prompt store is required")
	}
	if cfg.SessionStore == nil {
		return nil, fmt.Errorf("session store is required")
	}
	if cfg.DocumentStore == nil {
		return nil, fmt.Errorf("document store is required")
	}
	if cfg.LLMProvider == nil {
		return nil, fmt.Errorf("LLM provider is required")
	}

	// Initialize web searcher (use mock if not provided)
	searcher := cfg.WebSearcher
	if searcher == nil {
		searcher = NewMockWebSearcher()
	}

	return &Service{
		promptStore:    cfg.PromptStore,
		sessionStore:   cfg.SessionStore,
		documentStore:  cfg.DocumentStore,
		artifactStore:  cfg.ArtifactStore,
		analyzer:       NewLLMPromptAnalyzer(cfg.LLMProvider),
		builder:        NewLLMDocumentBuilder(cfg.LLMProvider),
		claimExtractor: NewLLMClaimExtractor(cfg.LLMProvider),
		researcher:     NewLLMResearchGenerator(cfg.LLMProvider, searcher, cfg.ArtifactStore),
		qualityScorer:  NewLLMQualityScorer(cfg.LLMProvider, cfg.QualityStore, cfg.ArtifactStore),
	}, nil
}

// SetProgressCallback sets the callback for progress updates.
func (s *Service) SetProgressCallback(cb ProgressCallback) {
	s.progressCallback = cb
}

// Start initiates a new PR/FAQ workflow from a writing prompt.
// Returns the created session ID.
// Error if prompt is invalid (< 50 chars) per FR-001.
func (s *Service) Start(ctx context.Context, promptText string) (string, error) {
	// Validate prompt length (FR-001)
	if len(promptText) < models.MinPromptLength {
		return "", fmt.Errorf("prompt must be at least %d characters (got %d)", models.MinPromptLength, len(promptText))
	}

	// Create prompt
	prompt, err := models.NewWritingPrompt(promptText)
	if err != nil {
		return "", fmt.Errorf("failed to create prompt: %w", err)
	}

	// Save prompt
	if err := s.promptStore.Save(ctx, prompt); err != nil {
		return "", fmt.Errorf("failed to save prompt: %w", err)
	}

	// Create session
	session, err := models.NewWorkflowSession(prompt.ID)
	if err != nil {
		return "", fmt.Errorf("failed to create session: %w", err)
	}

	// Save session
	if err := s.sessionStore.Save(ctx, session); err != nil {
		return "", fmt.Errorf("failed to save session: %w", err)
	}

	// Report initial progress
	s.reportProgress(session, "Starting workflow...")

	// Run workflow asynchronously or synchronously depending on context
	// For now, run synchronously
	if err := s.executeWorkflow(ctx, session, prompt); err != nil {
		// Mark session as failed
		session.SetError(err)
		_ = s.sessionStore.Save(ctx, session)
		return session.ID, fmt.Errorf("workflow failed: %w", err)
	}

	return session.ID, nil
}

// executeWorkflow runs the complete workflow pipeline.
func (s *Service) executeWorkflow(ctx context.Context, session *models.WorkflowSession, prompt *models.WritingPrompt) error {
	// Stage 1: Prompt Analysis
	session.SetStage(models.WorkflowStagePromptAnalysis, 0.1)
	if err := s.sessionStore.Save(ctx, session); err != nil {
		return err
	}
	s.reportProgress(session, "Analyzing prompt...")

	analysis, err := s.analyzer.Analyze(ctx, prompt)
	if err != nil {
		return fmt.Errorf("prompt analysis failed: %w", err)
	}

	// Update prompt with inferred audience if different
	if analysis.InferredAudience != "" && analysis.InferredAudience != prompt.TargetAudience {
		prompt.SetTargetAudience(analysis.InferredAudience)
		if err := s.promptStore.Save(ctx, prompt); err != nil {
			return fmt.Errorf("failed to update prompt: %w", err)
		}
	}

	// Store research topics in session
	session.ResearchTopics = analysis.Topics
	if err := s.sessionStore.Save(ctx, session); err != nil {
		return err
	}

	// Stage 2: Research Plan (topics identified)
	session.SetStage(models.WorkflowStageResearchPlan, 0.2)
	if err := s.sessionStore.Save(ctx, session); err != nil {
		return err
	}
	s.reportProgress(session, fmt.Sprintf("Identified %d research topics", len(analysis.Topics)))

	// Stage 3: Research Gather
	session.SetStage(models.WorkflowStageResearchGather, 0.3)
	if err := s.sessionStore.Save(ctx, session); err != nil {
		return err
	}
	s.reportProgress(session, "Gathering research...")

	// Generate research artifacts
	var artifacts []*models.Artifact
	if s.researcher != nil {
		researchOutput, err := s.researcher.Generate(ctx, analysis.Topics)
		if err != nil {
			// Log but continue - research is supplementary
			s.reportProgress(session, fmt.Sprintf("Research generation warning: %s", err.Error()))
		} else {
			artifacts = researchOutput.Artifacts

			// Store artifact IDs in session
			for _, art := range artifacts {
				session.ArtifactIDs = append(session.ArtifactIDs, art.ID)
			}
			if err := s.sessionStore.Save(ctx, session); err != nil {
				return err
			}

			s.reportProgress(session, fmt.Sprintf("Generated %d research artifacts (%d queries failed)",
				researchOutput.Stats.ArtifactsCreated, len(researchOutput.FailedQueries)))
		}
	}

	// Stage 4: Research Score
	session.SetStage(models.WorkflowStageResearchScore, 0.5)
	if err := s.sessionStore.Save(ctx, session); err != nil {
		return err
	}
	s.reportProgress(session, "Scoring research quality...")

	// Score artifacts for quality
	var qualityScores map[string]*models.QualityScore
	if s.qualityScorer != nil && len(artifacts) > 0 {
		scores, err := s.qualityScorer.ScoreArtifacts(ctx, artifacts)
		if err != nil {
			// Log but continue - quality scoring is supplementary
			s.reportProgress(session, fmt.Sprintf("Quality scoring warning: %s", err.Error()))
		} else {
			qualityScores = scores
			s.reportProgress(session, fmt.Sprintf("Scored %d artifacts for quality", len(scores)))
		}
	}

	// Stage 5: Document Build
	session.SetStage(models.WorkflowStageDocumentBuild, 0.6)
	if err := s.sessionStore.Save(ctx, session); err != nil {
		return err
	}
	s.reportProgress(session, "Building PR/FAQ document...")

	buildReq := &BuildRequest{
		Session:   session,
		Analysis:  analysis,
		Prompt:    prompt,
		Artifacts: artifacts,
	}

	doc, err := s.builder.Build(ctx, buildReq)
	if err != nil {
		return fmt.Errorf("document build failed: %w", err)
	}

	// Extract and mark claims for each section
	for section, content := range doc.Sections {
		claims, err := s.claimExtractor.ExtractClaims(ctx, &content)
		if err != nil {
			// Log but don't fail - claims are supplementary
			continue
		}

		// Mark unverified claims (FR-015)
		claims = s.claimExtractor.MarkUnverifiedClaims(claims, artifacts)
		content.Claims = claims
		doc.Sections[section] = content
	}

	// Save document
	if err := s.documentStore.Save(ctx, doc); err != nil {
		return fmt.Errorf("failed to save document: %w", err)
	}

	// Update session with document ID
	session.DocumentID = doc.ID
	if err := s.sessionStore.Save(ctx, session); err != nil {
		return err
	}

	// Stage 6: Citation Generation (US4 will enhance)
	session.SetStage(models.WorkflowStageCitationGen, 0.9)
	if err := s.sessionStore.Save(ctx, session); err != nil {
		return err
	}
	s.reportProgress(session, "Generating citations...")

	// Generate basic citations from artifacts with quality scores
	for i, art := range artifacts {
		citation, err := models.NewCitation(art.ID, art.Title, i+1)
		if err != nil {
			continue
		}

		// Add quality score if available
		if qualityScores != nil {
			if score, ok := qualityScores[art.ID]; ok {
				citation.SetQualityScore(score.Value)
			}
		}

		// Set source URL
		citation.SetSourceURL(art.SourceRef.URL)
		doc.AddCitation(*citation)
	}

	// Save document with citations
	if err := s.documentStore.Save(ctx, doc); err != nil {
		return fmt.Errorf("failed to save document with citations: %w", err)
	}

	// Stage 7: Complete
	session.SetStage(models.WorkflowStageComplete, 1.0)
	now := time.Now().UTC()
	session.CompletedAt = &now
	if err := s.sessionStore.Save(ctx, session); err != nil {
		return err
	}
	s.reportProgress(session, "Workflow complete!")

	return nil
}

// GetStatus returns the current status of a workflow session.
func (s *Service) GetStatus(ctx context.Context, sessionID string) (*Status, error) {
	session, err := s.sessionStore.Get(ctx, sessionID)
	if err != nil {
		return nil, fmt.Errorf("session not found: %w", err)
	}

	return &Status{
		SessionID:   session.ID,
		Stage:       session.Stage,
		Progress:    session.Progress,
		StageDetail: getStageDetail(session.Stage),
		Error:       session.Error,
		IsComplete:  session.IsComplete(),
	}, nil
}

// GetDocument returns the generated PR/FAQ document.
func (s *Service) GetDocument(ctx context.Context, sessionID string) (*models.PRFAQDocument, error) {
	session, err := s.sessionStore.Get(ctx, sessionID)
	if err != nil {
		return nil, fmt.Errorf("session not found: %w", err)
	}

	if !session.IsComplete() {
		return nil, fmt.Errorf("workflow not complete: current stage is %s", session.Stage)
	}

	if session.Stage == models.WorkflowStageFailed {
		return nil, fmt.Errorf("workflow failed: %s", session.Error.Message)
	}

	if session.DocumentID == "" {
		return nil, fmt.Errorf("no document generated for session")
	}

	doc, err := s.documentStore.Get(ctx, session.DocumentID)
	if err != nil {
		return nil, fmt.Errorf("failed to retrieve document: %w", err)
	}

	return doc, nil
}

// Cancel stops an in-progress workflow.
func (s *Service) Cancel(ctx context.Context, sessionID string) error {
	session, err := s.sessionStore.Get(ctx, sessionID)
	if err != nil {
		return fmt.Errorf("session not found: %w", err)
	}

	if session.IsComplete() {
		return fmt.Errorf("cannot cancel completed workflow")
	}

	session.SetError(fmt.Errorf("workflow cancelled by user"))
	if err := s.sessionStore.Save(ctx, session); err != nil {
		return fmt.Errorf("failed to save cancelled session: %w", err)
	}

	return nil
}

// ListSessions returns all workflow sessions, optionally filtered.
func (s *Service) ListSessions(ctx context.Context, completedOnly *bool, stage *models.WorkflowStage) ([]*models.WorkflowSession, error) {
	if completedOnly != nil && *completedOnly {
		return s.sessionStore.FindCompleted(ctx)
	}

	if stage != nil {
		return s.sessionStore.FindByStage(ctx, *stage)
	}

	// Return all sessions
	ids, err := s.sessionStore.List(ctx)
	if err != nil {
		return nil, err
	}

	var sessions []*models.WorkflowSession
	for _, id := range ids {
		session, err := s.sessionStore.Get(ctx, id)
		if err != nil {
			continue
		}
		sessions = append(sessions, session)
	}

	return sessions, nil
}

// RegenerateSection regenerates a specific section without restarting the workflow.
func (s *Service) RegenerateSection(ctx context.Context, sessionID string, section models.PRFAQSection) error {
	session, err := s.sessionStore.Get(ctx, sessionID)
	if err != nil {
		return fmt.Errorf("session not found: %w", err)
	}

	if !session.IsComplete() || session.Stage == models.WorkflowStageFailed {
		return fmt.Errorf("can only regenerate sections for completed workflows")
	}

	doc, err := s.documentStore.Get(ctx, session.DocumentID)
	if err != nil {
		return fmt.Errorf("document not found: %w", err)
	}

	// Get prompt for context
	prompt, err := s.promptStore.Get(ctx, session.PromptID)
	if err != nil {
		return fmt.Errorf("prompt not found: %w", err)
	}

	// Get artifacts for context
	var artifacts []*models.Artifact
	for _, id := range session.ArtifactIDs {
		art, err := s.artifactStore.Get(ctx, id)
		if err == nil {
			artifacts = append(artifacts, art)
		}
	}

	// Re-analyze prompt for context
	analysis, err := s.analyzer.Analyze(ctx, prompt)
	if err != nil {
		return fmt.Errorf("prompt re-analysis failed: %w", err)
	}

	// Build just this section
	sectionReq := &SectionRequest{
		Section:   section,
		Document:  doc,
		Analysis:  analysis,
		Prompt:    prompt,
		Artifacts: artifacts,
	}

	newContent, err := s.builder.BuildSection(ctx, sectionReq)
	if err != nil {
		return fmt.Errorf("section regeneration failed: %w", err)
	}

	// Mark as regenerated
	newContent.Regenerated = true

	// Update document
	doc.AddSection(*newContent)

	// Extract claims for new section
	claims, err := s.claimExtractor.ExtractClaims(ctx, newContent)
	if err == nil {
		claims = s.claimExtractor.MarkUnverifiedClaims(claims, artifacts)
		newContent.Claims = claims
		doc.Sections[section] = *newContent
	}

	// Save document
	if err := s.documentStore.Save(ctx, doc); err != nil {
		return fmt.Errorf("failed to save document: %w", err)
	}

	return nil
}

// GetArtifacts returns the research artifacts generated for a workflow session.
func (s *Service) GetArtifacts(ctx context.Context, sessionID string) ([]*models.Artifact, error) {
	session, err := s.sessionStore.Get(ctx, sessionID)
	if err != nil {
		return nil, fmt.Errorf("session not found: %w", err)
	}

	if s.artifactStore == nil {
		return nil, fmt.Errorf("artifact store not configured")
	}

	var artifacts []*models.Artifact
	for _, id := range session.ArtifactIDs {
		art, err := s.artifactStore.Get(ctx, id)
		if err != nil {
			continue // Skip missing artifacts
		}
		artifacts = append(artifacts, art)
	}

	return artifacts, nil
}

// reportProgress calls the progress callback if set.
func (s *Service) reportProgress(session *models.WorkflowSession, detail string) {
	if s.progressCallback == nil {
		return
	}

	s.progressCallback(&Status{
		SessionID:   session.ID,
		Stage:       session.Stage,
		Progress:    session.Progress,
		StageDetail: detail,
		Error:       session.Error,
		IsComplete:  session.IsComplete(),
	})
}

// getStageDetail returns a human-readable description of a workflow stage.
func getStageDetail(stage models.WorkflowStage) string {
	switch stage {
	case models.WorkflowStagePromptAnalysis:
		return "Analyzing prompt and identifying research topics"
	case models.WorkflowStageResearchPlan:
		return "Planning research queries"
	case models.WorkflowStageResearchGather:
		return "Gathering research from web sources"
	case models.WorkflowStageResearchScore:
		return "Scoring research artifact quality"
	case models.WorkflowStageDocumentBuild:
		return "Building PR/FAQ document sections"
	case models.WorkflowStageCitationGen:
		return "Generating citations page"
	case models.WorkflowStageComplete:
		return "Workflow completed successfully"
	case models.WorkflowStageFailed:
		return "Workflow failed"
	default:
		return string(stage)
	}
}
