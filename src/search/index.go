package search

import (
	"fmt"
	"os"

	"github.com/blevesearch/bleve/v2"
	"github.com/blevesearch/bleve/v2/analysis/analyzer/keyword"
	"github.com/blevesearch/bleve/v2/analysis/analyzer/standard"
	"github.com/blevesearch/bleve/v2/mapping"
)

// Index wraps a Bleve index for artifact search.
type Index struct {
	index bleve.Index
	path  string
}

// OpenIndex opens an existing index or creates a new one.
func OpenIndex(path string) (*Index, error) {
	var idx bleve.Index
	var err error

	if _, statErr := os.Stat(path); os.IsNotExist(statErr) {
		idx, err = createIndex(path)
	} else {
		idx, err = bleve.Open(path)
	}

	if err != nil {
		return nil, fmt.Errorf("failed to open/create index: %w", err)
	}

	return &Index{
		index: idx,
		path:  path,
	}, nil
}

// createIndex creates a new Bleve index with artifact field mappings.
func createIndex(path string) (bleve.Index, error) {
	indexMapping := buildIndexMapping()
	return bleve.New(path, indexMapping)
}

// buildIndexMapping creates the field mapping for artifacts.
func buildIndexMapping() mapping.IndexMapping {
	indexMapping := bleve.NewIndexMapping()

	// Create artifact document mapping
	artifactMapping := bleve.NewDocumentMapping()

	// ID - keyword (exact match)
	idMapping := bleve.NewTextFieldMapping()
	idMapping.Analyzer = keyword.Name
	artifactMapping.AddFieldMappingsAt("id", idMapping)

	// Title - full text search
	titleMapping := bleve.NewTextFieldMapping()
	titleMapping.Analyzer = standard.Name
	titleMapping.Store = true
	artifactMapping.AddFieldMappingsAt("title", titleMapping)

	// Content - full text search
	contentMapping := bleve.NewTextFieldMapping()
	contentMapping.Analyzer = standard.Name
	artifactMapping.AddFieldMappingsAt("content", contentMapping)

	// Tags - keyword (exact match), multiple values
	tagsMapping := bleve.NewTextFieldMapping()
	tagsMapping.Analyzer = keyword.Name
	artifactMapping.AddFieldMappingsAt("tags", tagsMapping)

	// Confidence - keyword (exact match)
	confidenceMapping := bleve.NewTextFieldMapping()
	confidenceMapping.Analyzer = keyword.Name
	artifactMapping.AddFieldMappingsAt("confidence", confidenceMapping)

	// SourceType - keyword (exact match)
	sourceTypeMapping := bleve.NewTextFieldMapping()
	sourceTypeMapping.Analyzer = keyword.Name
	artifactMapping.AddFieldMappingsAt("sourceType", sourceTypeMapping)

	// ContentStatus - keyword (exact match)
	statusMapping := bleve.NewTextFieldMapping()
	statusMapping.Analyzer = keyword.Name
	artifactMapping.AddFieldMappingsAt("contentStatus", statusMapping)

	// CreatedAt - date for range queries
	createdAtMapping := bleve.NewDateTimeFieldMapping()
	artifactMapping.AddFieldMappingsAt("createdAt", createdAtMapping)

	// ModifiedAt - date for range queries
	modifiedAtMapping := bleve.NewDateTimeFieldMapping()
	artifactMapping.AddFieldMappingsAt("modifiedAt", modifiedAtMapping)

	// Register the artifact document type
	indexMapping.AddDocumentMapping("artifact", artifactMapping)
	indexMapping.DefaultMapping = artifactMapping

	return indexMapping
}

// Close closes the index.
func (i *Index) Close() error {
	return i.index.Close()
}

// Bleve returns the underlying Bleve index.
func (i *Index) Bleve() bleve.Index {
	return i.index
}
