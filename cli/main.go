package main

import (
	"embed"
	"encoding/json"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
)

//go:embed all:templates
var templates embed.FS

const version = "0.1.0-alpha.2"

var validName = regexp.MustCompile(`^[a-z][a-z0-9_-]*$`)

func main() {
	if e := run(os.Args[1:]); e != nil {
		fmt.Fprintln(os.Stderr, "LC:", e)
		os.Exit(1)
	}
}
func run(args []string) error {
	if len(args) == 0 {
		args = []string{"help"}
	}
	switch args[0] {
	case "version", "--version":
		fmt.Println("Lancen Framework", version)
		return nil
	case "help", "--help":
		fmt.Println("lc version | doctor | create NAME --backend/--frontend/--fullstack [--framework-dir=PATH] | run | dev | build | test | g module NAME")
		return nil
	case "doctor":
		for _, tool := range []string{"go", "node", "npm", "git", "protoc", "protoc-gen-go", "protoc-gen-go-grpc"} {
			p, e := exec.LookPath(tool)
			if e != nil {
				fmt.Printf("[MISSING] %s\n", tool)
			} else {
				fmt.Printf("[OK] %s: %s\n", tool, p)
			}
		}
		return nil
	case "create":
		if len(args) < 3 {
			return fmt.Errorf("usage: lc create NAME --fullstack")
		}
		root := os.Getenv("LC_FRAMEWORK_DIR")
		if root == "" {
			root = "."
		}
		mode := ""
		for _, a := range args[2:] {
			if strings.HasPrefix(a, "--framework-dir=") {
				root = strings.TrimPrefix(a, "--framework-dir=")
			} else if a == "--backend" || a == "--frontend" || a == "--fullstack" {
				if mode != "" {
					return fmt.Errorf("choose one mode")
				}
				mode = a
			} else {
				return fmt.Errorf("unknown option %s", a)
			}
		}
		return create(args[1], mode, root)
	case "g", "generate":
		if len(args) != 3 || args[1] != "module" {
			return fmt.Errorf("usage: lc g module NAME")
		}
		return generate(args[2])
	case "run":
		return command(".", "go", "run", ".")
	case "dev":
		return command(".", "npm", "run", "dev")
	case "build":
		if _, e := os.Stat("go.mod"); e == nil {
			return command(".", "go", "build", "./...")
		}
		return command(".", "npm", "run", "build")
	case "test":
		if _, e := os.Stat("go.mod"); e == nil {
			return command(".", "go", "test", "./...")
		}
		return command(".", "npm", "test")
	default:
		return fmt.Errorf("unknown command %s", args[0])
	}
}
func command(dir, name string, args ...string) error {
	if name == "npm" && os.PathSeparator == '\\' {
		name = "npm.cmd"
	}
	c := exec.Command(name, args...)
	c.Dir = dir
	c.Stdout = os.Stdout
	c.Stderr = os.Stderr
	c.Stdin = os.Stdin
	return c.Run()
}
func create(name, mode, root string) error {
	if !validName.MatchString(name) {
		return fmt.Errorf("invalid project name; use lowercase letters, digits, underscore or hyphen")
	}
	if mode == "" {
		return fmt.Errorf("missing project mode")
	}
	root, e := filepath.Abs(root)
	if e != nil {
		return e
	}
	if _, e = os.Stat(filepath.Join(root, "backend", "lc-go", "core.go")); e != nil {
		return fmt.Errorf("framework source not found; set --framework-dir")
	}
	if mode != "--backend" {
		for _, entry := range []string{"index.js", "jsx-runtime.js", "jsx-dev-runtime.js"} {
			if _, e = os.Stat(filepath.Join(root, "frontend", "dist", entry)); e != nil {
				return fmt.Errorf("build framework frontend first: npm run build (missing %s)", entry)
			}
		}
	}
	if e = os.Mkdir(name, 0755); e != nil {
		return e
	}
	ok := false
	defer func() {
		if !ok {
			_ = os.RemoveAll(name)
		}
	}()
	for _, kind := range []string{"backend", "frontend"} {
		if mode != "--fullstack" && mode != "--"+kind {
			continue
		}
		dest := name
		mod := "example.com/" + name
		if mode == "--fullstack" {
			dest = filepath.Join(name, kind)
			mod += "/" + kind
		}
		base := "templates/" + kind
		e = fs.WalkDir(templates, base, func(p string, d fs.DirEntry, e error) error {
			if e != nil {
				return e
			}
			if d.IsDir() {
				return nil
			}
			b, e := templates.ReadFile(p)
			if e != nil {
				return e
			}
			rel := strings.TrimSuffix(strings.TrimPrefix(p, base+"/"), ".tmpl")
			out := filepath.Join(dest, filepath.FromSlash(rel))
			if e = os.MkdirAll(filepath.Dir(out), 0755); e != nil {
				return e
			}
			npmRoot, err := json.Marshal("file:" + filepath.ToSlash(filepath.Join(root, "frontend")))
			if err != nil {
				return err
			}
			s := strings.NewReplacer("__MODULE__", mod, "__GO_ROOT__", strconv.Quote(filepath.ToSlash(root)), "__NPM_ROOT__", string(npmRoot)).Replace(string(b))
			return os.WriteFile(out, []byte(s), 0644)
		})
		if e != nil {
			return e
		}
	}
	ok = true
	fmt.Println("Created", name, mode)
	return nil
}
func generate(name string) error {
	if !validName.MatchString(name) || strings.ContainsAny(name, "-_") {
		return fmt.Errorf("module name must contain lowercase letters or digits")
	}
	if _, e := os.Stat("go.mod"); e != nil {
		return fmt.Errorf("run generator inside backend project")
	}
	base := filepath.Join("app", "modules", name)
	if e := os.Mkdir(base, 0755); e != nil {
		return e
	}
	title := strings.ToUpper(name[:1]) + name[1:]
	files := map[string]string{"controllers": "package controllers\n\ntype " + title + "Controller struct{}\n", "models": "package models\n\ntype " + title + "Model struct{}\n", "views": "package views\n", "bindings": "package bindings\n", "services": "package services\n", "repositories": "package repositories\n"}
	for kind, s := range files {
		dir := filepath.Join(base, kind)
		if e := os.MkdirAll(dir, 0755); e != nil {
			return e
		}
		if e := os.WriteFile(filepath.Join(dir, name+".go"), []byte(s), 0644); e != nil {
			return e
		}
	}
	fmt.Println("Generated", base, "(wire routes and dependencies manually)")
	return nil
}
