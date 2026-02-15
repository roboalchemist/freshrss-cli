package api

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync/atomic"
	"testing"
)

func TestNewClient(t *testing.T) {
	c := NewClient("https://rss.example.com/", "user", "pass", "token123")

	if c.baseURL != "https://rss.example.com" {
		t.Errorf("baseURL = %q, want trailing slash stripped", c.baseURL)
	}
	if c.apiBase != "https://rss.example.com/api/greader.php" {
		t.Errorf("apiBase = %q", c.apiBase)
	}
	if c.username != "user" {
		t.Errorf("username = %q", c.username)
	}
	if c.password != "pass" {
		t.Errorf("password = %q", c.password)
	}
	if c.authToken != "token123" {
		t.Errorf("authToken = %q", c.authToken)
	}
	if c.httpClient == nil {
		t.Error("httpClient is nil")
	}
}

func TestAuthenticate_Success(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/greader.php/accounts/ClientLogin" {
			t.Errorf("unexpected path: %s", r.URL.Path)
		}
		if r.Method != http.MethodPost {
			t.Errorf("expected POST, got %s", r.Method)
		}
		r.ParseForm()
		if r.Form.Get("Email") != "testuser" {
			t.Errorf("Email = %q", r.Form.Get("Email"))
		}
		fmt.Fprintf(w, "SID=sid123\nLSID=lsid123\nAuth=mytoken456\n")
	}))
	defer ts.Close()

	c := NewClient(ts.URL, "testuser", "testpass", "")
	if err := c.Authenticate(); err != nil {
		t.Fatal(err)
	}

	if c.authToken != "mytoken456" {
		t.Errorf("authToken = %q, want mytoken456", c.authToken)
	}
}

func TestAuthenticate_Failure(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusForbidden)
		fmt.Fprint(w, "Error=BadAuthentication")
	}))
	defer ts.Close()

	c := NewClient(ts.URL, "user", "wrong", "")
	err := c.Authenticate()
	if err == nil {
		t.Fatal("expected authentication error")
	}
	if !strings.Contains(err.Error(), "authentication failed") {
		t.Errorf("error = %q, want 'authentication failed'", err.Error())
	}
}

func TestAuthenticate_NoToken(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, "SID=sid123\nLSID=lsid123\n") // No Auth= line
	}))
	defer ts.Close()

	c := NewClient(ts.URL, "user", "pass", "")
	err := c.Authenticate()
	if err == nil {
		t.Fatal("expected error for missing token")
	}
	if !strings.Contains(err.Error(), "no Auth token") {
		t.Errorf("error = %q, want 'no Auth token'", err.Error())
	}
}

func TestGetCSRFToken(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/api/greader.php/reader/api/0/token" {
			fmt.Fprint(w, "csrf-token-abc")
			return
		}
		w.WriteHeader(404)
	}))
	defer ts.Close()

	c := NewClient(ts.URL, "user", "pass", "auth-token")
	token, err := c.GetCSRFToken(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if token != "csrf-token-abc" {
		t.Errorf("CSRF token = %q, want csrf-token-abc", token)
	}
}

func TestDoGET_Success(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Verify auth header
		auth := r.Header.Get("Authorization")
		if !strings.Contains(auth, "GoogleLogin auth=mytoken") {
			t.Errorf("auth header = %q", auth)
		}
		fmt.Fprint(w, `{"items":[]}`)
	}))
	defer ts.Close()

	c := NewClient(ts.URL, "user", "pass", "mytoken")
	body, err := c.DoGET(context.Background(), "/reader/api/0/stream/contents", nil)
	if err != nil {
		t.Fatal(err)
	}
	if string(body) != `{"items":[]}` {
		t.Errorf("body = %q", string(body))
	}
}

