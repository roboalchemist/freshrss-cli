package cmd

import (
	"encoding/json"
	"fmt"
	"net/url"
	"strings"

	"github.com/roboalchemist/freshrss-cli/pkg/api"
	"github.com/roboalchemist/freshrss-cli/pkg/output"
	"github.com/spf13/cobra"
)

var categoriesCmd = &cobra.Command{
	Use:   "categories",
	Short: "Manage categories",
	Long: `List feed categories/labels.

Examples:
  freshrss categories list
  freshrss categories list --json`,
	RunE: runCategoriesList,
}

var categoriesListCmd = &cobra.Command{
	Use:   "list",
	Short: "List all categories",
	RunE:  runCategoriesList,
}

func runCategoriesList(cmd *cobra.Command, args []string) error {
	opts := GetOutputOptions()
	client, err := newClient()
	if err != nil {
		return err
	}

	params := url.Values{"output": {"json"}}
	body, err := client.DoGET(cmdContext(), "/reader/api/0/tag/list", params)
	if err != nil {
		return fmt.Errorf("list categories: %w", err)
	}

	var result api.TagList
	if err := json.Unmarshal(body, &result); err != nil {
		return fmt.Errorf("parse response: %w", err)
	}

	// Filter to only label tags (categories)
	td := output.TableData{
		Headers: []string{"ID", "LABEL"},
	}
	count := 0
	for _, tag := range result.Tags {
		if strings.Contains(tag.ID, "/label/") {
			parts := strings.SplitN(tag.ID, "/label/", 2)
			label := ""
			if len(parts) > 1 {
				label = parts[1]
			}
			td.Rows = append(td.Rows, []string{tag.ID, label})
			count++
		}
	}
	td.Footer = fmt.Sprintf("%d categories", count)

	return output.RenderTable(td, result, opts)
}

func init() {
	categoriesCmd.AddCommand(categoriesListCmd)
	rootCmd.AddCommand(categoriesCmd)
}
