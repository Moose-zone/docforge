package cli

import (
	"fmt"
	"log/slog"
	"os"

	"github.com/docforge/research/src/models"
	"github.com/docforge/research/src/services"
	"github.com/spf13/cobra"
)

var (
	styleParentID string
)

var styleCmd = &cobra.Command{
	Use:   "style",
	Short: "Manage style configurations",
	Long: `Manage style configurations for document validation.

Style configurations define the rules and settings used to validate documents.
You can create custom configurations, extend existing ones, or use the default.

Subcommands:
  init    - Initialize the default style configuration
  show    - Display a style configuration
  list    - List all style configurations
  export  - Export a configuration to YAML
  import  - Import a configuration from YAML
  create  - Create a new style configuration
  enable  - Enable a rule in a configuration
  disable - Disable a rule in a configuration`,
}

var styleInitCmd = &cobra.Command{
	Use:   "init",
	Short: "Initialize the default style configuration",
	Long: `Initialize the default style configuration.

This creates the default style configuration file with all built-in rules.
The default configuration is used when no custom configuration is specified.

Example:
  docforge-research style init`,
	Args: cobra.NoArgs,
	RunE: runStyleInit,
}

var styleShowCmd = &cobra.Command{
	Use:   "show [config-id]",
	Short: "Display a style configuration",
	Long: `Display the details of a style configuration.

If no config-id is provided, displays the default configuration.

Examples:
  docforge-research style show
  docforge-research style show style-abc12345`,
	Args: cobra.MaximumNArgs(1),
	RunE: runStyleShow,
}

var styleListCmd = &cobra.Command{
	Use:   "list",
	Short: "List all style configurations",
	Long: `List all available style configurations.

Example:
  docforge-research style list`,
	Args: cobra.NoArgs,
	RunE: runStyleList,
}

var styleExportCmd = &cobra.Command{
	Use:   "export [config-id] [output-file]",
	Short: "Export a style configuration to YAML",
	Long: `Export a style configuration to a YAML file.

If no config-id is provided, exports the default configuration.
If no output file is provided, prints to stdout.

Examples:
  docforge-research style export
  docforge-research style export style-abc12345
  docforge-research style export style-abc12345 my-style.yaml`,
	Args: cobra.MaximumNArgs(2),
	RunE: runStyleExport,
}

var styleImportCmd = &cobra.Command{
	Use:   "import <yaml-file>",
	Short: "Import a style configuration from YAML",
	Long: `Import a style configuration from a YAML file.

The imported configuration will be assigned a new ID if one is not provided
in the YAML file.

Example:
  docforge-research style import my-style.yaml`,
	Args: cobra.ExactArgs(1),
	RunE: runStyleImport,
}

var styleCreateCmd = &cobra.Command{
	Use:   "create <name>",
	Short: "Create a new style configuration",
	Long: `Create a new style configuration.

Creates a new configuration with the specified name. By default, it starts
with the default rules. Use --extend to base it on an existing configuration.

Examples:
  docforge-research style create my-project-style
  docforge-research style create strict-style --extend style-abc12345`,
	Args: cobra.ExactArgs(1),
	RunE: runStyleCreate,
}

var styleEnableCmd = &cobra.Command{
	Use:   "enable <config-id> <rule-id>",
	Short: "Enable a rule in a configuration",
	Long: `Enable a specific rule in a style configuration.

Example:
  docforge-research style enable style-abc12345 heading-hierarchy`,
	Args: cobra.ExactArgs(2),
	RunE: runStyleEnable,
}

var styleDisableCmd = &cobra.Command{
	Use:   "disable <config-id> <rule-id>",
	Short: "Disable a rule in a configuration",
	Long: `Disable a specific rule in a style configuration.

Example:
  docforge-research style disable style-abc12345 passive-voice`,
	Args: cobra.ExactArgs(2),
	RunE: runStyleDisable,
}

func init() {
	rootCmd.AddCommand(styleCmd)

	styleCmd.AddCommand(styleInitCmd)
	styleCmd.AddCommand(styleShowCmd)
	styleCmd.AddCommand(styleListCmd)
	styleCmd.AddCommand(styleExportCmd)
	styleCmd.AddCommand(styleImportCmd)
	styleCmd.AddCommand(styleCreateCmd)
	styleCmd.AddCommand(styleEnableCmd)
	styleCmd.AddCommand(styleDisableCmd)

	styleCreateCmd.Flags().StringVarP(&styleParentID, "extend", "e", "", "Parent configuration ID to extend")
}

func getStyleService() *services.StyleConfigService {
	var logger *slog.Logger
	if IsVerbose() {
		logger = slog.New(slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{Level: slog.LevelDebug}))
	} else {
		logger = slog.New(slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{Level: slog.LevelWarn}))
	}
	return services.NewStyleConfigService(GetBaseDir(), logger)
}

func runStyleInit(cmd *cobra.Command, args []string) error {
	ctx := cmd.Context()
	svc := getStyleService()

	if err := svc.Initialize(ctx); err != nil {
		return fmt.Errorf("failed to initialize directories: %w", err)
	}

	if err := svc.SaveDefaultConfig(ctx); err != nil {
		return fmt.Errorf("failed to save default config: %w", err)
	}

	if GetOutputFormat() == "json" {
		return NewOutputFormatter("json").Print(map[string]string{
			"status":  "success",
			"message": "Default style configuration initialized",
		})
	}

	fmt.Println("✓ Default style configuration initialized")
	return nil
}

func runStyleShow(cmd *cobra.Command, args []string) error {
	ctx := cmd.Context()
	svc := getStyleService()

	configID := ""
	if len(args) > 0 {
		configID = args[0]
	}

	config, err := svc.GetConfig(ctx, configID)
	if err != nil {
		return fmt.Errorf("failed to get config: %w", err)
	}

	if GetOutputFormat() == "json" {
		return NewOutputFormatter("json").Print(config)
	}

	return outputStyleConfigText(config)
}