func TestDoGET_WithParams(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("n") != "10" {
			t.Errorf("param n = %q, want 10", r.URL.Query().Get("n"))
		}
		fmt.Fprint(w, "ok")
	}))
	defer ts.Close()

	c := NewClient(ts.URL, "user", "pass", "token")
	params := url.Values{"n": {"10"}}
	body, err := c.DoGET(context.Background(), "/test", params)
	if err != nil {
		t.Fatal(err)
	}
	if string(body) != "ok" {
		t.Errorf("body = %q", string(body))
	}
}

func TestDoGET_401Retry(t *testing.T) {
	var callCount atomic.Int32

	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Handle auth endpoint
		if strings.HasSuffix(r.URL.Path, "/accounts/ClientLogin") {
			fmt.Fprint(w, "Auth=newtoken789\n")
			return
		}

		count := callCount.Add(1)
		if count == 1 {
			// First call: 401
			w.WriteHeader(http.StatusUnauthorized)
			fmt.Fprint(w, "Unauthorized")
			return
		}
		// Second call: success with new token
		auth := r.Header.Get("Authorization")
		if !strings.Contains(auth, "newtoken789") {
			t.Errorf("retry auth header = %q, want newtoken789", auth)
		}
		fmt.Fprint(w, `{"ok": true}`)
	}))
	defer ts.Close()

	c := NewClient(ts.URL, "user", "pass", "oldtoken")
	body, err := c.DoGET(context.Background(), "/test", nil)
	if err != nil {
		t.Fatalf("expected success after retry, got: %v", err)
	}
	if !strings.Contains(string(body), "ok") {
		t.Errorf("body = %q", string(body))
	}
}

func TestDoGET_NetworkError(t *testing.T) {
	// Use a server that's already closed
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {}))
	ts.Close()

	c := NewClient(ts.URL, "user", "pass", "token")
	_, err := c.DoGET(context.Background(), "/test", nil)
	if err == nil {
		t.Fatal("expected network error")
	}
}

func TestDoPOST_Success(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		// CSRF token request
		case r.URL.Path == "/api/greader.php/reader/api/0/token":
			fmt.Fprint(w, "csrf123")
		// Actual POST
		case r.Method == http.MethodPost:
			r.ParseForm()
			if r.Form.Get("T") != "csrf123" {
				t.Errorf("CSRF token = %q, want csrf123", r.Form.Get("T"))
			}
			if r.Form.Get("action") != "do-thing" {
				t.Errorf("action = %q, want do-thing", r.Form.Get("action"))
			}
			// Verify auth header
			auth := r.Header.Get("Authorization")
			if !strings.Contains(auth, "GoogleLogin auth=mytoken") {
				t.Errorf("auth header = %q", auth)
			}
			fmt.Fprint(w, "OK")
		default:
			w.WriteHeader(404)
		}
	}))
	defer ts.Close()

	c := NewClient(ts.URL, "user", "pass", "mytoken")
	data := url.Values{"action": {"do-thing"}}
	body, err := c.DoPOST(context.Background(), "/test", data)
	if err != nil {
		t.Fatal(err)
	}
	if string(body) != "OK" {
		t.Errorf("body = %q", string(body))
	}
}

func TestDoPOST_401RetryOnCSRF(t *testing.T) {
	var tokenCalls atomic.Int32

	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case strings.HasSuffix(r.URL.Path, "/accounts/ClientLogin"):
			fmt.Fprint(w, "Auth=refreshed-token\n")
		case r.URL.Path == "/api/greader.php/reader/api/0/token":
			count := tokenCalls.Add(1)
			if count == 1 {
				// First CSRF request: 401
				w.WriteHeader(http.StatusUnauthorized)
				return
			}
			// After re-auth: success
			fmt.Fprint(w, "new-csrf-token")
		case r.Method == http.MethodPost:
			fmt.Fprint(w, "OK")
		default:
			w.WriteHeader(404)
		}
	}))
	defer ts.Close()

	c := NewClient(ts.URL, "user", "pass", "old-token")
	body, err := c.DoPOST(context.Background(), "/test", nil)
	if err != nil {
		t.Fatalf("expected success after CSRF retry, got: %v", err)
	}
	if string(body) != "OK" {
		t.Errorf("body = %q", string(body))
	}
}

