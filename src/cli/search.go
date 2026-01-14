package cli

import (
	"fmt"
	"time"

	"github.com/spf13/cobra"

	"github.com/docforge/research/pkg/research"
	"github.com/docforge/research/src/models"
)

var (
	searchQuery           string
	searchTags            []string
	searchConfidence      string
	searchSourceType      string
	searchFromDate        string
	searchToDate          string
	searchSortBy          string
	searchSortDesc        bool
	searchLimit           int
	searchOffset          int
	searchQualityMin      float64
	searchQualityMax      float64
	searchQualityMinSet   bool
	searchQualityMaxSet   bool
	searchIncludeUnassessed bool
)

var searchCmd = &cobra.Command{
	Use:   "search [query]",
	Short: "Search for research artifacts",
	Long: `Search for research artifacts by keywords, tags, and filters.

The search uses full-text indexing to find relevant artifacts.
Results are ranked by relevance by default.`,
	Example: `  # Simple keyword search
  docforge-research search "API documentation"

  # Search with tag filter
  docforge-research search "authentication" --tags security,api

  # Search with confidence filter
  docforge-research search --confidence high

  # Search with date range
  docforge-research search --from 2024-01-01 --to 2024-12-31

  # Search with pagination
  docforge-research search "research" --limit 10 --offset 20

  # Sort by date
  docforge-research search --sort-by date --sort-desc

  # Search by quality score
  docforge-research search --quality-min 0.8

  # Search low-quality artifacts for review
  docforge-research search --quality-max 0.5

  # Search with quality range
  docforge-research search --quality-min 0.5 --quality-max 0.8`,
	RunE: runSearch,
}

func init() {
	rootCmd.AddCommand(searchCmd)

	searchCmd.Flags().StringVarP(&searchQuery, "query", "q", "", "Search query (can also be positional arg)")
	searchCmd.Flags().StringSliceVar(&searchTags, "tags", nil, "Filter by tags (comma-separated, AND logic)")
	searchCmd.Flags().StringVar(&searchConfidence, "confidence", "", "Filter by confidence: high, medium, low")
	searchCmd.Flags().StringVar(&searchSourceType, "source-type", "", "Filter by source type: web, document, interview, observation")
	searchCmd.Flags().StringVar(&searchFromDate, "from", "", "Filter by created date from (YYYY-MM-DD)")
	searchCmd.Flags().StringVar(&searchToDate, "to", "", "Filter by created date to (YYYY-MM-DD)")
	searchCmd.Flags().StringVar(&searchSortBy, "sort-by", "relevance", "Sort by: relevance, date, title")
	searchCmd.Flags().BoolVar(&searchSortDesc, "sort-desc", false, "Sort in descending order")
	searchCmd.Flags().IntVar(&searchLimit, "limit", 20, "Maximum number of results (max 100)")
	searchCmd.Flags().IntVar(&searchOffset, "offset", 0, "Pagination offset")
	searchCmd.Flags().Float64Var(&searchQualityMin, "quality-min", 0, "Filter by minimum quality score (0.0-1.0)")
	searchCmd.Flags().Float64Var(&searchQualityMax, "quality-max", 0, "Filter by maximum quality score (0.0-1.0)")
	searchCmd.Flags().BoolVar(&searchIncludeUnassessed, "include-unassessed", false, "Include artifacts without quality scores")
}

func runSearch(cmd *cobra.Command, args []string) error {
	ctx := cmd.Context()
	formatter := NewOutputFormatter(GetOutputFormat())

	// Get query from args or flag
	query := searchQuery
	if len(args) > 0 && query == "" {
		query = args[0]
	}

	// Create client
	client, err := research.NewClient(ctx, research.WithBaseDir(GetBaseDir()))
	if err != nil {
		return fmt.Errorf("failed to create client: %w", err)
	}
	defer client.Close(ctx)

	// Check if initialized
	if !client.IsInitialized() {
		return fmt.Errorf("research library not initialized (run 'init' first)")
	}

	// Build search input
	input := research.SearchInput{
		Query:             query,
		Tags:              searchTags,
		SortBy:            searchSortBy,
		SortDesc:          searchSortDesc,
		Limit:             searchLimit,
		Offset:            searchOffset,
		IncludeUnassessed: searchIncludeUnassessed,
	}

	// Add quality filters if specified
	if cmd.Flags().Changed("quality-min") {
		if searchQualityMin < 0.0 || searchQualityMin > 1.0 {
			return fmt.Errorf("quality-min must be between 0.0 and 1.0")
		}
		input.QualityMin = &searchQualityMin
	}
	if cmd.Flags().Changed("quality-max") {
		if searchQualityMax < 0.0 || searchQualityMax > 1.0 {
			return fmt.Errorf("quality-max must be between 0.0 and 1.0")
		}
		input.QualityMax = &searchQualityMax
	}

	// Parse confidence
	if searchConfidence != "" {
		conf := models.ConfidenceLevel(searchConfidence)
		if !conf.IsValid() {
			return fmt.Errorf("invalid confidence level: %s", searchConfidence)
		}
		input.Confidence = conf
	}

	// Parse source type
	if searchSourceType != "" {
		st := models.SourceType(searchSourceType)
		if !st.IsValid() {
			return fmt.Errorf("invalid source type: %s", searchSourceType)
		}
		input.SourceType = st
	}

	// Parse dates
	if searchFromDate != "" {
		t, err := time.Parse("2006-01-02", searchFromDate)
		if err != nil {
			return fmt.Errorf("invalid from date (use YYYY-MM-DD): %w", err)
		}
		input.FromDate = &t
	}
	if searchToDate != "" {
		t, err := time.Parse("2006-01-02", searchToDate)
		if err != nil {
			return fmt.Errorf("invalid to date (use YYYY-MM-DD): %w", err)
		}
		input.ToDate = &t
	}

	// Execute search
	result, err := client.Search(ctx, input)
	if err != nil {
		return fmt.Errorf("search failed: %w", err)
	}

	// Output result
	if GetOutputFormat() == "json" {
		return formatter.Print(result)
	}

	// Text output
	fmt.Printf("Found %d result(s) in %s\n\n", result.Total, result.Took.Round(time.Millisecond))

	if len(result.Artifacts) == 0 {
		fmt.Println("No artifacts match your search.")
		if len(result.Suggestions) > 0 {
			fmt.Println("\nSuggestions:")
			for _, s := range result.Suggestions {
				fmt.Printf("  - %s\n", s)
			}
		}
		return nil
	}

	for i, a := range result.Artifacts {
		if i > 0 {
			fmt.Println("---")
		}
		fmt.Printf("ID:         %s\n", a.ID)
		fmt.Printf("Title:      %s\n", a.Title)
		fmt.Printf("Source:     %s\n", a.SourceRef.SourceType)
		fmt.Printf("Confidence: %s\n", a.Confidence)
		if len(a.Tags) > 0 {
			fmt.Printf("Tags:       %v\n", a.Tags)
		}
		fmt.Printf("Created:    %s\n", a.CreatedAt.Format("2006-01-02"))

		// Show content snippet
		if a.Content != "" {
			content := a.Content
			if len(content) > 150 {
				content = content[:150] + "..."
			}
			fmt.Printf("Content:    %s\n", content)
		}
	}

	// Show pagination info
	if result.Total > uint64(len(result.Artifacts)) {
		fmt.Printf("\nShowing %d of %d results. Use --offset to paginate.\n",
			len(result.Artifacts), result.Total)
	}

	return nil
}
