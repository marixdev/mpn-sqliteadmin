package main

import (
 "encoding/json"
 "net/http"
 "sync"
)

type fixtureCell struct { Column string `json:"column"`; Kind string `json:"kind"`; Text string `json:"text"` }
type advancedFixture struct { mu sync.Mutex; table, column string; rows [][]fixtureCell }
func (a *advancedFixture) handle(w http.ResponseWriter,r *http.Request){
 a.mu.Lock();defer a.mu.Unlock()
 var q struct{TableName,SchemaKey,ColumnName,NewName,Confirm string;Definitions []struct{Name,Type string};Records [][]fixtureCell; Offset,Limit int}
 if json.Unmarshal([]byte(r.PostForm.Get("params")),&q)!=nil{http.Error(w,"bad params",400);return}
 reply:=func(v any){w.Header().Set("Content-Type","application/json");_ = json.NewEncoder(w).Encode(v)}
 redirect:=func(){http.Redirect(w,r,"/databases/sqlite/manage?site=blog&name=advanced",303)}
 bad:=func(){http.Error(w,"bad fixture request",400)}
 command:=r.PostForm.Get("command")
 switch command{
 case "ListTables":
  tables:=[]string{};if a.table!=""{tables=append(tables,a.table)}
  reply(map[string]any{"tables":tables,"schemaKey":"db-schema"})
 case "GetTable":
  if q.TableName!=a.table||a.table==""{bad();return}
  rows:=[]any{};for _,row:=range a.rows{values:=map[string]any{};for _,c:=range row{values[c.Column]=map[string]any{"kind":c.Kind,"text":c.Text,"editable":true}};rows=append(rows,map[string]any{"key":"row","values":values})}
  reply(map[string]any{"rows":rows,"tableInfo":map[string]any{"columns":[]any{map[string]any{"name":a.column,"dataType":"TEXT","pk":0}},"count":len(rows),"schemaKey":"table-schema","canAlter":true},"hasMore":false})
 case "CreateTable":
  if r.URL.Path!="/databases/sqlite/schema"||q.SchemaKey!="db-schema"||len(q.Definitions)!=1||a.table!=""{bad();return}
  a.table=q.TableName;a.column=q.Definitions[0].Name;redirect()
 case "RenameColumn":
  if r.URL.Path!="/databases/sqlite/schema"||q.SchemaKey!="table-schema"||q.TableName!=a.table||q.ColumnName!=a.column{bad();return}
  a.column=q.NewName;for i:=range a.rows{a.rows[i][0].Column=a.column};redirect()
 case "InsertRows":
  if r.URL.Path!="/databases/sqlite/insert-rows"||q.SchemaKey!="table-schema"||q.TableName!=a.table||len(q.Records)==0{bad();return}
  for _,row:=range q.Records{if len(row)!=1||row[0].Column!=a.column{bad();return}}
  a.rows=append(a.rows,q.Records...);redirect()
 case "ExportRows":
  if r.URL.Path!="/databases/sqlite/api"||q.TableName!=a.table{bad();return}
  reply(map[string]any{"format":"mpn-sqlite-v1","table":a.table,"columns":[]any{map[string]any{"name":a.column,"dataType":"TEXT","pk":0}},"rows":a.rows,"offset":q.Offset,"nextOffset":q.Offset+len(a.rows),"hasMore":false})
 case "DropTable":
  if r.URL.Path!="/databases/sqlite/drop-schema"||q.SchemaKey!="table-schema"||q.TableName!=a.table||q.Confirm!=a.table{bad();return}
  a.table="";a.column="";a.rows=nil;redirect()
 default:bad()
 }
}