func TestEnsureAuth_WithToken(t *testing.T) {
	c := NewClient("http://example.com", "user", "pass", "existing-token")
	if err := c.EnsureAuth(); err != nil {
		t.Fatal(err)
	}
	// Should not have changed the token
	if c.authToken != "existing-token" {
		t.Errorf("token changed to %q", c.authToken)
	}
}

func TestEnsureAuth_WithoutToken(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, "Auth=auto-token\n")
	}))
	defer ts.Close()

	c := NewClient(ts.URL, "user", "pass", "")
	if err := c.EnsureAuth(); err != nil {
		t.Fatal(err)
	}
	if c.authToken != "auto-token" {
		t.Errorf("token = %q, want auto-token", c.authToken)
	}
}

func TestSetDebug(t *testing.T) {
	var debugMessages []string
	c := NewClient("http://example.com", "user", "pass", "token")
	c.SetDebug(func(format string, args ...interface{}) {
		debugMessages = append(debugMessages, fmt.Sprintf(format, args...))
	})

	c.debugLog("test message %d", 42)

	if len(debugMessages) != 1 {
		t.Fatalf("expected 1 debug message, got %d", len(debugMessages))
	}
	if debugMessages[0] != "test message 42" {
		t.Errorf("debug message = %q", debugMessages[0])
	}
}

func TestSetDebug_Nil(t *testing.T) {
	c := NewClient("http://example.com", "user", "pass", "token")
	// Should not panic when debug is nil
	c.debugLog("this should be a no-op %d", 1)
}

func TestDoGET_UserAgent(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ua := r.Header.Get("User-Agent")
		if !strings.HasPrefix(ua, "freshrss-cli/") {
			t.Errorf("User-Agent = %q, want freshrss-cli/ prefix", ua)
		}
		fmt.Fprint(w, "ok")
	}))
	defer ts.Close()

	c := NewClient(ts.URL, "user", "pass", "token")
	c.DoGET(context.Background(), "/test", nil)
}

func TestDoPOST_NilData(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.URL.Path == "/api/greader.php/reader/api/0/token":
			fmt.Fprint(w, "csrf-tok")
		case r.Method == http.MethodPost:
			r.ParseForm()
			if r.Form.Get("T") != "csrf-tok" {
				t.Errorf("CSRF not set when data was nil")
			}
			fmt.Fprint(w, "OK")
		}
	}))
	defer ts.Close()

	c := NewClient(ts.URL, "user", "pass", "token")
	body, err := c.DoPOST(context.Background(), "/test", nil)
	if err != nil {
		t.Fatal(err)
	}
	if string(body) != "OK" {
		t.Errorf("body = %q", string(body))
	}
}

func TestDoPOST_401RetryOnPOST(t *testing.T) {
	var postCalls atomic.Int32

	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case strings.HasSuffix(r.URL.Path, "/accounts/ClientLogin"):
			fmt.Fprint(w, "Auth=refreshed\n")
		case r.URL.Path == "/api/greader.php/reader/api/0/token":
			fmt.Fprint(w, "csrf-new")
		case r.Method == http.MethodPost:
			count := postCalls.Add(1)
			if count == 1 {
				// First POST: 401
				w.WriteHeader(http.StatusUnauthorized)
				return
			}
			// Retry POST: success
			r.ParseForm()
			if r.Form.Get("T") != "csrf-new" {
				t.Errorf("retry CSRF = %q, want csrf-new", r.Form.Get("T"))
			}
			fmt.Fprint(w, "retry-ok")
		default:
			w.WriteHeader(404)
		}
	}))
	defer ts.Close()

	c := NewClient(ts.URL, "user", "pass", "old-token")
	body, err := c.DoPOST(context.Background(), "/test", url.Values{"x": {"1"}})
	if err != nil {
		t.Fatalf("expected success after POST retry, got: %v", err)
	}
	if string(body) != "retry-ok" {
		t.Errorf("body = %q", string(body))
	}
}

