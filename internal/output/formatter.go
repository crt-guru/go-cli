package output

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"
)

// ANSI color codes.
const (
	Reset   = "\033[0m"
	Red     = "\033[31m"
	Green   = "\033[32m"
	Yellow  = "\033[33m"
	Cyan    = "\033[36m"
	Bold    = "\033[1m"
	BoldRed = "\033[1;31m"
)

// PrintJSON outputs v as indented JSON to stdout.
func PrintJSON(v any) {
	enc := json.NewEncoder(os.Stdout)
	enc.SetIndent("", "  ")
	_ = enc.Encode(v)
}

// PrintTable outputs aligned columns to stdout.
func PrintTable(headers []string, rows [][]string) {
	if len(headers) == 0 {
		return
	}

	// Calculate column widths.
	widths := make([]int, len(headers))
	for i, h := range headers {
		widths[i] = len(h)
	}
	for _, row := range rows {
		for i, cell := range row {
			if i < len(widths) && len(cell) > widths[i] {
				widths[i] = len(cell)
			}
		}
	}

	// Print header.
	for i, h := range headers {
		fmt.Printf("%-*s", widths[i]+2, h)
	}
	fmt.Println()

	// Separator.
	for _, w := range widths {
		fmt.Print(strings.Repeat("─", w+2))
	}
	fmt.Println()

	// Rows.
	for _, row := range rows {
		for i, cell := range row {
			if i < len(widths) {
				fmt.Printf("%-*s", widths[i]+2, cell)
			}
		}
		fmt.Println()
	}
}

// ColorGrade returns the grade string with ANSI colors.
func ColorGrade(grade string) string {
	if grade == "" {
		return "—"
	}
	switch {
	case strings.HasPrefix(grade, "A"):
		return Green + grade + Reset
	case grade == "B":
		return Yellow + grade + Reset
	case grade == "C" || grade == "D":
		return Red + grade + Reset
	case grade == "F":
		return BoldRed + grade + Reset
	default:
		return grade
	}
}

// Errorf prints to stderr.
func Errorf(format string, args ...any) {
	fmt.Fprintf(os.Stderr, "Error: "+format+"\n", args...)
}

// Infof prints to stderr (non-data output).
func Infof(format string, args ...any) {
	fmt.Fprintf(os.Stderr, format+"\n", args...)
}
