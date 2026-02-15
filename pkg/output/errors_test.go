package output

import (
	"encoding/json"
	"errors"
	"strings"
	"testing"
)

func TestToStructuredError(t *testing.T) {
	tests := []struct {
		name       string
		err        error
		wantCode   string
		wantRecov  bool
		wantSuggest bool
	}{
		{
			name:       "auth required",
			err:        errors.New("no authentication configured"),
			wantCode:   "AUTH_REQUIRED",
			wantRecov:  true,
			wantSuggest: true,
		},
		{
			name:       "auth failed",
			err:        errors.New("authentication failed"),
			wantCode:   "AUTH_INVALID",
			wantRecov:  true,
			wantSuggest: true,
		},
		{
			name:       "status 401",
			err:        errors.New("got status 401: unauthorized"),
			wantCode:   "AUTH_INVALID",
			wantRecov:  true,
			wantSuggest: true,
		},
		{
			name:       "rate limited",
			err:        errors.New("server returned status 429"),
			wantCode:   "RATE_LIMITED",
			wantRecov:  true,
			wantSuggest: true,
		},
		{
			name:       "network error",
			err:        errors.New("request failed: connection refused"),
			wantCode:   "NETWORK_ERROR",
			wantRecov:  true,
			wantSuggest: true,
		},
		{
			name:       "unknown error",
			err:        errors.New("something unexpected happened"),
			wantCode:   "UNKNOWN",
			wantRecov:  false,
			wantSuggest: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := toStructuredError(tt.err)
			if result.Code != tt.wantCode {
				t.Errorf("code = %q, want %q", result.Code, tt.wantCode)
			}
			if result.Recoverable != tt.wantRecov {
				t.Errorf("recoverable = %v, want %v", result.Recoverable, tt.wantRecov)
			}
			if tt.wantSuggest && result.Suggestion == "" {
				t.Error("expected non-empty suggestion")
			}
			if !tt.wantSuggest && result.Suggestion != "" {
				t.Errorf("expected empty suggestion, got %q", result.Suggestion)
			}
		})
	}
}

func TestRenderError_JSON(t *testing.T) {
	opts := Options{Mode: ModeJSON}
	out := captureStderr(t, func() {
		RenderError(errors.New("no authentication configured"), opts)
	})

	var parsed CLIError
	if err := json.Unmarshal([]byte(out), &parsed); err != nil {
		t.Fatalf("not valid JSON: %v\noutput: %q", err, out)
	}
	if parsed.Code != "AUTH_REQUIRED" {
		t.Errorf("code = %q, want AUTH_REQUIRED", parsed.Code)
	}
	if !parsed.Recoverable {
		t.Error("expected recoverable = true")
	}
}

func TestRenderError_Text(t *testing.T) {
	opts := Options{Mode: ModeTable}
	out := captureStderr(t, func() {
		RenderError(errors.New("something broke"), opts)
	})

	if !strings.Contains(out, "Error:") {
		t.Errorf("missing 'Error:' prefix: %q", out)
	}
	if !strings.Contains(out, "something broke") {
		t.Errorf("missing error message: %q", out)
	}
}

func TestRenderError_Plaintext(t *testing.T) {
	opts := Options{Mode: ModePlaintext}
	out := captureStderr(t, func() {
		RenderError(errors.New("network issue"), opts)
	})

	if !strings.Contains(out, "Error:") {
		t.Errorf("missing 'Error:' prefix: %q", out)
	}
	if !strings.Contains(out, "network issue") {
		t.Errorf("missing error message: %q", out)
	}
}
