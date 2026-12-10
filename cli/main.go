package main

import (
	"embed"
	"encoding/json"
	"fmt"
	"go/format"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
)

//go:embed all:templates
var templates embed.FS

const version = "0.1.0-alpha.3"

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
		fmt.Print(helpText)
		return nil
	case "doctor":
		return doctor()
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
		return generateCommand(args[1:])
	case "run", "dev", "build", "test", "clean":
		return projectCommand(args[0], args[1:])
	default:
		return fmt.Errorf("unknown command %s", args[0])
	}
}
func command(dir, name string, args ...string) error {
	c := toolCommand(name, args...)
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
			data := []byte(s)
			if strings.HasSuffix(out, ".go") {
				data, e = format.Source(data)
				if e != nil {
					return e
				}
			}
			return os.WriteFile(out, data, 0644)
		})
		if e != nil {
			return e
		}
	}
	ok = true
	fmt.Println("Created", name, mode)
	return nil
}
