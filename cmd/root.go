package cmd

import (
	"context"
	"fmt"
	"os"

	"github.com/roboalchemist/freshrss-cli/pkg/api"
	"github.com/roboalchemist/freshrss-cli/pkg/auth"
	"github.com/roboalchemist/freshrss-cli/pkg/output"
	"github.com/spf13/cobra"
)

var appVersion = "dev"

var (
	flagJSON      bool
	flagPlaintext bool
	flagNoColor   bool
	flagDebug     bool
	flagFields    string
	flagJQ        string
)

var rootCmd = &cobra.Command{
	Use:           "freshrss",
	Short:         "CLI for FreshRSS feed management",
	Long:          `CLI tool for managing FreshRSS feeds, articles, and categories via the Google Reader compatible API.`,
	Version:       appVersion,
	SilenceUsage:  true,
	SilenceErrors: true,
}

func init() {
	pf := rootCmd.PersistentFlags()
	pf.BoolVarP(&flagJSON, "json", "j", false, "JSON output")
	pf.BoolVarP(&flagPlaintext, "plaintext", "p", false, "Tab-separated output for piping")
	pf.BoolVar(&flagNoColor, "no-color", false, "Disable colored output")
	pf.BoolVar(&flagDebug, "debug", false, "Verbose logging to stderr")
	pf.StringVar(&flagFields, "fields", "", "Comma-separated fields for JSON output")
	pf.StringVar(&flagJQ, "jq", "", "JQ expression to filter JSON output")
}

// GetOutputOptions builds output.Options from global flags.
func GetOutputOptions() output.Options {
	opts := output.Options{
		NoColor: flagNoColor,
		Debug:   flagDebug,
		Fields:  flagFields,
		JQ:      flagJQ,
	}
	switch {
	case flagJSON:
		opts.Mode = output.ModeJSON
	case flagPlaintext:
		opts.Mode = output.ModePlaintext
	default:
		opts.Mode = output.ModeTable
	}
	return opts
}

// newClient creates an authenticated FreshRSS API client.
func newClient() (*api.Client, error) {
	config, err := auth.GetConfig()
	if err != nil {
		return nil, err
	}

	client := api.NewClient(config.URL, config.Username, config.Password, config.AuthToken)
	if flagDebug {
		client.SetDebug(DebugLog)
	}

	if err := client.EnsureAuth(); err != nil {
		return nil, fmt.Errorf("authentication failed: %w", err)
	}

	return client, nil
}

// cmdContext returns a background context for API calls.
func cmdContext() context.Context {
	return context.Background()
}

// Execute runs the root command and handles errors.
func Execute() error {
	err := rootCmd.Execute()
	if err != nil {
		opts := GetOutputOptions()
		output.RenderError(err, opts)
	}
	return err
}

// SetVersion updates version after init.
func SetVersion(v string) {
	appVersion = v
	rootCmd.Version = v
	api.Version = v
}

// GetRootCmd returns the root command for doc generation.
func GetRootCmd() *cobra.Command {
	return rootCmd
}

// DebugLog prints to stderr if --debug enabled.
func DebugLog(format string, args ...interface{}) {
	if flagDebug {
		fmt.Fprintf(os.Stderr, "[debug] "+format+"\n", args...)
	}
}
