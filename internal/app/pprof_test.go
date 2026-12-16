package app

import (
	"go-data/internal/api"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestPprofIsolation(t *testing.T) {
	t.Chdir("../..")
	public, profiling := publicMux(&api.Handler{}), pprofMux()
	for _, tc := range []struct {
		mux  *http.ServeMux
		path string
		want int
	}{
		{public, "/debug/pprof/", http.StatusNotFound},
		{profiling, "/debug/pprof/", http.StatusOK},
		{profiling, "/debug/pprof/goroutine", http.StatusOK},
		{profiling, "/", http.StatusNotFound},
	} {
		w := httptest.NewRecorder()
		tc.mux.ServeHTTP(w, httptest.NewRequest(http.MethodGet, tc.path, nil))
		if w.Code != tc.want {
			t.Errorf("GET %s: got %d, want %d", tc.path, w.Code, tc.want)
		}
	}
}
