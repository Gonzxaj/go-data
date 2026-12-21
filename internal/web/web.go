// Package web renders the dashboard page from web/templates.
package web

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"html/template"
	"net/http"
	"os"
	"path/filepath"

	"go-data/internal/domain"
)

// Section is one nav tab. Sections with a Key share the "view-resource"
// template (metrics + chart); the rest have their own view in views/.
type Section struct {
	Name, Icon, Key string
	AdminOnly       bool // hidden until the session turns out to be an admin
}

var Sections = []Section{
	{Name: "General", Icon: "activity"},
	{Name: "CPU", Icon: "cpu", Key: "cpu"},
	{Name: "Memory", Icon: "memory", Key: "ram"},
	{Name: "Disk", Icon: "disk", Key: "disk"},
	{Name: "Network", Icon: "wifi", Key: "net"},
	{Name: "Connections", Icon: "link"},
	{Name: "Containers", Icon: "box"},
	{Name: "Security", Icon: "shield"},
	{Name: "Users", Icon: "users", AdminOnly: true},
}

type Page struct {
	Title    string
	CSS      string // stylesheet name under web/static/css, without .css
	Hostname string
	Sections []Section
}

// Register renders every page once at startup (server-side data is fixed
// then; live data comes from /api) and serves each one on its route.
func Register(mux *http.ServeMux, dir string, host domain.HostInfo) error {
	pages, err := Render(dir, host)
	if err != nil {
		return err
	}
	for route, page := range pages {
		mux.HandleFunc("GET "+route, func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			w.Write(page)
		})
	}
	return nil
}

// Render executes each page template, keyed by the route it is served on.
func Render(dir string, host domain.HostInfo) (map[string][]byte, error) {
	static := filepath.Join(filepath.Dir(dir), "static")
	t := template.New("").Funcs(template.FuncMap{"dict": dict, "asset": func(path string) (string, error) { return asset(static, path) }})
	for _, glob := range []string{"*.html", "components/*.html", "components/dialogs/*.html", "views/*.html"} {
		var err error
		if t, err = t.ParseGlob(filepath.Join(dir, glob)); err != nil {
			return nil, err
		}
	}
	pages := map[string]struct {
		tmpl string
		data Page
	}{
		"/{$}":        {"base.html", Page{Title: "GO-DATA | Server status", CSS: "app", Hostname: host.Hostname, Sections: Sections}},
		"/login.html": {"login.html", Page{Title: "GO-DATA | Sign in", CSS: "login"}},
	}
	out := make(map[string][]byte, len(pages))
	for route, p := range pages {
		var buf bytes.Buffer
		if err := t.ExecuteTemplate(&buf, p.tmpl, p.data); err != nil {
			return nil, err
		}
		out[route] = buf.Bytes()
	}
	return out, nil
}

// asset returns path with a ?v= hash of the file's content, so every deploy
// gets new URLs: proxies (Cloudflare caches .js/.css 4h by default, whatever
// Cache-Control says) and browsers can't mix new HTML with stale scripts.
func asset(static, path string) (string, error) {
	b, err := os.ReadFile(filepath.Join(static, path))
	if err != nil {
		return "", err
	}
	sum := sha256.Sum256(b)
	return path + "?v=" + hex.EncodeToString(sum[:5]), nil
}

// dict builds a map from key/value pairs so a template can pass several
// values to a sub-template: {{ template "x" (dict "A" 1 "B" 2) }}.
func dict(kv ...any) (map[string]any, error) {
	if len(kv)%2 != 0 {
		return nil, fmt.Errorf("dict: odd number of arguments")
	}
	m := make(map[string]any, len(kv)/2)
	for i := 0; i < len(kv); i += 2 {
		k, ok := kv[i].(string)
		if !ok {
			return nil, fmt.Errorf("dict: key %v is not a string", kv[i])
		}
		m[k] = kv[i+1]
	}
	return m, nil
}