func runStyleList(cmd *cobra.Command, args []string) error {
	ctx := cmd.Context()
	svc := getStyleService()

	configs, err := svc.ListConfigs(ctx)
	if err != nil {
		return fmt.Errorf("failed to list configs: %w", err)
	}

	if GetOutputFormat() == "json" {
		return NewOutputFormatter("json").Print(map[string]interface{}{
			"configurations": configs,
		})
	}

	if len(configs) == 0 {
		fmt.Println("No style configurations found.")
		fmt.Println("Run 'docforge-research style init' to create the default configuration.")
		return nil
	}

	fmt.Println("Style configurations:")
	for _, id := range configs {
		fmt.Printf("  - %s\n", id)
	}

	return nil
}

func runStyleExport(cmd *cobra.Command, args []string) error {
	ctx := cmd.Context()
	svc := getStyleService()

	configID := ""
	if len(args) > 0 {
		configID = args[0]
	}

	data, err := svc.ExportConfig(ctx, configID)
	if err != nil {
		return fmt.Errorf("failed to export config: %w", err)
	}

	// Write to file or stdout
	if len(args) > 1 {
		outputFile := args[1]
		if err := os.WriteFile(outputFile, data, 0644); err != nil {
			return fmt.Errorf("failed to write file: %w", err)
		}
		fmt.Printf("✓ Configuration exported to %s\n", outputFile)
		return nil
	}

	// Print to stdout
	fmt.Print(string(data))
	return nil
}

func runStyleImport(cmd *cobra.Command, args []string) error {
	ctx := cmd.Context()
	svc := getStyleService()

	inputFile := args[0]
	data, err := os.ReadFile(inputFile)
	if err != nil {
		return fmt.Errorf("failed to read file: %w", err)
	}

	config, err := svc.ImportConfig(ctx, data)
	if err != nil {
		return fmt.Errorf("failed to import config: %w", err)
	}

	if GetOutputFormat() == "json" {
		return NewOutputFormatter("json").Print(map[string]interface{}{
			"status": "success",
			"config": config,
		})
	}

	fmt.Printf("✓ Configuration imported: %s (%s)\n", config.Name, config.ID)
	return nil
}

func runStyleCreate(cmd *cobra.Command, args []string) error {
	ctx := cmd.Context()
	svc := getStyleService()

	name := args[0]

	var config *models.StyleConfiguration
	var err error

	if styleParentID != "" {
		config, err = svc.ExtendConfig(ctx, styleParentID, name)
	} else {
		config, err = svc.CreateConfig(ctx, name)
	}

	if err != nil {
		return fmt.Errorf("failed to create config: %w", err)
	}

	if GetOutputFormat() == "json" {
		return NewOutputFormatter("json").Print(map[string]interface{}{
			"status": "success",
			"config": config,
		})
	}

	fmt.Printf("✓ Style configuration created: %s (%s)\n", config.Name, config.ID)
	if styleParentID != "" {
		fmt.Printf("  Extended from: %s\n", styleParentID)
	}
	fmt.Printf("  Rules: %d\n", len(config.Rules))

	return nil
}

func runStyleEnable(cmd *cobra.Command, args []string) error {
	ctx := cmd.Context()
	svc := getStyleService()

	configID := args[0]
	ruleID := args[1]

	if err := svc.EnableRule(ctx, configID, ruleID); err != nil {
		return fmt.Errorf("failed to enable rule: %w", err)
	}

	if GetOutputFormat() == "json" {
		return NewOutputFormatter("json").Print(map[string]string{
			"status":   "success",
			"configId": configID,
			"ruleId":   ruleID,
			"enabled":  "true",
		})
	}

	fmt.Printf("✓ Rule '%s' enabled in configuration '%s'\n", ruleID, configID)
	return nil
}

func runStyleDisable(cmd *cobra.Command, args []string) error {
	ctx := cmd.Context()
	svc := getStyleService()

	configID := args[0]
	ruleID := args[1]

	if err := svc.DisableRule(ctx, configID, ruleID); err != nil {
		return fmt.Errorf("failed to disable rule: %w", err)
	}

	if GetOutputFormat() == "json" {
		return NewOutputFormatter("json").Print(map[string]string{
			"status":   "success",
			"configId": configID,
			"ruleId":   ruleID,
			"enabled":  "false",
		})
	}

	fmt.Printf("✓ Rule '%s' disabled in configuration '%s'\n", ruleID, configID)
	return nil
}

func outputStyleConfigText(config *models.StyleConfiguration) error {
	fmt.Printf("Style Configuration: %s\n", config.Name)
	fmt.Printf("  ID:       %s\n", config.ID)
	fmt.Printf("  Version:  %s\n", config.Version)
	if config.Extends != "" {
		fmt.Printf("  Extends:  %s\n", config.Extends)
	}
	fmt.Printf("  Created:  %s\n", config.CreatedAt.Format("2006-01-02 15:04:05"))
	fmt.Printf("  Modified: %s\n", config.ModifiedAt.Format("2006-01-02 15:04:05"))
	fmt.Printf("\nRules (%d):\n", len(config.Rules))

	enabledCount := 0
	for _, rule := range config.Rules {
		status := "disabled"
		if rule.Enabled {
			status = "enabled"
			enabledCount++
		}
		fmt.Printf("  - %s [%s] %s\n", rule.ID, rule.Severity, status)
		if rule.Description != "" {
			fmt.Printf("      %s\n", rule.Description)
		}
	}

	fmt.Printf("\nEnabled: %d/%d rules\n", enabledCount, len(config.Rules))
	return nil
}
