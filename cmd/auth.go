package cmd

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"github.com/roboalchemist/freshrss-cli/pkg/api"
	"github.com/roboalchemist/freshrss-cli/pkg/auth"
	"github.com/roboalchemist/freshrss-cli/pkg/output"
	"github.com/spf13/cobra"
)

var (
	authURL      string
	authUser     string
	authPassword string
)

var authCmd = &cobra.Command{
	Use:   "auth",
	Short: "Configure FreshRSS authentication",
	Long: `Configure authentication for your FreshRSS instance.

Credentials are stored in ~/.freshrss-auth.json with mode 0600.
You can also set environment variables instead:
  FRESHRSS_URL, FRESHRSS_USER, FRESHRSS_PASSWORD

The password should be your FreshRSS API password (set in FreshRSS
under Settings > Profile > API password).

Examples:
  freshrss auth                                    # Interactive setup
  freshrss auth --url https://rss.example.com      # Partial flags + prompts
  FRESHRSS_URL=... FRESHRSS_USER=... freshrss ...  # Use env vars`,
	RunE: runAuth,
}

func init() {
	f := authCmd.Flags()
	f.StringVar(&authURL, "url", "", "FreshRSS instance URL")
	f.StringVar(&authUser, "user", "", "Username")
	f.StringVar(&authPassword, "password", "", "API password")
	rootCmd.AddCommand(authCmd)
}

func runAuth(cmd *cobra.Command, args []string) error {
	opts := GetOutputOptions()

	// Show current auth status
	if config, err := auth.GetConfig(); err == nil {
		if os.Getenv("FRESHRSS_URL") != "" {
			fmt.Println("Currently authenticated via environment variables.")
		} else {
			configPath, _ := auth.ConfigPath()
			fmt.Printf("Currently authenticated via config file: %s\n", configPath)
		}
		fmt.Printf("  URL:  %s\n", config.URL)
		fmt.Printf("  User: %s\n", config.Username)
		fmt.Println()
	}

	reader := bufio.NewReader(os.Stdin)

	// Collect values from flags or prompts
	url := authURL
	if url == "" {
		fi, _ := os.Stdin.Stat()
		if fi.Mode()&os.ModeCharDevice == 0 {
			return fmt.Errorf("--url flag required in non-interactive mode")
		}
		fmt.Print("FreshRSS URL (e.g. https://rss.example.com): ")
		input, err := reader.ReadString('\n')
		if err != nil {
			return fmt.Errorf("read input: %w", err)
		}
		url = strings.TrimSpace(input)
	}
	if url == "" {
		return fmt.Errorf("URL cannot be empty")
	}
	url = strings.TrimRight(url, "/")

	user := authUser
	if user == "" {
		fmt.Print("Username: ")
		input, err := reader.ReadString('\n')
		if err != nil {
			return fmt.Errorf("read input: %w", err)
		}
		user = strings.TrimSpace(input)
	}
	if user == "" {
		return fmt.Errorf("username cannot be empty")
	}

	pass := authPassword
	if pass == "" {
		fmt.Print("API password: ")
		input, err := reader.ReadString('\n')
		if err != nil {
			return fmt.Errorf("read input: %w", err)
		}
		pass = strings.TrimSpace(input)
	}
	if pass == "" {
		return fmt.Errorf("password cannot be empty")
	}

	// Test connection
	fmt.Print("Testing connection... ")
	client := api.NewClient(url, user, pass, "")
	if flagDebug {
		client.SetDebug(DebugLog)
	}

	if err := client.Authenticate(); err != nil {
		fmt.Println("FAILED")
		return fmt.Errorf("authentication failed: %w", err)
	}
	fmt.Println("OK")

	// Save config
	config := &auth.Config{
		URL:       url,
		Username:  user,
		Password:  pass,
		AuthToken: "", // Will be cached on next API call
	}
	if err := auth.SaveConfig(config); err != nil {
		return fmt.Errorf("save config: %w", err)
	}

	configPath, _ := auth.ConfigPath()
	output.Success(fmt.Sprintf("Config saved to %s", configPath), opts)
	return nil
}
