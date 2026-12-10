package main

// Generated CRUD is deliberately an in-memory example; persistence belongs to LC Query.
const crudRepository = `package repositories
import ("sync";"sort";"$M/app/modules/$N/models")
type $TRepository struct { mu sync.RWMutex; next int64; records map[int64]models.$TModel }
func (r *$TRepository) List() []models.$TModel { r.mu.RLock();defer r.mu.RUnlock(); out:=make([]models.$TModel,0,len(r.records));for _,v:=range r.records{out=append(out,v)};sort.Slice(out,func(i,j int)bool{return out[i].ID<out[j].ID});return out }
func (r *$TRepository) Get(id int64)(models.$TModel,bool){r.mu.RLock();defer r.mu.RUnlock();v,ok:=r.records[id];return v,ok}
func (r *$TRepository) Add(name string)models.$TModel{r.mu.Lock();defer r.mu.Unlock();if r.records==nil{r.records=make(map[int64]models.$TModel)};r.next++;v:=models.$TModel{ID:r.next,Name:name};r.records[v.ID]=v;return v}
func (r *$TRepository) Update(id int64,name string)(models.$TModel,bool){r.mu.Lock();defer r.mu.Unlock();v,ok:=r.records[id];if ok{v.Name=name;r.records[id]=v};return v,ok}
func (r *$TRepository) Delete(id int64)bool{r.mu.Lock();defer r.mu.Unlock();_,ok:=r.records[id];delete(r.records,id);return ok}`
const crudService = `package services
import "$M/app/modules/$N/repositories"
type $TService struct { Store repositories.$TRepository }`
const crudController = `package controllers
import ("strconv";"strings"; LC "github.com/rendy25/LancenFramework/backend/lc-go"; "$M/app/modules/$N/services"; "$M/app/modules/$N/views")
type $TController struct { LC.Controller; service services.$TService }
func(c *$TController) Index(ctx *LC.Context)error{return views.Render(ctx,c.service.Store.List())}
func(c *$TController) Show(ctx *LC.Context)error{id,e:=strconv.ParseInt(ctx.Param("id"),10,64);if e!=nil||id<=0{return ctx.Error(400,"invalid id")};v,ok:=c.service.Store.Get(id);if !ok{return ctx.Error(404,"not found")};return views.Render(ctx,v)}
func input(ctx *LC.Context)(string,bool){var b struct{Name string ` + "`json:\"name\"`" + `};if ctx.BindJSON(&b)!=nil{return "",false};name:=strings.TrimSpace(b.Name);return name,len(name)>0&&len(name)<=200}
func(c *$TController) Store(ctx *LC.Context)error{name,ok:=input(ctx);if !ok{return ctx.Error(400,"name is required (max 200 bytes)")};v:=c.service.Store.Add(name);return ctx.JSON(201,map[string]any{"success":true,"data":v})}
func(c *$TController) Update(ctx *LC.Context)error{id,e:=strconv.ParseInt(ctx.Param("id"),10,64);if e!=nil||id<=0{return ctx.Error(400,"invalid id")};name,ok:=input(ctx);if !ok{return ctx.Error(400,"invalid name")};v,ok:=c.service.Store.Update(id,name);if !ok{return ctx.Error(404,"not found")};return views.Render(ctx,v)}
func(c *$TController) Delete(ctx *LC.Context)error{id,e:=strconv.ParseInt(ctx.Param("id"),10,64);if e!=nil||id<=0{return ctx.Error(400,"invalid id")};if !c.service.Store.Delete(id){return ctx.Error(404,"not found")};return views.Render(ctx,true)}`
const crudTSService = `import { LC } from '@lancen/web';
import type { $TModel } from '../models/$N_model';
export class $TService {
    async list(){return (await LC.connect<{data:$TModel[]}>('/api/$N')).data;}
    async save(id:number|null,name:string){return LC.connect('/api/$N'+(id===null?'':'/'+id),{method:id===null?'POST':'PUT',headers:{'Content-Type':'application/json'},body:JSON.stringify({name})});}
    async remove(id:number){return LC.connect('/api/$N/'+id,{method:'DELETE'});}
}`
const crudTSController = `import { LC } from '@lancen/web';
import type { $TModel } from '../models/$N_model';
import { $TService } from '../services/$N_service';
export class $TController extends LC.Controller {
    rows=LC.rx<$TModel[]>([]); name=LC.rx(''); editing=LC.rx<number|null>(null); revision=LC.rx(0); error=LC.rx(''); busy=LC.rx(false);
    private service=new $TService(); private closed=false;
    onInit(){void this.load();} onClose(){this.closed=true;}
    private async work(fn:()=>Promise<void>){if(this.busy.value||this.closed)return;this.busy.value=true;this.error.value='';try{await fn();}catch(e){if(!this.closed)this.error.value=String(e);}finally{if(!this.closed)this.busy.value=false;}}
    async load(){await this.work(async()=>{const rows=await this.service.list();if(!this.closed)this.rows.value=rows;});}
    edit(row:$TModel){this.editing.value=row.id;this.name.value=row.name;this.revision.value++;}
    reset(){this.editing.value=null;this.name.value='';this.revision.value++;}
    async save(){await this.work(async()=>{await this.service.save(this.editing.value,this.name.value);const rows=await this.service.list();if(!this.closed){this.rows.value=rows;this.reset();}});}
    async remove(id:number){await this.work(async()=>{await this.service.remove(id);const rows=await this.service.list();if(!this.closed)this.rows.value=rows;});}
}`
const crudTSView = `import { LC } from '@lancen/web';
import { $TController } from '../controllers/$N_controller';
export class $TView extends LC.View<$TController> {build(){const c=this.controller;return <main><h1>$T CRUD</h1><p>In-memory demo — data resets on backend restart.</p><button onClick={()=>LC.toNamed('/')}>Home</button><p>{LC.obx(()=> <span>{c.error.value}</span>)}</p>{LC.obx(()=> <p>{c.busy.value?'Loading…':''}</p>)}<form onSubmit={(e:Event)=>{e.preventDefault();void c.save();}}>{LC.obx(()=>{const revision=c.revision.value; const key=c.editing.value;return <input data-revision={revision} aria-label="Name" maxLength={200} value={key===null?'':c.rows.value.find(r=>r.id===key)?.name??''} onInput={(e:Event)=>{c.name.value=(e.target as HTMLInputElement).value;}}/>;})}<button type="submit">Save</button><button type="button" onClick={()=>c.reset()}>Cancel</button></form>{LC.obx(()=> <ul>{c.rows.value.map(row=><li>{row.name} <button onClick={()=>c.edit(row)}>Edit</button> <button onClick={()=>{if(confirm('Delete this record?'))void c.remove(row.id);}}>Delete</button></li>)}</ul>)}</main>;}}
`
