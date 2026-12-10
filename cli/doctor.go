package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

func doctor() error {
	missing := false
	for _, t := range []struct {
		name, arg string
		required  bool
	}{{"go", "version", true}, {"node", "--version", true}, {"npm", "--version", true}, {"git", "--version", false}, {"protoc", "--version", false}, {"protoc-gen-go", "--version", false}, {"protoc-gen-go-grpc", "--version", false}} {
		p, e := exec.LookPath(t.name)
		if e != nil {
			if t.required {
				missing = true
				fmt.Printf("[MISSING] %s\n", t.name)
			} else {
				fmt.Printf("[OPTIONAL] %s not installed\n", t.name)
			}
			continue
		}
		out, e := toolCommand(t.name, t.arg).CombinedOutput()
		if e != nil {
			fmt.Printf("[WARN] %s: %v\n", t.name, e)
			if t.required {
				missing = true
			}
			continue
		}
		fmt.Printf("[OK] %s: %s (%s)\n", t.name, strings.TrimSpace(string(out)), p)
	}
	root := os.Getenv("LC_FRAMEWORK_DIR")
	if root == "" {
		root = "."
	}
	if !exists(filepath.Join(root, "backend", "lc-go", "core.go")) {
		fmt.Println("[WARN] LC_FRAMEWORK_DIR does not point to framework source")
	} else if !exists(filepath.Join(root, "frontend", "dist", "jsx-dev-runtime.js")) {
		fmt.Println("[WARN] LC Web is not built; run npm run build in framework/frontend")
	} else {
		fmt.Println("[OK] Framework source and JSX development runtime found")
	}
	if missing {
		return fmt.Errorf("required development tools missing or failed")
	}
	return nil
}
