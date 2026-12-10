// Package lc provides the native HTTP and MVC foundation of Lancen Framework.
package lc

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"reflect"
	"sync"
	"time"
)

type Config struct {
	Name, Version, Host string
	Port                int
	Debug               bool
}
type Controller struct{}
type Model struct{}
type View struct{}
type Handler func(*Context) error
type Middleware func(Handler) Handler
type Binding interface{ Dependencies(*Container) }

const (
	GET    = "GET"
	POST   = "POST"
	PUT    = "PUT"
	PATCH  = "PATCH"
	DELETE = "DELETE"
)

type Route struct {
	Name, Method string
	Handler      Handler
	Binding      Binding
	Middleware   []Middleware
}
type Context struct {
	Writer  http.ResponseWriter
	Request *http.Request
	DI      *Container
}

func (c *Context) Context() context.Context { return c.Request.Context() }
func (c *Context) Param(key string) string  { return c.Request.PathValue(key) }
func (c *Context) Query(key string) string  { return c.Request.URL.Query().Get(key) }
func (c *Context) JSON(status int, data any) error {
	b, e := json.Marshal(data)
	if e != nil {
		return e
	}
	c.Writer.Header().Set("Content-Type", "application/json; charset=utf-8")
	c.Writer.WriteHeader(status)
	_, e = c.Writer.Write(b)
	return e
}
func (c *Context) Success(data any) error {
	return c.JSON(200, map[string]any{"success": true, "data": data})
}
func (c *Context) Error(status int, message string) error {
	return c.JSON(status, map[string]any{"success": false, "message": message})
}
func (c *Context) BindJSON(dst any) error {
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 1<<20)
	d := json.NewDecoder(c.Request.Body)
	d.DisallowUnknownFields()
	if e := d.Decode(dst); e != nil {
		return e
	}
	if e := d.Decode(new(any)); e != io.EOF {
		return errors.New("expected exactly one JSON value")
	}
	return nil
}

type App struct {
	cfg        Config
	DI         *Container
	Global     *Parameters
	mux        *http.ServeMux
	middleware []Middleware
}

func New(cfg Config) *App {
	if cfg.Port == 0 {
		cfg.Port = 8080
	}
	if cfg.Host == "" {
		cfg.Host = "127.0.0.1"
	}
	return &App{cfg: cfg, DI: NewContainer(), Global: NewParameters(), mux: http.NewServeMux()}
}
func (a *App) InitialBinding(b Binding) { b.Dependencies(a.DI) }
func (a *App) Use(m ...Middleware)      { a.middleware = append(a.middleware, m...) }
func (a *App) Routes(rs []Route) {
	for _, r := range rs {
		if r.Binding != nil {
			r.Binding.Dependencies(a.DI)
		}
		a.Handle(r.Method, r.Name, r.Handler, r.Middleware...)
	}
}
func (a *App) Handle(method, path string, h Handler, m ...Middleware) {
	for i := len(m) - 1; i >= 0; i-- {
		h = m[i](h)
	}
	a.mux.HandleFunc(method+" "+path, func(w http.ResponseWriter, r *http.Request) {
		c := &Context{Writer: w, Request: r, DI: a.DI}
		final := h
		for i := len(a.middleware) - 1; i >= 0; i-- {
			final = a.middleware[i](final)
		}
		if e := final(c); e != nil {
			Log.Error("handler error", "error", e)
			if tw, ok := w.(*trackedWriter); !ok || !tw.written {
				_ = c.Error(500, "internal server error")
			}
		}
	})
}
func (a *App) Get(path string, h Handler, m ...Middleware)  { a.Handle(GET, path, h, m...) }
func (a *App) Post(path string, h Handler, m ...Middleware) { a.Handle(POST, path, h, m...) }

type trackedWriter struct {
	http.ResponseWriter
	written bool
}

