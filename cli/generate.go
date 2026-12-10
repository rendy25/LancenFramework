package main

import (
	"fmt"
	"go/format"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
)

const helpText = `Lancen Framework CLI
  lc create NAME --backend|--frontend|--fullstack [--framework-dir=PATH]
  lc g module|crud|controller|model|view|binding|service|repository|query NAME [--backend|--frontend]
  lc run | lc dev [--fullstack] | lc build | lc test | lc clean
  lc doctor | lc version
  Module and CRUD generation register routes and bindings in alpha.3 projects.
  CRUD is an in-memory example, not a database-backed production service.
`

var moduleName = regexp.MustCompile(`^[a-z][a-z0-9]{0,47}$`)
var goKeywords = map[string]bool{"break": true, "default": true, "func": true, "interface": true, "select": true, "case": true, "defer": true, "go": true, "map": true, "struct": true, "chan": true, "else": true, "goto": true, "package": true, "switch": true, "const": true, "fallthrough": true, "if": true, "range": true, "type": true, "continue": true, "for": true, "import": true, "return": true, "var": true}

type change struct {
	path    string
	data    []byte
	old     []byte
	replace bool
}
type plan struct{ files []change }

func (p *plan) add(path, content string, old []byte) error {
	for _, f := range p.files {
		if f.path == path {
			return fmt.Errorf("duplicate planned file: %s", path)
		}
	}
	data := []byte(content)
	if strings.HasSuffix(path, ".go") {
		var err error
		data, err = format.Source(data)
		if err != nil {
			return fmt.Errorf("%s: %w", path, err)
		}
	}
	p.files = append(p.files, change{path: path, data: data, old: old, replace: old != nil})
	return nil
}
func (p *plan) apply() error {
	// Preflight every path before making any changes.
	for _, f := range p.files {
		if f.replace {
			b, e := os.ReadFile(f.path)
			if e != nil || string(b) != string(f.old) {
				return fmt.Errorf("registry changed: %s", f.path)
			}
		} else {
			if _, e := os.Lstat(f.path); !os.IsNotExist(e) {
				return fmt.Errorf("refusing to overwrite %s", f.path)
			}
		}
	}
	var applied []change
	rollback := func() {
		for i := len(applied) - 1; i >= 0; i-- {
			f := applied[i]
			if f.replace {
				_ = os.WriteFile(f.path, f.old, 0644)
			} else {
				_ = os.Remove(f.path)
			}
		}
	}
	for _, f := range p.files {
		if e := os.MkdirAll(filepath.Dir(f.path), 0755); e != nil {
			rollback()
			return e
		}
		if f.replace {
			if e := os.WriteFile(f.path, f.data, 0644); e != nil {
				_ = os.WriteFile(f.path, f.old, 0644)
				rollback()
				return e
			}
		} else {
			w, e := os.OpenFile(f.path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0644)
			if e != nil {
				rollback()
				return e
			}
			_, e = w.Write(f.data)
			ce := w.Close()
			if e == nil {
				e = ce
			}
			if e != nil {
				_ = os.Remove(f.path)
				rollback()
				return e
			}
		}
		applied = append(applied, f)
	}
	for _, f := range p.files {
		fmt.Println("[OK]", f.path)
	}
	return nil
}
func registry(p *plan, path, imports, routes string) error {
	old, e := os.ReadFile(path)
	if e != nil {
		return fmt.Errorf("managed registry missing: %s; use an alpha.3 scaffold or migrate the entry point first", path)
	}
	s := string(old)
	for _, m := range []string{"// lc:imports", "// lc:routes"} {
		if strings.Count(s, m) != 1 {
			return fmt.Errorf("invalid registration marker in %s: %s", path, m)
		}
	}
	s = strings.Replace(s, "// lc:imports", imports+"\n    // lc:imports", 1)
	s = strings.Replace(s, "// lc:routes", routes+"\n    // lc:routes", 1)
	return p.add(path, s, old)
}
func generateCommand(args []string) error {
	if len(args) < 2 || len(args) > 3 {
		return fmt.Errorf("usage: lc g TYPE NAME [--backend|--frontend]")
	}
	kind, name := args[0], args[1]
	if !moduleName.MatchString(name) || goKeywords[name] || name == "home" {
		return fmt.Errorf("name must be 1–48 lowercase alphanumeric characters, not a Go keyword or home")
	}
	switch kind {
	case "module", "crud", "controller", "model", "view", "binding", "service", "repository", "query":
	default:
		return fmt.Errorf("unknown generator %s", kind)
	}
	b, f := projectDirs(".")
	if len(args) == 3 {
		switch args[2] {
		case "--backend":
			f = ""
		case "--frontend":
			b = ""
		default:
			return fmt.Errorf("unknown option %s", args[2])
		}
	}
	if kind == "query" || kind == "repository" {
		f = ""
	}
	if kind == "crud" && b == "" {
		return fmt.Errorf("CRUD requires a backend project; use a full-stack project to generate its UI")
	}
	if b == "" && f == "" {
		return fmt.Errorf("no matching LC project found")
	}
	p := &plan{}
	if b != "" {
		if e := backendGen(p, b, kind, name); e != nil {
			return e
		}
	}
	if f != "" {
		if e := frontendGen(p, f, kind, name); e != nil {
			return e
		}
	}
	if e := p.apply(); e != nil {
		return e
	}
	fmt.Println("Generated", kind, name)
	return nil
}
func modulePath(dir string) (string, error) {
	b, e := os.ReadFile(filepath.Join(dir, "go.mod"))
	if e != nil {
		return "", e
	}
	for _, l := range strings.Split(string(b), "\n") {
		f := strings.Fields(l)
		if len(f) == 2 && f[0] == "module" && regexp.MustCompile(`^[a-zA-Z0-9._/-]+$`).MatchString(f[1]) {
			return f[1], nil
		}
	}
	return "", fmt.Errorf("unsupported go.mod module declaration")
}
func backendGen(p *plan, dir, kind, name string) error {
	mod, e := modulePath(dir)
	if e != nil {
		return e
	}
	title := strings.ToUpper(name[:1]) + name[1:]
	base := filepath.Join(dir, "app", "modules", name)
	r := strings.NewReplacer("$N", name, "$T", title, "$M", mod)
	files := map[string]string{
		"controller": `package controllers
import LC "github.com/rendy25/LancenFramework/backend/lc-go"
type $TController struct{ LC.Controller }
func (c *$TController) Index(ctx *LC.Context) error { return ctx.Success(map[string]string{"module":"$N"}) }`,
		"model": `package models
type $TModel struct { ID int64 ` + "`json:\"id\"`" + `; Name string ` + "`json:\"name\"`" + ` }`,
		"view": `package views
import LC "github.com/rendy25/LancenFramework/backend/lc-go"
func Render(ctx *LC.Context, data any) error {return ctx.Success(data)}`,
		"binding": `package bindings
import LC "github.com/rendy25/LancenFramework/backend/lc-go"
type $TBinding struct{}
func ($TBinding) Dependencies(di *LC.Container) { /* register dependencies here */ }`,
		"service": `package services
type $TService struct{}`,
		"repository": `package repositories
type $TRepository struct{}`,
	}
	full := kind == "module" || kind == "crud"
	if full {
		files["binding"] = `package bindings
import (LC "github.com/rendy25/LancenFramework/backend/lc-go"; "$M/app/modules/$N/controllers")
type $TBinding struct{}
func ($TBinding) Dependencies(di *LC.Container) { LC.LazyPut(di,func()*controllers.$TController{return &controllers.$TController{}}) }`
		files["controller"] = `package controllers
import (LC "github.com/rendy25/LancenFramework/backend/lc-go"; "$M/app/modules/$N/views")
type $TController struct{ LC.Controller }
func (c *$TController) Index(ctx *LC.Context) error { return views.Render(ctx,map[string]string{"module":"$N"}) }`
		if kind == "crud" {
			files["controller"] = crudController
			files["repository"] = crudRepository
			files["service"] = crudService
		}
	}
	keys := []string{kind}
	if full {
		keys = []string{"binding", "controller", "model", "repository", "service", "view"}
	}
	for _, k := range keys {
		if k == "query" {
			continue
		}
		if e := p.add(filepath.Join(base, plural(k), name+"_"+k+".go"), r.Replace(files[k]), nil); e != nil {
			return e
		}
	}
	if kind == "query" {
		table := `"` + name + `"`
		for _, q := range []struct{ file, sql string }{
			{"get_all", "SELECT id, name FROM " + table + " ORDER BY id;"},
			{"get_by_id", "SELECT id, name FROM " + table + " WHERE id = $1;"},
			{"insert", "INSERT INTO " + table + " (name) VALUES ($1) RETURNING id, name;"},
			{"update", "UPDATE " + table + " SET name = $1 WHERE id = $2 RETURNING id, name;"},
			{"delete", "DELETE FROM " + table + " WHERE id = $1;"},
		} {
			if e := p.add(filepath.Join(dir, "app", "query", name, q.file+".sql"), "-- Example PostgreSQL query; adapt to your schema.\n"+q.sql+"\n", nil); e != nil {
				return e
			}
		}
		return nil
	}
	if full {
		imports := r.Replace(`$Nbindings "$M/app/modules/$N/bindings"` + "\n" + `$Ncontrollers "$M/app/modules/$N/controllers"`)
		route := r.Replace(`app.InitialBinding($Nbindings.$TBinding{})
app.Get("/api/$N",func(ctx *LC.Context)error{return LC.Find[*$Ncontrollers.$TController](ctx.DI).Index(ctx)})`)
		if kind == "crud" {
			for _, m := range []struct{ verb, path, method string }{{"Post", "", "Store"}, {"Get", "/{id}", "Show"}, {"Put", "/{id}", "Update"}, {"Delete", "/{id}", "Delete"}} {
				route += "\n" + r.Replace(fmt.Sprintf(`app.%s("/api/$N%s",func(ctx *LC.Context)error{return LC.Find[*$Ncontrollers.$TController](ctx.DI).%s(ctx)})`, m.verb, m.path, m.method))
			}
		}
		return registry(p, filepath.Join(dir, "app", "routes", "app_pages.go"), imports, route)
	}
	return nil
}
func frontendGen(p *plan, dir, kind, name string) error {
	title := strings.ToUpper(name[:1]) + name[1:]
	base := filepath.Join(dir, "src", "app", "modules", name)
	r := strings.NewReplacer("$N", name, "$T", title)
	files := map[string]string{
		"controller": `import { LC } from '@lancen/web';
export class $TController extends LC.Controller { count = LC.rx(0); increment(){this.count.value++;} }`,
		"model": `export interface $TModel { id: number; name: string; }`,
		"view": `import { LC } from '@lancen/web';
export class $TView extends LC.View<LCController> { build(){return <main><h1>$T</h1></main>;} }
type LCController = InstanceType<typeof LC.Controller>;`,
		"binding": `import { LC } from '@lancen/web';
export class $TBinding extends LC.Binding { dependencies(){ /* register dependencies here */ } }`,
		"service": `export class $TService {}`,
	}
	full := kind == "module" || kind == "crud"
	if full {
		files["binding"] = `import { LC } from '@lancen/web';
import { $TController } from '../controllers/$N_controller';
export class $TBinding extends LC.Binding { dependencies(){ LC.lazyPut($TController,()=>new $TController()); } }`
		files["view"] = `import { LC } from '@lancen/web';
import { $TController } from '../controllers/$N_controller';
export class $TView extends LC.View<$TController> { build(){return <main><h1>$T</h1>{LC.obx(()=> <p>{this.controller.count.value}</p>)}<button onClick={()=>this.controller.increment()}>Increment</button><button onClick={()=>LC.toNamed('/')}>Home</button></main>;} }`
		if kind == "crud" {
			files["controller"] = crudTSController
			files["view"] = crudTSView
			files["service"] = crudTSService
		}
	}
	keys := []string{kind}
	if full {
		keys = []string{"binding", "controller", "model", "service", "view"}
	}
	sort.Strings(keys)
	for _, k := range keys {
		if _, ok := files[k]; !ok {
			return fmt.Errorf("unsupported frontend generator %s", k)
		}
		ext := ".ts"
		if k == "view" {
			ext = ".tsx"
		}
		if e := p.add(filepath.Join(base, k+"s", name+"_"+k+ext), r.Replace(files[k])+"\n", nil); e != nil {
			return e
		}
	}
	if full {
		return registry(p, filepath.Join(dir, "src", "app", "routes", "app_pages.ts"), r.Replace(`import { $TBinding } from '../modules/$N/bindings/$N_binding';
import { $TController } from '../modules/$N/controllers/$N_controller';
import { $TView } from '../modules/$N/views/$N_view';`), r.Replace(`{ name: '/$N', binding: new $TBinding(), view: () => new $TView(LC.find($TController)) },`))
	}
	return nil
}
func plural(k string) string {
	if k == "repository" {
		return "repositories"
	}
	return k + "s"
}
