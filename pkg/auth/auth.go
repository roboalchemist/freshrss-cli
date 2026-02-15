package auth

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
)

// Config holds FreshRSS authentication configuration.
type Config struct {
	URL       string `json:"url"`
	Username  string `json:"username"`
	Password  string `json:"password"`
	AuthToken string `json:"auth_token,omitempty"`
}

// GetConfig returns the authentication config from env vars or config file.
// Priority: env vars (FRESHRSS_URL, FRESHRSS_USER, FRESHRSS_PASSWORD) > config file.
func GetConfig() (*Config, error) {
	url := os.Getenv("FRESHRSS_URL")
	user := os.Getenv("FRESHRSS_USER")
	pass := os.Getenv("FRESHRSS_PASSWORD")

	if url != "" && user != "" && pass != "" {
		return &Config{
			URL:      url,
			Username: user,
			Password: pass,
		}, nil
	}

	config, err := loadConfig()
	if err != nil {
		return nil, fmt.Errorf("no authentication configured.\nRun 'freshrss auth' to configure or set FRESHRSS_URL, FRESHRSS_USER, FRESHRSS_PASSWORD environment variables")
	}

	// Allow env vars to override individual fields
	if url != "" {
		config.URL = url
	}
	if user != "" {
		config.Username = user
	}
	if pass != "" {
		config.Password = pass
	}

	if config.URL == "" || config.Username == "" || config.Password == "" {
		return nil, fmt.Errorf("incomplete authentication config.\nRun 'freshrss auth' to configure")
	}

	return config, nil
}

// ConfigPath returns the path to the config file.
func ConfigPath() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, ".freshrss-auth.json"), nil
}

func loadConfig() (*Config, error) {
	path, err := ConfigPath()
	if err != nil {
		return nil, err
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var config Config
	return &config, json.Unmarshal(data, &config)
}

// SaveConfig writes the config to disk with mode 0600.
func SaveConfig(config *Config) error {
	path, err := ConfigPath()
	if err != nil {
		return err
	}
	data, err := json.MarshalIndent(config, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, data, 0600)
}

// UpdateToken updates only the auth token in the existing config file.
func UpdateToken(token string) error {
	config, err := loadConfig()
	if err != nil {
		return err
	}
	config.AuthToken = token
	return SaveConfig(config)
}
