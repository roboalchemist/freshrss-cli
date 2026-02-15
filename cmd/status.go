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

var statusCmd = &cobra.Command{
	Use:   "status",
	Short: "Show unread counts per feed",
	Long: `Display unread article counts for each feed.

Examples:
  freshrss status
  freshrss status --json`,
	RunE: runStatus,
}

func runStatus(cmd *cobra.Command, args []string) error {
	opts := GetOutputOptions()
	client, err := newClient()
	if err != nil {
		return err
	}

	params := url.Values{"output": {"json"}}
	body, err := client.DoGET(cmdContext(), "/reader/api/0/unread-count", params)
	if err != nil {
		return fmt.Errorf("get unread counts: %w", err)
	}

	var result api.UnreadCount
	if err := json.Unmarshal(body, &result); err != nil {
		return fmt.Errorf("parse response: %w", err)
	}

	td := output.TableData{
		Headers: []string{"FEED", "UNREAD"},
	}
	total := 0
	for _, feed := range result.UnreadCounts {
		// Skip aggregate entries (reading-list, etc)
		if strings.HasPrefix(feed.ID, "user/") && !strings.Contains(feed.ID, "feed/") {
			continue
		}
		td.Rows = append(td.Rows, []string{feed.ID, fmt.Sprintf("%d", feed.Count)})
		total += feed.Count
	}
	td.Footer = fmt.Sprintf("%d total unread", total)

	return output.RenderTable(td, result, opts)
}

func init() {
	rootCmd.AddCommand(statusCmd)
}
