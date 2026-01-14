package cli

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"strings"
	"text/tabwriter"
)

// OutputFormatter handles formatting output for the CLI.
type OutputFormatter struct {
	format string
	writer io.Writer
}

// NewOutputFormatter creates a new output formatter.
func NewOutputFormatter(format string) *OutputFormatter {
	return &OutputFormatter{
		format: format,
		writer: os.Stdout,
	}
}

// SetWriter sets the output writer.
func (f *OutputFormatter) SetWriter(w io.Writer) {
	f.writer = w
}

// Print outputs data in the configured format.
func (f *OutputFormatter) Print(data any) error {
	switch f.format {
	case "json":
		return f.printJSON(data)
	default:
		return f.printText(data)
	}
}

// printJSON outputs data as JSON.
func (f *OutputFormatter) printJSON(data any) error {
	encoder := json.NewEncoder(f.writer)
	encoder.SetIndent("", "  ")
	return encoder.Encode(data)
}

// printText outputs data as human-readable text.
func (f *OutputFormatter) printText(data any) error {
	switch v := data.(type) {
	case string:
		_, err := fmt.Fprintln(f.writer, v)
		return err
	case fmt.Stringer:
		_, err := fmt.Fprintln(f.writer, v.String())
		return err
	case []string:
		for _, s := range v {
			if _, err := fmt.Fprintln(f.writer, s); err != nil {
				return err
			}
		}
		return nil
	default:
		// Fall back to JSON for complex types
		return f.printJSON(data)
	}
}

// PrintTable outputs tabular data.
func (f *OutputFormatter) PrintTable(headers []string, rows [][]string) error {
	if f.format == "json" {
		// Convert to JSON-friendly format
		result := make([]map[string]string, len(rows))
		for i, row := range rows {
			result[i] = make(map[string]string)
			for j, header := range headers {
				if j < len(row) {
					result[i][header] = row[j]
				}
			}
		}
		return f.printJSON(result)
	}

	w := tabwriter.NewWriter(f.writer, 0, 0, 2, ' ', 0)

	// Print headers
	fmt.Fprintln(w, strings.Join(headers, "\t"))
	fmt.Fprintln(w, strings.Repeat("-", len(strings.Join(headers, "  "))))

	// Print rows
	for _, row := range rows {
		fmt.Fprintln(w, strings.Join(row, "\t"))
	}

	return w.Flush()
}

// PrintSuccess outputs a success message.
func (f *OutputFormatter) PrintSuccess(message string) error {
	if f.format == "json" {
		return f.printJSON(map[string]string{
			"status":  "success",
			"message": message,
		})
	}
	_, err := fmt.Fprintf(f.writer, "✓ %s\n", message)
	return err
}

// PrintError outputs an error message.
func (f *OutputFormatter) PrintError(err error) error {
	if f.format == "json" {
		return f.printJSON(map[string]string{
			"status": "error",
			"error":  err.Error(),
		})
	}
	_, printErr := fmt.Fprintf(f.writer, "✗ Error: %s\n", err.Error())
	return printErr
}

// PrintWarning outputs a warning message.
func (f *OutputFormatter) PrintWarning(message string) error {
	if f.format == "json" {
		return f.printJSON(map[string]string{
			"status":  "warning",
			"message": message,
		})
	}
	_, err := fmt.Fprintf(f.writer, "⚠ Warning: %s\n", message)
	return err
}

// PrintInfo outputs an informational message.
func (f *OutputFormatter) PrintInfo(message string) error {
	if f.format == "json" {
		return f.printJSON(map[string]string{
			"status":  "info",
			"message": message,
		})
	}
	_, err := fmt.Fprintf(f.writer, "ℹ %s\n", message)
	return err
}
