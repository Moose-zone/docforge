package storage

import (
	"fmt"
	"os"
	"path/filepath"
)

// Directory structure constants.
const (
	RootDir      = ".docforge"
	ArtifactsDir = "artifacts"
	LinksDir     = "links"
	CorpusDir    = "corpus"
	IndexDir     = "index"
	VersionsDir  = "versions"
	// New directories for document agents
	StyleDirName   = "style"
	ConfigsDirName = "configs"
	DriftDirName   = "drift"
	ReportsDirName = "reports"
	// New directories for PR/FAQ workflow (004-prfaq-workflow)
	PromptsDirName    = "prompts"
	SessionsDirName   = "sessions"
	DocumentsDirName  = "documents"
)

// Paths holds the resolved paths for storage directories.
type Paths struct {
	Root      string
	Artifacts string
	Links     string
	Corpus    string
	Index     string
	// New paths for document agents
	Style   string
	Configs string
	Drift   string
	Reports string
	// New paths for PR/FAQ workflow (004-prfaq-workflow)
	Prompts   string
	Sessions  string
	Documents string
}

// NewPaths creates a new Paths instance rooted at the given base directory.
func NewPaths(baseDir string) *Paths {
	root := filepath.Join(baseDir, RootDir)
	styleDir := filepath.Join(root, StyleDirName)
	return &Paths{
		Root:      root,
		Artifacts: filepath.Join(root, ArtifactsDir),
		Links:     filepath.Join(root, LinksDir),
		Corpus:    filepath.Join(root, CorpusDir),
		Index:     filepath.Join(root, IndexDir),
		Style:     styleDir,
		Configs:   filepath.Join(styleDir, ConfigsDirName),
		Drift:     filepath.Join(root, DriftDirName),
		Reports:   filepath.Join(root, ReportsDirName),
		// PR/FAQ workflow paths
		Prompts:   filepath.Join(root, PromptsDirName),
		Sessions:  filepath.Join(root, SessionsDirName),
		Documents: filepath.Join(root, DocumentsDirName),
	}
}

// EnsureDirectories creates all required storage directories.
func (p *Paths) EnsureDirectories() error {
	dirs := []string{
		p.Root,
		p.Artifacts,
		p.Links,
		p.Corpus,
		p.Index,
		p.Style,
		p.Configs,
		p.Drift,
		p.Reports,
		filepath.Join(p.Reports, "consistency"),
		filepath.Join(p.Reports, "coverage"),
		// PR/FAQ workflow directories
		p.Prompts,
		p.Sessions,
		p.Documents,
	}

	for _, dir := range dirs {
		if err := os.MkdirAll(dir, 0755); err != nil {
			return fmt.Errorf("failed to create directory %s: %w", dir, err)
		}
	}

	return nil
}

// ArtifactPath returns the path for an artifact JSON file.
func (p *Paths) ArtifactPath(id string) string {
	return filepath.Join(p.Artifacts, id, "artifact.json")
}

// ArtifactDir returns the directory for an artifact.
func (p *Paths) ArtifactDir(id string) string {
	return filepath.Join(p.Artifacts, id)
}

// VersionPath returns the path for a version JSON file.
func (p *Paths) VersionPath(artifactID string, version int) string {
	return filepath.Join(p.Artifacts, artifactID, VersionsDir, fmt.Sprintf("%d.json", version))
}

// VersionsDir returns the versions directory for an artifact.
func (p *Paths) VersionsPath(artifactID string) string {
	return filepath.Join(p.Artifacts, artifactID, VersionsDir)
}

// LinkPath returns the path for a link JSON file.
func (p *Paths) LinkPath(id string) string {
	return filepath.Join(p.Links, id+".json")
}

// CorpusPath returns the path for a corpus JSON file.
func (p *Paths) CorpusPath(id string) string {
	return filepath.Join(p.Corpus, id+".json")
}

// IndexPath returns the path for the search index.
func (p *Paths) IndexPath() string {
	return filepath.Join(p.Index, "bleve")
}

// QualityPath returns the path for an artifact's quality score JSON file.
func (p *Paths) QualityPath(artifactID string) string {
	return filepath.Join(p.Artifacts, artifactID, "quality.json")
}

// Exists checks if the storage root directory exists.
func (p *Paths) Exists() bool {
	_, err := os.Stat(p.Root)
	return err == nil
}

// =========================================================================
// PR/FAQ Workflow Paths (004-prfaq-workflow)
// =========================================================================

// PromptPath returns the path for a writing prompt JSON file.
func (p *Paths) PromptPath(id string) string {
	return filepath.Join(p.Prompts, id+".json")
}

// SessionPath returns the path for a workflow session JSON file.
func (p *Paths) SessionPath(id string) string {
	return filepath.Join(p.Sessions, id+".json")
}

// DocumentPath returns the path for a PR/FAQ document JSON file.
func (p *Paths) DocumentPath(id string) string {
	return filepath.Join(p.Documents, id+".json")
}
