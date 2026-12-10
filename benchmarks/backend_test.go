package benchmarks

import (
	LC "github.com/rendy25/LancenFramework/backend/lc-go"
	"net/http"
	"net/http/httptest"
	"testing"
)

func BenchmarkNative(b *testing.B) {
	m := http.NewServeMux()
	m.HandleFunc("GET /", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"data":"hello","success":true}`))
	})
	r := httptest.NewRequest("GET", "/", nil)
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		m.ServeHTTP(httptest.NewRecorder(), r)
	}
}
func BenchmarkLC(b *testing.B) {
	a := LC.New(LC.Config{})
	a.Get("/", func(c *LC.Context) error { return c.Success("hello") })
	r := httptest.NewRequest("GET", "/", nil)
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		a.ServeHTTP(httptest.NewRecorder(), r)
	}
}