func (w *trackedWriter) WriteHeader(n int) {
	if !w.written {
		w.written = true
		w.ResponseWriter.WriteHeader(n)
	}
}
func (w *trackedWriter) Write(b []byte) (int, error) {
	if !w.written {
		w.WriteHeader(200)
	}
	return w.ResponseWriter.Write(b)
}
func (w *trackedWriter) Unwrap() http.ResponseWriter { return w.ResponseWriter }
func (a *App) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	tw := &trackedWriter{ResponseWriter: w}
	defer func() {
		if x := recover(); x != nil {
			Log.Error("panic recovered")
			if !tw.written {
				http.Error(tw, "internal server error", 500)
			}
		}
	}()
	a.mux.ServeHTTP(tw, r)
}
func (a *App) Run() error {
	a.Global.Freeze()
	srv := &http.Server{Addr: fmt.Sprintf("%s:%d", a.cfg.Host, a.cfg.Port), Handler: a, ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 15 * time.Second, WriteTimeout: 30 * time.Second, IdleTimeout: 60 * time.Second}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	done := make(chan error, 1)
	go func() { Log.Info("LC server", "address", srv.Addr); done <- srv.ListenAndServe() }()
	select {
	case e := <-done:
		if errors.Is(e, http.ErrServerClosed) {
			return nil
		}
		return e
	case <-ctx.Done():
		c, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		e := srv.Shutdown(c)
		a.DI.Close()
		return e
	}
}

var Log = slog.Default()

type Parameters struct {
	mu     sync.RWMutex
	values map[string]string
	frozen bool
}

func NewParameters() *Parameters { return &Parameters{values: map[string]string{}} }
func (p *Parameters) Set(k, v string) error {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.frozen {
		return errors.New("global parameters frozen")
	}
	p.values[k] = v
	return nil
}
func (p *Parameters) String(k string) string { p.mu.RLock(); defer p.mu.RUnlock(); return p.values[k] }
func (p *Parameters) Freeze()                { p.mu.Lock(); defer p.mu.Unlock(); p.frozen = true }

var Global = NewParameters()

type entry struct {
	factory   func() any
	once      sync.Once
	value     any
	transient bool
}
type Container struct {
	mu          sync.RWMutex
	items       map[reflect.Type]*entry
	initialized []any
	closed      bool
}

func NewContainer() *Container     { return &Container{items: map[reflect.Type]*entry{}} }
func typeKey[T any]() reflect.Type { return reflect.TypeOf((*T)(nil)).Elem() }
func initValue(v any) {
	if x, ok := v.(interface{ OnInit() }); ok {
		x.OnInit()
	}
	if x, ok := v.(interface{ OnReady() }); ok {
		x.OnReady()
	}
}
func register[T any](c *Container, f func() T, transient bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.closed {
		panic("LC DI closed")
	}
	k := typeKey[T]()
	if _, ok := c.items[k]; ok {
		panic("LC duplicate dependency: " + k.String())
	}
	c.items[k] = &entry{factory: func() any { return f() }, transient: transient}
}
func LazyPut[T any](c *Container, f func() T) { register(c, f, false) }
func Factory[T any](c *Container, f func() T) { register(c, f, true) }
func Put[T any](c *Container, v T)            { LazyPut(c, func() T { return v }); _ = Find[T](c) }
func Find[T any](c *Container) T {
	c.mu.RLock()
	e := c.items[typeKey[T]()]
	closed := c.closed
	c.mu.RUnlock()
	if e == nil || closed {
		panic("LC dependency unavailable: " + typeKey[T]().String())
	}
	if e.transient {
		v := e.factory()
		initValue(v)
		return v.(T)
	}
	e.once.Do(func() {
		v := e.factory()
		initValue(v)
		e.value = v
		c.mu.Lock()
		c.initialized = append(c.initialized, v)
		c.mu.Unlock()
	})
	return e.value.(T)
}

// Close must be called after requests and dependency initialization have stopped.
func (c *Container) Close() {
	c.mu.Lock()
	if c.closed {
		c.mu.Unlock()
		return
	}
	c.closed = true
	vs := append([]any(nil), c.initialized...)
	c.mu.Unlock()
	for i := len(vs) - 1; i >= 0; i-- {
		if v, ok := vs[i].(interface{ OnClose() }); ok {
			v.OnClose()
		}
	}
}
