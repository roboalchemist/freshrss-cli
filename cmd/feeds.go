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

var feedsCmd = &cobra.Command{
	Use:   "feeds",
	Short: "Manage feed subscriptions",
	Long: `Manage your FreshRSS feed subscriptions.

Examples:
  freshrss feeds list
  freshrss feeds add https://example.com/feed.xml
  freshrss feeds add https://example.com/feed.xml -c Technology
  freshrss feeds remove feed/123
  freshrss feeds list --json`,
	RunE: runFeedsList, // Default to list
}

// feeds list
var feedsListCmd = &cobra.Command{
	Use:   "list",
	Short: "List all feed subscriptions",
	RunE:  runFeedsList,
}

func runFeedsList(cmd *cobra.Command, args []string) error {
	opts := GetOutputOptions()
	client, err := newClient()
	if err != nil {
		return err
	}

	params := url.Values{"output": {"json"}}
	body, err := client.DoGET(cmdContext(), "/reader/api/0/subscription/list", params)
	if err != nil {
		return fmt.Errorf("list feeds: %w", err)
	}

	var result api.SubscriptionList
	if err := json.Unmarshal(body, &result); err != nil {
		return fmt.Errorf("parse response: %w", err)
	}

	td := output.TableData{
		Headers: []string{"ID", "TITLE", "CATEGORY", "URL"},
	}
	for _, sub := range result.Subscriptions {
		cat := ""
		if len(sub.Categories) > 0 {
			cat = sub.Categories[0].Label
		}
		td.Rows = append(td.Rows, []string{sub.ID, sub.Title, cat, sub.URL})
	}
	td.Footer = fmt.Sprintf("%d feeds", len(result.Subscriptions))

	return output.RenderTable(td, result, opts)
}

// feeds add
var (
	feedAddTitle    string
	feedAddCategory string
)

var feedsAddCmd = &cobra.Command{
	Use:   "add <url>",
	Short: "Subscribe to a feed",
	Long: `Subscribe to a new RSS/Atom feed.

Examples:
  freshrss feeds add https://example.com/feed.xml
  freshrss feeds add https://example.com/feed.xml -t "My Feed" -c Technology`,
	Args: cobra.ExactArgs(1),
	RunE: runFeedsAdd,
}

func runFeedsAdd(cmd *cobra.Command, args []string) error {
	opts := GetOutputOptions()
	client, err := newClient()
	if err != nil {
		return err
	}

	data := url.Values{
		"ac": {"subscribe"},
		"s":  {"feed/" + args[0]},
	}
	if feedAddTitle != "" {
		data.Set("t", feedAddTitle)
	}
	if feedAddCategory != "" {
		data.Set("a", "user/-/label/"+feedAddCategory)
	}

	_, err = client.DoPOST(cmdContext(), "/reader/api/0/subscription/edit", data)
	if err != nil {
		return fmt.Errorf("add feed: %w", err)
	}

	output.Success(fmt.Sprintf("Subscribed to %s", args[0]), opts)
	return nil
}

// feeds remove
var feedsRemoveCmd = &cobra.Command{
	Use:   "remove <feed-id>",
	Short: "Unsubscribe from a feed",
	Long: `Unsubscribe from a feed.

The feed-id can be found with 'freshrss feeds list'.

Examples:
  freshrss feeds remove feed/123`,
	Args: cobra.ExactArgs(1),
	RunE: runFeedsRemove,
}

func runFeedsRemove(cmd *cobra.Command, args []string) error {
	opts := GetOutputOptions()
	client, err := newClient()
	if err != nil {
		return err
	}

	feedID := args[0]
	if !strings.HasPrefix(feedID, "feed/") {
		feedID = "feed/" + feedID
	}

	data := url.Values{
		"ac": {"unsubscribe"},
		"s":  {feedID},
	}

	_, err = client.DoPOST(cmdContext(), "/reader/api/0/subscription/edit", data)
	if err != nil {
		return fmt.Errorf("remove feed: %w", err)
	}

	output.Success(fmt.Sprintf("Unsubscribed from %s", feedID), opts)
	return nil
}

// feeds update
var (
	feedUpdateTitle    string
	feedUpdateCategory string
)

var feedsUpdateCmd = &cobra.Command{
	Use:   "update <feed-id>",
	Short: "Edit feed metadata",
	Long: `Edit a feed's title or category.

Examples:
  freshrss feeds update feed/123 -t "New Title"
  freshrss feeds update feed/123 -c "New Category"`,
	Args: cobra.ExactArgs(1),
	RunE: runFeedsUpdate,
}

func runFeedsUpdate(cmd *cobra.Command, args []string) error {
	opts := GetOutputOptions()
	client, err := newClient()
	if err != nil {
		return err
	}

	feedID := args[0]
	if !strings.HasPrefix(feedID, "feed/") {
		feedID = "feed/" + feedID
	}

	data := url.Values{
		"ac": {"edit"},
		"s":  {feedID},
	}
	if feedUpdateTitle != "" {
		data.Set("t", feedUpdateTitle)
	}
	if feedUpdateCategory != "" {
		data.Set("a", "user/-/label/"+feedUpdateCategory)
	}

	_, err = client.DoPOST(cmdContext(), "/reader/api/0/subscription/edit", data)
	if err != nil {
		return fmt.Errorf("update feed: %w", err)
	}

	output.Success(fmt.Sprintf("Updated %s", feedID), opts)
	return nil
}

func init() {
	// feeds add flags
	f := feedsAddCmd.Flags()
	f.StringVarP(&feedAddTitle, "title", "t", "", "Custom title for the feed")
	f.StringVarP(&feedAddCategory, "category", "c", "", "Assign to category")

	// feeds update flags
	f = feedsUpdateCmd.Flags()
	f.StringVarP(&feedUpdateTitle, "title", "t", "", "New title")
	f.StringVarP(&feedUpdateCategory, "category", "c", "", "New category")

	feedsCmd.AddCommand(feedsListCmd)
	feedsCmd.AddCommand(feedsAddCmd)
	feedsCmd.AddCommand(feedsRemoveCmd)
	feedsCmd.AddCommand(feedsUpdateCmd)
	rootCmd.AddCommand(feedsCmd)
}
