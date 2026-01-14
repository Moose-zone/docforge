package cli

import (
	"errors"
	"fmt"
	"strconv"

	"github.com/spf13/cobra"

	"github.com/docforge/research/pkg/research"
)

var (
	qualityReason   string
	qualityAssessor string
	historyLimit    int
)

var qualityCmd = &cobra.Command{
	Use:   "quality",
	Short: "Manage artifact quality scores",
	Long: `Manage quality scores for research artifacts.

Quality scores range from 0.0 to 1.0:
  0.0       = Verified to be false or misleading
  0.1 - 0.3 = Very low confidence (questionable)
  0.3 - 0.5 = Low confidence (limited support)
  0.5 - 0.7 = Moderate confidence (reasonable support)
  0.7 - 0.9 = High confidence (well-verified)
  0.9 - 1.0 = Apodictically certain (proven, undeniable)`,
}

var qualitySetCmd = &cobra.Command{
	Use:   "set <artifact-id> <score>",
	Short: "Set or update quality score for an artifact",
	Long: `Assign or update the quality score for a research artifact.

The score must be between 0.0 and 1.0, where:
  1.0 = Apodictically certain (absolutely, demonstrably true)
  0.0 = Verified to be completely false`,
	Example: `  # Assign a quality score
  docforge-research quality set art-12345678 0.85 --reason "Verified against primary source"

  # Update score with assessor identity
  docforge-research quality set art-12345678 0.65 --reason "Found methodological issues" --assessor "reviewer@lab.edu"`,
	Args: cobra.ExactArgs(2),
	RunE: runQualitySet,
}

var qualityShowCmd = &cobra.Command{
	Use:   "show <artifact-id>",
	Short: "Show quality score for an artifact",
	Long:  `Display the current quality score and interpretation for an artifact.`,
	Example: `  # Show quality score
  docforge-research quality show art-12345678

  # Show as JSON
  docforge-research quality show art-12345678 --output json`,
	Args: cobra.ExactArgs(1),
	RunE: runQualityShow,
}

var qualityHistoryCmd = &cobra.Command{
	Use:   "history <artifact-id>",
	Short: "View quality score history for an artifact",
	Long:  `Display the complete history of quality score changes for an artifact.`,
	Example: `  # View full history
  docforge-research quality history art-12345678

  # View last 5 entries
  docforge-research quality history art-12345678 --limit 5

  # View as JSON
  docforge-research quality history art-12345678 --output json`,
	Args: cobra.ExactArgs(1),
	RunE: runQualityHistory,
}

func init() {
	// Add quality subcommand to root
	rootCmd.AddCommand(qualityCmd)

	// Add subcommands to quality
	qualityCmd.AddCommand(qualitySetCmd)
	qualityCmd.AddCommand(qualityShowCmd)
	qualityCmd.AddCommand(qualityHistoryCmd)

	// Flags for set command
	qualitySetCmd.Flags().StringVar(&qualityReason, "reason", "", "Reason for this quality assessment")
	qualitySetCmd.Flags().StringVar(&qualityAssessor, "assessor", "", "Identity of assessor (default: anonymous)")

	// Flags for history command
	qualityHistoryCmd.Flags().IntVar(&historyLimit, "limit", 0, "Limit number of history entries (0 = all)")
}

