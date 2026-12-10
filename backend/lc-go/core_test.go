package lc

import (
	"net/http/httptest"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
)

func TestHTTP(t *testing.T) {
	a := New(Config{})
	a.Get("/users/{id}", func(c *Context) error { return c.Success(c.Param("id")) })
	w := httptest.NewRecorder()
	a.ServeHTTP(w, httptest.NewRequest("GET", "/users/42", nil))
	if w.Code != 200 || !strings.Contains(w.Body.String(), "42") {
		t.Fatal(w.Code, w.Body.String())
	}
	w = httptest.NewRecorder()
	a.ServeHTTP(w, httptest.NewRequest("POST", "/users/42", nil))
	if w.Code != 405 {
		t.Fatal(w.Code)
	}
}
func TestDI(t *testing.T) {
	c := NewContainer()
	var n atomic.Int32
	LazyPut(c, func() *int { n.Add(1); v := 4; return &v })
	var wg sync.WaitGroup
	for i := 0; i < 20; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if *Find[*int](c) != 4 {
				t.Error("bad value")
			}
		}()
	}
	wg.Wait()
	if n.Load() != 1 {
		t.Fatal(n.Load())
	}
}
func TestGlobal(t *testing.T) {
	p := NewParameters()
	_ = p.Set("a", "b")
	p.Freeze()
	if p.Set("a", "c") == nil || p.String("a") != "b" {
		t.Fatal("freeze failed")
	}
}
func TestJSON(t *testing.T) {
	a := New(Config{})
	a.Post("/", func(c *Context) error {
		var v struct{ Name string }
		if c.BindJSON(&v) != nil {
			return c.Error(400, "bad JSON")
		}
		return c.Success(v)
	})
	w := httptest.NewRecorder()
	a.ServeHTTP(w, httptest.NewRequest("POST", "/", strings.NewReader(`{"Name":"A"} {}`)))
	if w.Code != 400 {
		t.Fatal(w.Code)
	}
}
