package main

import (
	"context"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"runtime"
	"strings"
	"time"
)

func exists(path string) bool { f, e := os.Stat(path); return e == nil && !f.IsDir() }
func projectDirs(root string) (backend, frontend string) {
	if exists(filepath.Join(root, "go.mod")) {
		backend = root
	} else if exists(filepath.Join(root, "backend", "go.mod")) {
		backend = filepath.Join(root, "backend")
	}
	if exists(filepath.Join(root, "package.json")) {
		frontend = root
	} else if exists(filepath.Join(root, "frontend", "package.json")) {
		frontend = filepath.Join(root, "frontend")
	}
	return
}
func toolCommand(name string, args ...string) *exec.Cmd {
	if runtime.GOOS == "windows" && name == "npm" { // only fixed CLI subcommands are passed to cmd.exe
		return exec.Command("cmd.exe", append([]string{"/d", "/c", "npm.cmd"}, args...)...)
	}
	return exec.Command(name, args...)
}
func projectCommand(action string, args []string) error {
	b, f := projectDirs(".")
	if len(args) > 0 && (action != "dev" || len(args) != 1 || args[0] != "--fullstack") {
		return fmt.Errorf("unexpected options: %v", args)
	}
	if b == "" && f == "" {
		return fmt.Errorf("no Go or npm project found")
	}
	switch action {
	case "run":
		if b == "" {
			return fmt.Errorf("backend not found")
		}
		return command(b, "go", "run", ".")
	case "build":
		if b != "" {
			if e := command(b, "go", "build", "./..."); e != nil {
				return e
			}
		}
		if f != "" {
			return command(f, "npm", "run", "build")
		}
	case "test":
		if b != "" {
			if e := command(b, "go", "test", "./..."); e != nil {
				return e
			}
		}
		if f != "" {
			return command(f, "npm", "run", "test", "--if-present")
		}
	case "clean":
		if b != "" {
			if e := os.RemoveAll(filepath.Join(b, "bin")); e != nil {
				return e
			}
		}
		if f != "" {
			for _, p := range []string{"dist", filepath.Join("node_modules", ".vite")} {
				if e := os.RemoveAll(filepath.Join(f, p)); e != nil {
					return e
				}
			}
		}
		fmt.Println("Cleaned bin, dist and Vite cache (where present)")
	case "dev":
		if len(args) == 1 && (b == "" || f == "") {
			return fmt.Errorf("lc dev --fullstack requires backend and frontend")
		}
		if f != "" {
			if !exists(filepath.Join(f, "node_modules", "vite", "package.json")) {
				return fmt.Errorf("install frontend dependencies first: cd %s; npm install", f)
			}
		}
		return dev(b, f)
	}
	return nil
}

type child struct {
	cmd  *exec.Cmd
	done chan error
}

func startChild(dir, name string, args ...string) (*child, error) {
	c := toolCommand(name, args...)
	c.Dir = dir
	c.Stdout = os.Stdout
	c.Stderr = os.Stderr
	configureProcess(c)
	if e := c.Start(); e != nil {
		return nil, e
	}
	p := &child{cmd: c, done: make(chan error, 1)}
	go func() { p.done <- c.Wait(); close(p.done) }()
	return p, nil
}
func (p *child) stop() {
	if p == nil {
		return
	}
	killProcessTree(p.cmd)
	select {
	case <-p.done:
	case <-time.After(3 * time.Second):
	}
}
func dev(b, f string) error {
	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, terminationSignal())
	defer cancel()
	type result struct {
		name string
		err  error
	}
	n := 0
	results := make(chan result, 2)
	if b != "" {
		n++
		go func() { results <- result{"backend", watchBackend(ctx, b)} }()
	}
	if f != "" {
		n++
		go func() {
			p, e := startChild(f, "npm", "run", "dev")
			if e != nil {
				results <- result{"frontend", e}
				return
			}
			defer p.stop()
			select {
			case <-ctx.Done():
				results <- result{"frontend", nil}
			case e := <-p.done:
				if e == nil {
					e = fmt.Errorf("development server exited")
				}
				results <- result{"frontend", e}
			}
		}()
	}
	fmt.Println("LC development mode — Ctrl+C to stop")
	first := <-results
	cancel()
	for i := 1; i < n; i++ {
		<-results
	}
	if first.err != nil {
		return fmt.Errorf("%s: %w", first.name, first.err)
	}
	return nil
}
func fingerprint(dir string) (string, error) {
	var s strings.Builder
	e := filepath.WalkDir(dir, func(path string, d fs.DirEntry, e error) error {
		if e != nil {
			return e
		}
		if d.IsDir() {
			if path != dir {
				switch d.Name() {
				case ".git", "node_modules", "dist", "bin", "vendor":
					return filepath.SkipDir
				}
			}
			return nil
		}
		ext := filepath.Ext(path)
		if ext != ".go" && ext != ".sql" && ext != ".mod" && ext != ".sum" && ext != ".html" && ext != ".tmpl" {
			return nil
		}
		i, e := d.Info()
		if e != nil {
			return e
		}
		fmt.Fprintf(&s, "%s:%d:%d\n", path, i.Size(), i.ModTime().UnixNano())
		return nil
	})
	return s.String(), e
}
func watchBackend(ctx context.Context, dir string) error {
	temp, e := os.MkdirTemp("", "lc-dev-")
	if e != nil {
		return e
	}
	defer os.RemoveAll(temp)
	var running *child
	defer func() { running.stop() }()
	var previous string
	generation := 0
	tick := time.NewTicker(450 * time.Millisecond)
	defer tick.Stop()
	for {
		current, e := fingerprint(dir)
		if e != nil {
			return e
		}
		if current != previous || generation == 0 {
			previous = current
			generation++
			name := filepath.Join(temp, fmt.Sprintf("server-%d", generation))
			if runtime.GOOS == "windows" {
				name += ".exe"
			}
			fmt.Println("[LC backend] building")
			build, e := startChild(dir, "go", "build", "-o", name, ".")
			if e != nil {
				return e
			}
			select {
			case <-ctx.Done():
				build.stop()
				return nil
			case e = <-build.done:
			}
			if e != nil {
				fmt.Println("[LC backend] build failed; retaining previous server until next edit")
			} else {
				old := running
				running = nil
				if old != nil {
					old.stop()
					_ = os.Remove(old.cmd.Path)
				}
				running, e = startChild(dir, name)
				if e != nil {
					return e
				}
				fmt.Println("[LC backend] server started")
			}
		}
		var exited <-chan error
		if running != nil {
			exited = running.done
		}
		select {
		case <-ctx.Done():
			return nil
		case e := <-exited:
			if ctx.Err() != nil {
				return nil
			}
			if e == nil {
				e = fmt.Errorf("server exited")
			}
			return e
		case <-tick.C:
		}
	}
}