func TestDoPOST_Non200Error(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.URL.Path == "/api/greader.php/reader/api/0/token":
			fmt.Fprint(w, "csrf")
		case r.Method == http.MethodPost:
			w.WriteHeader(http.StatusBadRequest)
			fmt.Fprint(w, "Bad Request")
		}
	}))
	defer ts.Close()

	c := NewClient(ts.URL, "user", "pass", "token")
	_, err := c.DoPOST(context.Background(), "/test", nil)
	if err == nil {
		t.Fatal("expected error for 400")
	}
	if !strings.Contains(err.Error(), "status 400") {
		t.Errorf("error = %q, want status 400", err.Error())
	}
}

func TestDoGET_Non401Error(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
		fmt.Fprint(w, "Internal Server Error")
	}))
	defer ts.Close()

	c := NewClient(ts.URL, "user", "pass", "token")
	_, err := c.DoGET(context.Background(), "/test", nil)
	if err == nil {
		t.Fatal("expected error for 500")
	}
	if !strings.Contains(err.Error(), "status 500") {
		t.Errorf("error = %q, want status 500", err.Error())
	}
}

func TestGetCSRFToken_Empty(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, "   ") // whitespace-only CSRF token
	}))
	defer ts.Close()

	c := NewClient(ts.URL, "user", "pass", "token")
	_, err := c.GetCSRFToken(context.Background())
	if err == nil {
		t.Fatal("expected error for empty CSRF token")
	}
	if !strings.Contains(err.Error(), "empty CSRF token") {
		t.Errorf("error = %q, want 'empty CSRF token'", err.Error())
	}
}

func TestDoGET_401RetryAuthFails(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasSuffix(r.URL.Path, "/accounts/ClientLogin") {
			w.WriteHeader(http.StatusForbidden)
			fmt.Fprint(w, "Error=BadAuthentication")
			return
		}
		w.WriteHeader(http.StatusUnauthorized)
		fmt.Fprint(w, "Unauthorized")
	}))
	defer ts.Close()

	c := NewClient(ts.URL, "user", "pass", "token")
	_, err := c.DoGET(context.Background(), "/test", nil)
	if err == nil {
		t.Fatal("expected error when auth fails after GET 401")
	}
	if !strings.Contains(err.Error(), "re-authentication failed") {
		t.Errorf("error = %q, want 're-authentication failed'", err.Error())
	}
}

func TestDoPOST_CSRFNon401Error(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/api/greader.php/reader/api/0/token" {
			w.WriteHeader(http.StatusInternalServerError)
			fmt.Fprint(w, "Internal Server Error")
			return
		}
		w.WriteHeader(404)
	}))
	defer ts.Close()

	c := NewClient(ts.URL, "user", "pass", "token")
	_, err := c.DoPOST(context.Background(), "/test", nil)
	if err == nil {
		t.Fatal("expected error when CSRF fails with non-401")
	}
}

func TestDoPOST_CSRFRetryAuthFails(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case strings.HasSuffix(r.URL.Path, "/accounts/ClientLogin"):
			w.WriteHeader(http.StatusForbidden)
			fmt.Fprint(w, "Error=BadAuthentication")
		case r.URL.Path == "/api/greader.php/reader/api/0/token":
			w.WriteHeader(http.StatusUnauthorized)
		default:
			w.WriteHeader(404)
		}
	}))
	defer ts.Close()

	c := NewClient(ts.URL, "user", "pass", "old-token")
	_, err := c.DoPOST(context.Background(), "/test", nil)
	if err == nil {
		t.Fatal("expected error when auth fails after CSRF 401")
	}
	if !strings.Contains(err.Error(), "re-authentication failed") {
		t.Errorf("error = %q, want 're-authentication failed'", err.Error())
	}
}

