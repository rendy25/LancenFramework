package lc

import (
	"fmt"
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

func TestDependencyFailureIsStable(t *testing.T) {
	c := NewContainer()
	var count atomic.Int32
	LazyPut(c, func() *int { count.Add(1); panic("init failure") })
	var wg sync.WaitGroup
	for i := 0; i < 20; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			defer func() {
				if got := recover(); got != "init failure" {
					t.Errorf("unexpected panic %v", got)
				}
			}()
			Find[*int](c)
		}()
	}
	wg.Wait()
	if count.Load() != 1 {
		t.Fatal(count.Load())
	}
}
func TestPanicJSONAndNoDoubleWrite(t *testing.T) {
	a := New(Config{})
	a.Get("/panic", func(c *Context) error { panic("secret") })
	a.Get("/written", func(c *Context) error { _ = c.Success("ok"); return fmt.Errorf("late failure") })
	w := httptest.NewRecorder()
	a.ServeHTTP(w, httptest.NewRequest("GET", "/panic", nil))
	if w.Code != 500 || !strings.Contains(w.Body.String(), `"success":false`) || strings.Contains(w.Body.String(), "secret") {
		t.Fatal(w.Code, w.Body.String())
	}
	w = httptest.NewRecorder()
	a.ServeHTTP(w, httptest.NewRequest("GET", "/written", nil))
	if w.Code != 200 || strings.Contains(w.Body.String(), "internal server error") {
		t.Fatal(w.Code, w.Body.String())
	}
}
func TestRoutesAndGlobalIsolation(t *testing.T) {
	a, b := New(Config{}), New(Config{})
	_ = a.Global.Set("name", "A")
	_ = b.Global.Set("name", "B")
	h := func(c *Context) error { return c.Success(c.Global.String("name")) }
	a.Put("/", h)
	a.Patch("/", h)
	a.Delete("/", h)
	for _, method := range []string{"PUT", "PATCH", "DELETE"} {
		w := httptest.NewRecorder()
		a.ServeHTTP(w, httptest.NewRequest(method, "/", nil))
		if w.Code != 200 || !strings.Contains(w.Body.String(), `"A"`) {
			t.Fatal(method, w.Code, w.Body.String())
		}
	}
}
