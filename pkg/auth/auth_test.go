package auth

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

func TestGetConfig_EnvVars(t *testing.T) {
	t.Setenv("FRESHRSS_URL", "https://rss.example.com")
	t.Setenv("FRESHRSS_USER", "admin")
	t.Setenv("FRESHRSS_PASSWORD", "secret123")

	config, err := GetConfig()
	if err != nil {
		t.Fatal(err)
	}

	if config.URL != "https://rss.example.com" {
		t.Errorf("URL = %q, want %q", config.URL, "https://rss.example.com")
	}
	if config.Username != "admin" {
		t.Errorf("Username = %q, want %q", config.Username, "admin")
	}
	if config.Password != "secret123" {
		t.Errorf("Password = %q, want %q", config.Password, "secret123")
	}
}

func TestGetConfig_ConfigFile(t *testing.T) {
	tmpDir := t.TempDir()
	t.Setenv("HOME", tmpDir)

	// Clear any env vars
	t.Setenv("FRESHRSS_URL", "")
	t.Setenv("FRESHRSS_USER", "")
	t.Setenv("FRESHRSS_PASSWORD", "")

	// Write config file
	config := Config{
		URL:       "https://freshrss.local",
		Username:  "testuser",
		Password:  "testpass",
		AuthToken: "cached-token-123",
	}
	data, _ := json.Marshal(config)
	configPath := filepath.Join(tmpDir, ".freshrss-auth.json")
	if err := os.WriteFile(configPath, data, 0600); err != nil {
		t.Fatal(err)
	}

	got, err := GetConfig()
	if err != nil {
		t.Fatal(err)
	}

	if got.URL != "https://freshrss.local" {
		t.Errorf("URL = %q, want %q", got.URL, "https://freshrss.local")
	}
	if got.Username != "testuser" {
		t.Errorf("Username = %q, want %q", got.Username, "testuser")
	}
	if got.AuthToken != "cached-token-123" {
		t.Errorf("AuthToken = %q, want %q", got.AuthToken, "cached-token-123")
	}
}

func TestGetConfig_PartialEnvOverride(t *testing.T) {
	tmpDir := t.TempDir()
	t.Setenv("HOME", tmpDir)

	// Set only URL in env, rest from config file
	t.Setenv("FRESHRSS_URL", "https://override.example.com")
	t.Setenv("FRESHRSS_USER", "")
	t.Setenv("FRESHRSS_PASSWORD", "")

	config := Config{
		URL:      "https://original.local",
		Username: "fileuser",
		Password: "filepass",
	}
	data, _ := json.Marshal(config)
	configPath := filepath.Join(tmpDir, ".freshrss-auth.json")
	os.WriteFile(configPath, data, 0600)

	got, err := GetConfig()
	if err != nil {
		t.Fatal(err)
	}

	// URL should be overridden by env
	if got.URL != "https://override.example.com" {
		t.Errorf("URL = %q, want env override %q", got.URL, "https://override.example.com")
	}
	// Username/password should come from file
	if got.Username != "fileuser" {
		t.Errorf("Username = %q, want %q", got.Username, "fileuser")
	}
	if got.Password != "filepass" {
		t.Errorf("Password = %q, want %q", got.Password, "filepass")
	}
}

func TestGetConfig_NoAuth(t *testing.T) {
	tmpDir := t.TempDir()
	t.Setenv("HOME", tmpDir)
	t.Setenv("FRESHRSS_URL", "")
	t.Setenv("FRESHRSS_USER", "")
	t.Setenv("FRESHRSS_PASSWORD", "")

	_, err := GetConfig()
	if err == nil {
		t.Fatal("expected error when no auth configured")
	}
	if got := err.Error(); !contains(got, "no authentication configured") {
		t.Errorf("error = %q, want 'no authentication configured'", got)
	}
}

func TestGetConfig_IncompleteConfig(t *testing.T) {
	tmpDir := t.TempDir()
	t.Setenv("HOME", tmpDir)
	t.Setenv("FRESHRSS_URL", "")
	t.Setenv("FRESHRSS_USER", "")
	t.Setenv("FRESHRSS_PASSWORD", "")

	// Write config with missing password
	config := Config{
		URL:      "https://example.com",
		Username: "admin",
		Password: "", // missing
	}
	data, _ := json.Marshal(config)
	configPath := filepath.Join(tmpDir, ".freshrss-auth.json")
	os.WriteFile(configPath, data, 0600)

	_, err := GetConfig()
	if err == nil {
		t.Fatal("expected error for incomplete config")
	}
	if got := err.Error(); !contains(got, "incomplete authentication config") {
		t.Errorf("error = %q, want 'incomplete authentication config'", got)
	}
}

