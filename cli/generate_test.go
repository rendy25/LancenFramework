package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func workdir(t *testing.T, dir string) {
	t.Helper()
	old, e := os.Getwd()
	if e != nil {
		t.Fatal(e)
	}
	if e = os.Chdir(dir); e != nil {
		t.Fatal(e)
	}
	t.Cleanup(func() { _ = os.Chdir(old) })
}
func read(t *testing.T, p string) string {
	t.Helper()
	b, e := os.ReadFile(p)
	if e != nil {
		t.Fatal(e)
	}
	return string(b)
}
func TestFullstackGenerators(t *testing.T) {
	root, e := filepath.Abs("..")
	if e != nil {
		t.Fatal(e)
	}
	// The scaffold requires built LC Web. Use a minimal fixture for CLI-only Go tests.
	fixture := t.TempDir()
	for _, p := range []string{"backend/lc-go/core.go", "frontend/dist/index.js", "frontend/dist/jsx-runtime.js", "frontend/dist/jsx-dev-runtime.js"} {
		dest := filepath.Join(fixture, p)
		if e = os.MkdirAll(filepath.Dir(dest), 0755); e != nil {
			t.Fatal(e)
		}
		if e = os.WriteFile(dest, nil, 0644); e != nil {
			t.Fatal(e)
		}
	}
	dir := t.TempDir()
	workdir(t, dir)
	if e = create("smoke", "--fullstack", fixture); e != nil {
		t.Fatal(e)
	}
	workdir(t, filepath.Join(dir, "smoke"))
	for _, args := range [][]string{{"module", "users"}, {"crud", "products"}, {"query", "products"}, {"controller", "reports"}, {"model", "reports"}, {"view", "reports"}, {"binding", "reports"}, {"service", "reports"}, {"repository", "reports"}} {
		if e = generateCommand(args); e != nil {
			t.Fatal(e)
		}
	}
	goFile := "backend/app/routes/app_pages.go"
	tsFile := "frontend/src/app/routes/app_pages.ts"
	before := read(t, goFile)
	beforeTS := read(t, tsFile)
	for _, want := range []string{"/api/users", "/api/products/{id}", "productsbindings.ProductsBinding", "app.Delete"} {
		if !strings.Contains(before, want) {
			t.Fatalf("missing %q", want)
		}
	}
	if !strings.Contains(beforeTS, "name: '/products'") {
		t.Fatal("frontend route missing")
	}
	if e = generateCommand([]string{"module", "users"}); e == nil {
		t.Fatal("duplicate generation accepted")
	}
	if read(t, goFile) != before || read(t, tsFile) != beforeTS {
		t.Fatal("duplicate generation mutated registry")
	}
	// Verify generated code can be compiled against the actual framework (not the fixture).
	p := "backend/go.mod"
	s := strings.ReplaceAll(read(t, p), filepath.ToSlash(fixture), filepath.ToSlash(root))
	if e = os.WriteFile(p, []byte(s), 0644); e != nil {
		t.Fatal(e)
	}
	smoke := `package routes
import("net/http/httptest";"strings";"testing";LC "github.com/rendy25/LancenFramework/backend/lc-go")
func TestGeneratedCRUD(t *testing.T){app:=LC.New(LC.Config{});Register(app);for _,x:=range []struct{method,path,body string;code int;want string}{
{"GET","/api/users","",200,"users"}, {"GET","/api/products","",200,"[]"}, {"POST","/api/products","{\"name\":\"\"}",400,"required"}, {"POST","/api/products","{\"name\":\"Chair\"}",201,"Chair"}, {"GET","/api/products/1","",200,"Chair"}, {"PUT","/api/products/1","{\"name\":\"Desk\"}",200,"Desk"}, {"DELETE","/api/products/1","",200,"true"}, {"GET","/api/products/1","",404,"not found"},}{w:=httptest.NewRecorder();app.ServeHTTP(w,httptest.NewRequest(x.method,x.path,strings.NewReader(x.body)));if w.Code!=x.code||!strings.Contains(w.Body.String(),x.want){t.Fatalf("%s %s: %d %s",x.method,x.path,w.Code,w.Body.String())}}}`
	if e = os.WriteFile("backend/app/routes/generated_test.go", []byte(smoke), 0644); e != nil {
		t.Fatal(e)
	}
	if e = command("backend", "go", "test", "./..."); e != nil {
		t.Fatal(e)
	}
}
func TestGeneratorRejectsMissingRegistry(t *testing.T) {
	dir := t.TempDir()
	workdir(t, dir)
	if e := os.WriteFile("go.mod", []byte("module example.com/old\n"), 0644); e != nil {
		t.Fatal(e)
	}
	if e := generateCommand([]string{"module", "users"}); e == nil {
		t.Fatal("old project accepted without registry")
	}
	if _, e := os.Stat("app/modules/users"); !os.IsNotExist(e) {
		t.Fatal("partial generated module")
	}
}
