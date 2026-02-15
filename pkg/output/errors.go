package output

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"
)

// CLIError is a structured error for JSON output.
type CLIError struct {
	Code        string `json:"code"`
	Message     string `json:"message"`
	Recoverable bool   `json:"recoverable"`
	Suggestion  string `json:"suggestion,omitempty"`
}

// RenderError outputs an error in the appropriate format.
func RenderError(err error, opts Options) {
	if opts.Mode == ModeJSON {
		cliErr := toStructuredError(err)
		_ = json.NewEncoder(os.Stderr).Encode(cliErr)
	} else {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
	}
}

func toStructuredError(err error) CLIError {
	msg := err.Error()

	switch {
	case strings.Contains(msg, "no authentication configured"):
		return CLIError{
			Code:        "AUTH_REQUIRED",
			Message:     msg,
			Recoverable: true,
			Suggestion:  "Run 'freshrss auth' or set FRESHRSS_URL, FRESHRSS_USER, FRESHRSS_PASSWORD",
		}
	case strings.Contains(msg, "authentication failed"), strings.Contains(msg, "status 401"):
		return CLIError{
			Code:        "AUTH_INVALID",
			Message:     "Invalid credentials",
			Recoverable: true,
			Suggestion:  "Check your username and API password, then run 'freshrss auth'",
		}
	case strings.Contains(msg, "status 429"):
		return CLIError{
			Code:        "RATE_LIMITED",
			Message:     msg,
			Recoverable: true,
			Suggestion:  "Wait and retry, or reduce request frequency",
		}
	case strings.Contains(msg, "request failed"):
		return CLIError{
			Code:        "NETWORK_ERROR",
			Message:     msg,
			Recoverable: true,
			Suggestion:  "Check network connectivity and FreshRSS URL",
		}
	default:
		return CLIError{
			Code:    "UNKNOWN",
			Message: msg,
		}
	}
}