func TestDoPOST_CSRFRetrySecondFails(t *testing.T) {
	var csrfCalls atomic.Int32

	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case strings.HasSuffix(r.URL.Path, "/accounts/ClientLogin"):
			fmt.Fprint(w, "Auth=new-token\n")
		case r.URL.Path == "/api/greader.php/reader/api/0/token":
			count := csrfCalls.Add(1)
			if count == 1 {
				w.WriteHeader(http.StatusUnauthorized)
				return
			}
			w.WriteHeader(http.StatusInternalServerError)
			fmt.Fprint(w, "server error")
		default:
			w.WriteHeader(404)
		}
	}))
	defer ts.Close()

	c := NewClient(ts.URL, "user", "pass", "old-token")
	_, err := c.DoPOST(context.Background(), "/test", nil)
	if err == nil {
		t.Fatal("expected error when second CSRF attempt fails")
	}
}

func TestDoPOST_RawPOST401AuthFails(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.URL.Path == "/api/greader.php/reader/api/0/token":
			fmt.Fprint(w, "csrf-tok")
		case strings.HasSuffix(r.URL.Path, "/accounts/ClientLogin"):
			w.WriteHeader(http.StatusForbidden)
			fmt.Fprint(w, "Error=BadAuthentication")
		case r.Method == http.MethodPost:
			w.WriteHeader(http.StatusUnauthorized)
		default:
			w.WriteHeader(404)
		}
	}))
	defer ts.Close()

	c := NewClient(ts.URL, "user", "pass", "token")
	_, err := c.DoPOST(context.Background(), "/test", nil)
	if err == nil {
		t.Fatal("expected error when POST 401 and auth fails")
	}
	if !strings.Contains(err.Error(), "re-authentication failed") {
		t.Errorf("error = %q, want 're-authentication failed'", err.Error())
	}
}

func TestDoPOST_RawPOST401CSRFFails(t *testing.T) {
	var csrfCalls atomic.Int32

	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case strings.HasSuffix(r.URL.Path, "/accounts/ClientLogin"):
			fmt.Fprint(w, "Auth=new-token\n")
		case r.URL.Path == "/api/greader.php/reader/api/0/token":
			count := csrfCalls.Add(1)
			if count == 1 {
				fmt.Fprint(w, "csrf-tok")
				return
			}
			w.WriteHeader(http.StatusInternalServerError)
			fmt.Fprint(w, "server error")
		case r.Method == http.MethodPost:
			w.WriteHeader(http.StatusUnauthorized)
		default:
			w.WriteHeader(404)
		}
	}))
	defer ts.Close()

	c := NewClient(ts.URL, "user", "pass", "token")
	_, err := c.DoPOST(context.Background(), "/test", nil)
	if err == nil {
		t.Fatal("expected error when CSRF fails after POST 401 retry")
	}
	if !strings.Contains(err.Error(), "get CSRF token after re-auth") {
		t.Errorf("error = %q, want 'get CSRF token after re-auth'", err.Error())
	}
}

func TestDoPOST_RawPOST401RetryNon200(t *testing.T) {
	var postCalls atomic.Int32

	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case strings.HasSuffix(r.URL.Path, "/accounts/ClientLogin"):
			fmt.Fprint(w, "Auth=new-token\n")
		case r.URL.Path == "/api/greader.php/reader/api/0/token":
			fmt.Fprint(w, "csrf-tok")
		case r.Method == http.MethodPost:
			count := postCalls.Add(1)
			if count == 1 {
				w.WriteHeader(http.StatusUnauthorized)
				return
			}
			w.WriteHeader(http.StatusInternalServerError)
			fmt.Fprint(w, "Internal Server Error")
		default:
			w.WriteHeader(404)
		}
	}))
	defer ts.Close()

	c := NewClient(ts.URL, "user", "pass", "token")
	_, err := c.DoPOST(context.Background(), "/test", nil)
	if err == nil {
		t.Fatal("expected error when retry returns non-200")
	}
	if !strings.Contains(err.Error(), "after retry") {
		t.Errorf("error = %q, want 'after retry'", err.Error())
	}
}