func runQualitySet(cmd *cobra.Command, args []string) error {
	ctx := cmd.Context()
	formatter := NewOutputFormatter(GetOutputFormat())
	artifactID := args[0]

	// Parse score
	score, err := strconv.ParseFloat(args[1], 64)
	if err != nil {
		return fmt.Errorf("invalid score value: %s", args[1])
	}

	// Validate score range
	if score < 0.0 || score > 1.0 {
		return fmt.Errorf("score must be between 0.0 and 1.0, got: %v", score)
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

	// Set quality score
	result, err := client.SetQualityScore(ctx, research.SetQualityScoreInput{
		ArtifactID: artifactID,
		Score:      score,
		Reason:     qualityReason,
		Assessor:   qualityAssessor,
	})
	if err != nil {
		return fmt.Errorf("failed to set quality score: %w", err)
	}

	// Output result
	if GetOutputFormat() == "json" {
		return formatter.Print(map[string]interface{}{
			"artifactId":    result.ArtifactID,
			"score":         result.Score,
			"assessor":      result.Assessor,
			"timestamp":     result.Timestamp.Format("2006-01-02T15:04:05Z"),
			"reason":        qualityReason,
			"previousScore": result.PreviousScore,
		})
	}

	// Text output
	fmt.Printf("Quality score updated for %s\n\n", result.ArtifactID)
	fmt.Printf("  Score:    %.4f\n", result.Score)
	fmt.Printf("  Assessor: %s\n", result.Assessor)
	fmt.Printf("  Time:     %s\n", result.Timestamp.Format("2006-01-02 15:04:05 UTC"))
	if qualityReason != "" {
		fmt.Printf("  Reason:   %s\n", qualityReason)
	}

	if result.PreviousScore != nil {
		fmt.Printf("\nPrevious score: %.4f\n", *result.PreviousScore)
	}

	return nil
}

func runQualityShow(cmd *cobra.Command, args []string) error {
	ctx := cmd.Context()
	formatter := NewOutputFormatter(GetOutputFormat())
	artifactID := args[0]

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

	// Get quality score
	score, err := client.GetQualityScore(ctx, artifactID)
	if err != nil {
		if errors.Is(err, research.ErrQualityNotAssessed) {
			// Text output for unassessed
			if GetOutputFormat() == "json" {
				return formatter.Print(map[string]interface{}{
					"artifactId": artifactID,
					"status":     "not_assessed",
				})
			}
			fmt.Printf("Quality Score: %s\n\n", artifactID)
			fmt.Println("  Status: Not assessed")
			fmt.Printf("\n  Run 'dfr quality set %s <score>' to assign a quality score.\n", artifactID)
			return nil
		}
		return fmt.Errorf("failed to get quality score: %w", err)
	}

	// Output result
	if GetOutputFormat() == "json" {
		return formatter.Print(map[string]interface{}{
			"artifactId":     artifactID,
			"score":          score.Value,
			"assessor":       score.Assessor,
			"timestamp":      score.Timestamp.Format("2006-01-02T15:04:05Z"),
			"interpretation": research.GetInterpretation(score.Value),
		})
	}

	// Text output
	fmt.Printf("Quality Score: %s\n\n", artifactID)
	fmt.Printf("  Score:    %.4f\n", score.Value)
	fmt.Printf("  Assessor: %s\n", score.Assessor)
	fmt.Printf("  Time:     %s\n", score.Timestamp.Format("2006-01-02 15:04:05 UTC"))
	fmt.Println("\n  Interpretation:")
	fmt.Printf("    %.2f indicates %s\n", score.Value, getInterpretationShort(score.Value))
	fmt.Println("    (0.0 = verified false, 1.0 = apodictically certain)")

	return nil
}

func runQualityHistory(cmd *cobra.Command, args []string) error {
	ctx := cmd.Context()
	formatter := NewOutputFormatter(GetOutputFormat())
	artifactID := args[0]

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

	// Get quality history
	history, err := client.GetQualityHistory(ctx, artifactID)
	if err != nil {
		return fmt.Errorf("failed to get quality history: %w", err)
	}

	// Apply limit if specified
	entries := history.Entries
	if historyLimit > 0 && len(entries) > historyLimit {
		entries = entries[len(entries)-historyLimit:]
	}

	// Check if no history
	if len(history.Entries) == 0 {
		if GetOutputFormat() == "json" {
			return formatter.Print(map[string]interface{}{
				"artifactId":   artifactID,
				"currentScore": nil,
				"history":      []interface{}{},
			})
		}
		fmt.Printf("Quality Score History: %s\n\n", artifactID)
		fmt.Println("  No quality score history found.")
		fmt.Printf("\n  Run 'dfr quality set %s <score>' to assign a quality score.\n", artifactID)
		return nil
	}

	// Output result
	if GetOutputFormat() == "json" {
		jsonHistory := make([]map[string]interface{}, len(entries))
		for i, entry := range entries {
			jsonHistory[i] = map[string]interface{}{
				"previousScore": entry.PreviousScore,
				"newScore":      entry.NewScore,
				"reason":        entry.Reason,
				"assessor":      entry.Assessor,
				"timestamp":     entry.Timestamp.Format("2006-01-02T15:04:05Z"),
			}
		}

		output := map[string]interface{}{
			"artifactId": artifactID,
			"history":    jsonHistory,
		}
		if history.CurrentScore != nil {
			output["currentScore"] = history.CurrentScore.Value
		}
		return formatter.Print(output)
	}

	// Text output
	fmt.Printf("Quality Score History: %s\n\n", artifactID)

	if history.CurrentScore != nil {
		fmt.Printf("Current Score: %.4f\n\n", history.CurrentScore.Value)
	}

	fmt.Printf("History (%d entries):\n\n", len(entries))

	for i, entry := range entries {
		fmt.Printf("  [%d] %s\n", i+1, entry.Timestamp.Format("2006-01-02 15:04:05 UTC"))
		if entry.PreviousScore != nil {
			fmt.Printf("      Score: %.4f → %.4f\n", *entry.PreviousScore, entry.NewScore)
		} else {
			fmt.Printf("      Score: null → %.4f\n", entry.NewScore)
		}
		fmt.Printf("      By:    %s\n", entry.Assessor)
		if entry.Reason != "" {
			fmt.Printf("      Reason: %s\n", entry.Reason)
		}
		fmt.Println()
	}

	return nil
}

// getInterpretationShort returns a short interpretation of the score.
func getInterpretationShort(score float64) string {
	switch {
	case score >= 0.9:
		return "apodictically certain"
	case score >= 0.7:
		return "high confidence in accuracy"
	case score >= 0.5:
		return "moderate confidence"
	case score >= 0.3:
		return "low confidence"
	case score >= 0.1:
		return "very low confidence"
	default:
		return "verified false or misleading"
	}
}
