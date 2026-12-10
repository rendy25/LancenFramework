package enterprise

import (
	LC "github.com/rendy25/LancenFramework/backend/lc-go"
	"net/http/httptest"
	"testing"
	"time"
)

func TestRole(t *testing.T) {
	s := NewSessions(10)
	token, e := s.Issue("u", "admin", time.Minute)
	if e != nil {
		t.Fatal(e)
	}
	a := LC.New(LC.Config{})
	a.Get("/", Health, s.RequireRole("admin"))
	for _, v := range []struct {
		token string
		code  int
	}{{"", 401}, {token, 200}} {
		r := httptest.NewRequest("GET", "/", nil)
		r.Header.Set("Authorization", "Bearer "+v.token)
		w := httptest.NewRecorder()
		a.ServeHTTP(w, r)
		if w.Code != v.code {
			t.Fatal(w.Code)
		}
	}
	s.Revoke(token)
}
