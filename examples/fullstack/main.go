package main

import (
	"embed"
	"fmt"
	E "github.com/rendy25/LancenFramework/backend/lc-enterprise"
	LC "github.com/rendy25/LancenFramework/backend/lc-go"
	Q "github.com/rendy25/LancenFramework/backend/lc-query"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
)

//go:embed query
var sqlFiles embed.FS

//go:embed public
var webFiles embed.FS

type HomeController struct{ LC.Controller }

func (c *HomeController) Index(ctx *LC.Context) error {
	return ctx.Success(map[string]string{"message": "Hello from LC Go"})
}
func main() {
	port := 8080
	if raw := os.Getenv("LC_PORT"); raw != "" {
		n, err := strconv.Atoi(raw)
		if err != nil || n < 1 || n > 65535 {
			panic("invalid LC_PORT")
		}
		port = n
	}
	a := LC.New(LC.Config{Name: "LC demo", Port: port})
	LC.Put(a.DI, &HomeController{})
	r, e := Q.Load(sqlFiles, "query")
	if e != nil {
		panic(e)
	}
	a.Use(E.SecurityHeaders)
	a.Get("/api/hello", func(c *LC.Context) error { return LC.Find[*HomeController](c.DI).Index(c) })
	a.Get("/api/health", E.Health)
	a.Get("/api/queries", func(c *LC.Context) error { return c.Success(r.Names()) })
	a.Get("/", func(c *LC.Context) error {
		b, e := webFiles.ReadFile("public/index.html")
		if e != nil {
			return e
		}
		c.Writer.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, e = c.Writer.Write(b)
		return e
	})
	a.Get("/app.js", func(c *LC.Context) error {
		b, e := webFiles.ReadFile("public/app.js")
		if e != nil {
			return e
		}
		c.Writer.Header().Set("Content-Type", "text/javascript")
		_, e = c.Writer.Write(b)
		return e
	})
	a.Get("/lc/{file}", func(c *LC.Context) error {
		file := c.Param("file")
		if file != "index.js" && file != "jsx-runtime.js" {
			return c.Error(404, "not found")
		}
		http.ServeFile(c.Writer, c.Request, filepath.Join("frontend", "dist", file))
		return nil
	})
	if e = a.Run(); e != nil {
		fmt.Fprintln(os.Stderr, e)
		os.Exit(1)
	}
}