func TestSaveConfig(t *testing.T) {
	tmpDir := t.TempDir()
	t.Setenv("HOME", tmpDir)

	config := &Config{
		URL:      "https://save.example.com",
		Username: "saveuser",
		Password: "savepass",
	}

	if err := SaveConfig(config); err != nil {
		t.Fatal(err)
	}

	// Verify file exists and has correct permissions
	configPath := filepath.Join(tmpDir, ".freshrss-auth.json")
	info, err := os.Stat(configPath)
	if err != nil {
		t.Fatalf("config file not created: %v", err)
	}
	if perm := info.Mode().Perm(); perm != 0600 {
		t.Errorf("permissions = %o, want 0600", perm)
	}

	// Verify content
	data, _ := os.ReadFile(configPath)
	var loaded Config
	json.Unmarshal(data, &loaded)

	if loaded.URL != "https://save.example.com" {
		t.Errorf("saved URL = %q, want %q", loaded.URL, "https://save.example.com")
	}
	if loaded.Username != "saveuser" {
		t.Errorf("saved Username = %q, want %q", loaded.Username, "saveuser")
	}
}

func TestUpdateToken(t *testing.T) {
	tmpDir := t.TempDir()
	t.Setenv("HOME", tmpDir)

	// Create initial config
	initial := &Config{
		URL:      "https://update.example.com",
		Username: "user",
		Password: "pass",
	}
	if err := SaveConfig(initial); err != nil {
		t.Fatal(err)
	}

	// Update token
	if err := UpdateToken("new-token-abc"); err != nil {
		t.Fatal(err)
	}

	// Read back and verify
	configPath := filepath.Join(tmpDir, ".freshrss-auth.json")
	data, _ := os.ReadFile(configPath)
	var loaded Config
	json.Unmarshal(data, &loaded)

	if loaded.AuthToken != "new-token-abc" {
		t.Errorf("token = %q, want %q", loaded.AuthToken, "new-token-abc")
	}
	// Other fields should be preserved
	if loaded.URL != "https://update.example.com" {
		t.Errorf("URL = %q, want %q", loaded.URL, "https://update.example.com")
	}
	if loaded.Username != "user" {
		t.Errorf("Username = %q, want %q", loaded.Username, "user")
	}
}

func TestUpdateToken_NoConfigFile(t *testing.T) {
	tmpDir := t.TempDir()
	t.Setenv("HOME", tmpDir)

	err := UpdateToken("token")
	if err == nil {
		t.Fatal("expected error when config file doesn't exist")
	}
}

func TestConfigPath(t *testing.T) {
	path, err := ConfigPath()
	if err != nil {
		t.Fatal(err)
	}
	if filepath.Base(path) != ".freshrss-auth.json" {
		t.Errorf("config file = %q, want .freshrss-auth.json", filepath.Base(path))
	}
}

func TestGetConfig_UserPasswordEnvOverride(t *testing.T) {
	tmpDir := t.TempDir()
	t.Setenv("HOME", tmpDir)

	// Set user and password in env, URL from config file
	t.Setenv("FRESHRSS_URL", "")
	t.Setenv("FRESHRSS_USER", "envuser")
	t.Setenv("FRESHRSS_PASSWORD", "envpass")

	config := Config{
		URL:      "https://file.example.com",
		Username: "fileuser",
		Password: "filepass",
	}
	data, _ := json.Marshal(config)
	configPath := filepath.Join(tmpDir, ".freshrss-auth.json")
	os.WriteFile(configPath, data, 0600)

	got, err := GetConfig()
	if err != nil {
		t.Fatal(err)
	}

	// URL should come from file
	if got.URL != "https://file.example.com" {
		t.Errorf("URL = %q, want %q", got.URL, "https://file.example.com")
	}
	// Username should be overridden by env
	if got.Username != "envuser" {
		t.Errorf("Username = %q, want env override %q", got.Username, "envuser")
	}
	// Password should be overridden by env
	if got.Password != "envpass" {
		t.Errorf("Password = %q, want env override %q", got.Password, "envpass")
	}
}

func contains(s, substr string) bool {
	return len(s) >= len(substr) && (s == substr || len(s) > 0 && containsHelper(s, substr))
}

func containsHelper(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}
