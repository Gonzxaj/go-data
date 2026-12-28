package auth

import (
	"fmt"
	"go-data/internal/domain"
	"go-data/internal/users"
	"go-data/internal/web"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

func TestBasicAuthBlocksIPAfterFailures(t *testing.T) {
	h := BasicAuth("admin", "secret", http.HandlerFunc(func(http.ResponseWriter, *http.Request) {}))
	do := func(pass string, withCreds bool) int {
		r := httptest.NewRequest("GET", "/", nil)
		if withCreds {
			r.SetBasicAuth("admin", pass)
		}
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		return w.Code
	}

	for range maxIPLoginFails * 2 { // the browser's credential-less first hits aren't guesses
		do("", false)
	}
	if code := do("secret", true); code != http.StatusOK {
		t.Fatalf("right password after credential-less requests: %d, want 200", code)
	}
	for range maxIPLoginFails {
		do("wrong", true)
	}
	if code := do("secret", true); code != http.StatusTooManyRequests {
		t.Fatalf("after %d wrong guesses: %d, want 429", maxIPLoginFails, code)
	}
}

// Spraying one password over many usernames never trips the per-pair
// limiter; the per-ip one must, before the real account is reached.
func TestLoginBlocksPasswordSpraying(t *testing.T) {
	store, err := users.Open(filepath.Join(t.TempDir(), "users.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	store.Create("admin", "supersecret", users.RoleAdmin)
	s := NewSession(store)

	login := func(user, pass string) int {
		body := fmt.Sprintf(`{"username":%q,"password":%q}`, user, pass)
		w := httptest.NewRecorder()
		s.login(w, httptest.NewRequest("POST", "/api/auth/login", strings.NewReader(body)))
		return w.Code
	}
	for i := range maxIPLoginFails {
		if code := login(fmt.Sprintf("user%d", i), "Password1"); code != http.StatusUnauthorized {
			t.Fatalf("guess %d: %d, want 401", i, code)
		}
	}
	if code := login("admin", "supersecret"); code != http.StatusTooManyRequests {
		t.Fatalf("after spraying: %d, want 429", code)
	}
}

func TestClientIPTrustsCFHeaderOnlyFromLoopback(t *testing.T) {
	cases := []struct{ remote, cf, want string }{
		{"127.0.0.1:5000", "203.0.113.7", "203.0.113.7"}, // via cloudflared
		{"[::1]:5000", "203.0.113.7", "203.0.113.7"},
		{"127.0.0.1:5000", "", "127.0.0.1"},
		{"198.51.100.2:5000", "203.0.113.7", "198.51.100.2"}, // spoof from outside ignored
	}
	for _, c := range cases {
		r := httptest.NewRequest("GET", "/", nil)
		r.RemoteAddr = c.remote
		if c.cf != "" {
			r.Header.Set("CF-Connecting-IP", c.cf)
		}
		if got := clientIP(r); got != c.want {
			t.Errorf("remote=%s cf=%q: got %s, want %s", c.remote, c.cf, got, c.want)
		}
	}
}

// The login page runs without a session: any asset missing from publicPaths
// is redirected to HTML and breaks its scripts.
func TestLoginPageAssetsArePublic(t *testing.T) {
	pages, err := web.Render("../../web/templates", domain.HostInfo{})
	if err != nil {
		t.Fatal(err)
	}
	assets := regexp.MustCompile(`(?:src|href)="(/[^"?]+)`).FindAllStringSubmatch(string(pages["/login.html"]), -1)
	if len(assets) == 0 {
		t.Fatal("no assets found in login page")
	}
	for _, a := range assets {
		if !publicPaths[a[1]] {
			t.Errorf("%s is used by the login page but needs a session", a[1])
		}
	}
}
